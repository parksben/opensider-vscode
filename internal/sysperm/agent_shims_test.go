package sysperm

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"opensidervscode/internal/paths"
)

func TestEnsureAgentCommandShimsRoutesThroughRuntime(t *testing.T) {
	if runtime.GOOS != "darwin" || !autoOnboardingSupported() {
		t.Skip("macOS cgo permission shims only")
	}
	home := filepath.Join(t.TempDir(), "home with space")
	t.Setenv("HOME", home)
	argFile := filepath.Join(home, "runtime-args.txt")
	runtimeBin := paths.RuntimeBinaryPath()
	t.Setenv("OPENSIDER_PERMISSION_SHIM_CLI", runtimeBin)
	if err := os.MkdirAll(filepath.Dir(runtimeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\n: > " + shellSingleQuote(argFile) + "\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> " + shellSingleQuote(argFile) + "; done\nexit 7\n"
	if err := os.WriteFile(runtimeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(home, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ffmpegArgs := filepath.Join(home, "ffmpeg-args.txt")
	ffmpegScript := "#!/bin/sh\n: > " + shellSingleQuote(ffmpegArgs) + "\nfor a in \"$@\"; do printf '%s\\n' \"$a\" >> " + shellSingleQuote(ffmpegArgs) + "; done\nexit 0\n"
	if err := os.WriteFile(filepath.Join(binDir, "ffmpeg"), []byte(ffmpegScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	dir := EnsureAgentCommandShims()
	if dir == "" {
		t.Fatal("expected shim directory")
	}
	if dir != filepath.Join(paths.RuntimeDir(), permissionShimDirName) {
		t.Fatalf("shim dir = %q", dir)
	}
	// Idempotent.
	if again := EnsureAgentCommandShims(); again != dir {
		t.Fatalf("second shim dir = %q, want %q", again, dir)
	}
	for _, name := range []string{"screencapture", "osascript", "ffmpeg"} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("missing %s shim: %v", name, err)
		}
		if st.Mode()&0o111 == 0 {
			t.Fatalf("%s shim is not executable: %v", name, st.Mode())
		}
	}

	out, err := exec.Command(filepath.Join(dir, "screencapture"), "-x", "shot with space.png").CombinedOutput()
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 7 {
		t.Fatalf("screencapture shim error = %v, output=%s", err, out)
	}
	got, err := os.ReadFile(argFile)
	if err != nil {
		t.Fatal(err)
	}
	want := "permissions\nrun\n--require\nscreen\n--\n/usr/sbin/screencapture\n-x\nshot with space.png\n"
	if string(got) != want {
		t.Fatalf("screencapture shim args = %q, want %q", string(got), want)
	}

	_ = os.Remove(argFile)
	out, err = exec.Command(filepath.Join(dir, "osascript"), "-e", "return 1").CombinedOutput()
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 7 {
		t.Fatalf("osascript shim error = %v, output=%s", err, out)
	}
	got, err = os.ReadFile(argFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "permissions\nrun\n--\n/usr/bin/osascript\n-e\nreturn 1\n" {
		t.Fatalf("osascript shim args = %q", string(got))
	}

	// Permission-sensitive ffmpeg args route through the runtime.
	_ = os.Remove(argFile)
	out, err = exec.Command(filepath.Join(dir, "ffmpeg"), "-f", "avfoundation", "-i", "0:0", "out.mp4").CombinedOutput()
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 7 {
		t.Fatalf("ffmpeg sensitive shim error = %v, output=%s", err, out)
	}
	got, err = os.ReadFile(argFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "permissions\nrun\n--\n") || !strings.Contains(string(got), "avfoundation") {
		t.Fatalf("ffmpeg sensitive shim args = %q", string(got))
	}

	// Non-sensitive ffmpeg runs the original binary directly.
	_ = os.Remove(ffmpegArgs)
	out, err = exec.Command(filepath.Join(dir, "ffmpeg"), "-version").CombinedOutput()
	if err != nil {
		t.Fatalf("ffmpeg direct run failed: %v, output=%s", err, out)
	}
	got, err = os.ReadFile(ffmpegArgs)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "-version\n" {
		t.Fatalf("ffmpeg direct args = %q", string(got))
	}
}

func TestEnsureAgentCommandShimsSkipsWithoutRuntime(t *testing.T) {
	if runtime.GOOS != "darwin" || !autoOnboardingSupported() {
		t.Skip("macOS cgo permission shims only")
	}
	t.Setenv("HOME", t.TempDir())
	if dir := EnsureAgentCommandShims(); dir != "" {
		t.Fatalf("expected no shims without runtime binary, got %q", dir)
	}
}
