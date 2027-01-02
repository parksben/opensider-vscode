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
