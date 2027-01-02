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

func TestAgentShellEnvKeepsShimFirstInLoginShells(t *testing.T) {
	if runtime.GOOS != "darwin" || !autoOnboardingSupported() {
		t.Skip("macOS cgo permission shims only")
	}
	home := filepath.Join(t.TempDir(), "home with space")
	t.Setenv("HOME", home)
	runtimeBin := paths.RuntimeBinaryPath()
	t.Setenv("OPENSIDER_PERMISSION_SHIM_CLI", runtimeBin)
	if err := os.MkdirAll(filepath.Dir(runtimeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runtimeBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".zprofile"), []byte("export OPENSIDER_TEST_ZPROFILE=yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("export OPENSIDER_TEST_ZSHRC=yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".bash_profile"), []byte("export OPENSIDER_TEST_BASH_PROFILE=yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	shimDir := EnsureAgentCommandShims()
	if shimDir == "" {
		t.Fatal("expected shim directory")
	}
	hooks := AgentShellEnv(shimDir, "", "")
	if hooks == nil {
		t.Fatal("expected agent shell env")
	}
	env := testEnvWith(map[string]string{}, hooks)
	env = append(env, "PATH="+shimDir+string(os.PathListSeparator)+"/usr/bin:/bin:/usr/sbin:/sbin")
	wantShim := filepath.Join(shimDir, "screencapture")
	for _, shellCase := range []struct {
		name string
		args []string
		cmd  string
	}{
		{"zsh-login", []string{"-lc"}, `printf '%s|%s\n' "${OPENSIDER_TEST_ZPROFILE:-}" "$(command -v screencapture)"`},
		{"zsh-login-interactive", []string{"-lic"}, `printf '%s|%s|%s\n' "${OPENSIDER_TEST_ZPROFILE:-}" "${OPENSIDER_TEST_ZSHRC:-}" "$(command -v screencapture)"`},
		{"bash-login", []string{"-lc"}, `printf '%s|%s\n' "${OPENSIDER_TEST_BASH_PROFILE:-}" "$(command -v screencapture)"`},
	} {
		t.Run(shellCase.name, func(t *testing.T) {
			shell := "/bin/zsh"
			if shellCase.name == "bash-login" {
				shell = "/bin/bash"
			}
			cmd := exec.Command(shell, append(append([]string{}, shellCase.args...), shellCase.cmd)...)
			cmd.Env = env
			cmd.Stdin = nil
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s failed: %v: %s", shellCase.name, err, out)
			}
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			last := lines[len(lines)-1]
			if !strings.HasSuffix(last, "|"+wantShim) {
				t.Fatalf("%s output = %q, want shim %q (full=%q)", shellCase.name, last, wantShim, out)
			}
			if !strings.Contains(last, "yes") {
				t.Fatalf("%s user startup file did not run: %q", shellCase.name, out)
			}
		})
	}
}

func testEnvWith(base map[string]string, overrides map[string]string) []string {
	merged := map[string]string{}
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok {
			merged[key] = value
		}
	}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range overrides {
		merged[key] = value
	}
	out := make([]string, 0, len(merged))
	for key, value := range merged {
		out = append(out, key+"="+value)
	}
	return out
}
