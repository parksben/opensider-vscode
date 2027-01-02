//go:build darwin && cgo

package sysperm

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHelperCompatibilityContract(t *testing.T) {
	if helperProtocolVersion != "2" {
		t.Fatalf("helperProtocolVersion = %q, want 2 for old-host compatibility", helperProtocolVersion)
	}
	if helperRevision == "" {
		t.Fatal("helperRevision must be set")
	}
	want := []Capability{Microphone, Screen, Accessibility, Automation}
	if !reflect.DeepEqual(orderedCapabilities, want) {
		t.Fatalf("orderedCapabilities = %v, want %v", orderedCapabilities, want)
	}
}

func TestHelperNeedsRebuildUsesRevisionMarker(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := helperAppPath()
	macOSDir := filepath.Join(app, "Contents", "MacOS")
	resources := filepath.Join(app, "Contents", "Resources")
	if err := os.MkdirAll(macOSDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helperBinaryPath(app), raw, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helperVersionPath(app), []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helperRevisionPath(app), []byte(helperRevision+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if helperNeedsRebuild(app) {
		t.Fatal("current helper markers must be reused without rebuild")
	}
	if err := os.Remove(helperRevisionPath(app)); err != nil {
		t.Fatal(err)
	}
	if !helperNeedsRebuild(app) {
		t.Fatal("missing helper revision must trigger in-place rebuild")
	}
	if err := os.WriteFile(helperRevisionPath(app), []byte(helperRevision+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helperVersionPath(app), []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !helperNeedsRebuild(app) {
		t.Fatal("incompatible helper protocol version must trigger rebuild")
	}
}

func TestHelperBuildLockIsExclusive(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	release, err := lockHelperBuild()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		release2, lockErr := lockHelperBuild()
		if lockErr == nil {
			release2()
		}
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("second build lock should wait while first is held")
	default:
	}
	release()
	<-done
}

func TestHelperUIPrefsPersistLocaleAndCapabilities(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	saveHelperUIPrefs("zh-CN", []Capability{Screen}, true)
	prefs := loadHelperUIPrefs()
	if prefs.Locale != "zh" {
		t.Fatalf("locale = %q, want zh", prefs.Locale)
	}
	if got := resolveHelperUILocale(""); got != "zh" {
		t.Fatalf("resolveHelperUILocale(\"\") = %q, want saved zh", got)
	}
	if !reflect.DeepEqual(prefs.Capabilities, []Capability{Screen}) {
		t.Fatalf("capabilities = %v, want [screen]", prefs.Capabilities)
	}
	spec := helperFallbackUISpec(map[Capability]Status{
		Microphone: StatusNeedsAction,
		Screen:     StatusGranted,
	}, "/tmp/helper.app")
	if spec.Title != "OpenSider 系统权限" {
		t.Fatalf("fallback title = %q, want Chinese title", spec.Title)
	}
	if len(spec.Rows) != 1 || spec.Rows[0].Name != "屏幕录制" {
		t.Fatalf("fallback rows = %+v, want Chinese screen row", spec.Rows)
	}
	// Locale-only updates must preserve the last requested capability scope.
	saveHelperUIPrefs("en", nil, false)
	prefs = loadHelperUIPrefs()
	if prefs.Locale != "en" || !reflect.DeepEqual(prefs.Capabilities, []Capability{Screen}) {
		t.Fatalf("locale-only update = %+v", prefs)
	}
	// Empty locale must not erase the saved locale when capabilities change.
	saveHelperUIPrefs("", []Capability{Microphone}, true)
	prefs = loadHelperUIPrefs()
	if prefs.Locale != "en" || !reflect.DeepEqual(prefs.Capabilities, []Capability{Microphone}) {
		t.Fatalf("capability update = %+v", prefs)
	}
}
