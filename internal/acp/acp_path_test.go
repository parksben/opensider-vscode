package acp

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"opensidervscode/internal/detect"
	"opensidervscode/internal/paths"
)

func TestStartPrependsPermissionShimDirToAgentPATH(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS permission shims only")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	runtimeBin := paths.RuntimeBinaryPath()
	t.Setenv("OPENSIDER_PERMISSION_SHIM_CLI", runtimeBin)
	if err := os.MkdirAll(filepath.Dir(runtimeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(runtimeBin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(home, "agent-env.txt")
	agent := filepath.Join(home, "fake-agent.sh")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$PATH\" > '" + strings.ReplaceAll(outFile, "'", "'\\''") + "'\n" +
		"command -v screencapture >> '" + strings.ReplaceAll(outFile, "'", "'\\''") + "' 2>/dev/null || true\n" +
		"printf 'ZDOTDIR=%s\\n' \"${ZDOTDIR:-}\" >> '" + strings.ReplaceAll(outFile, "'", "'\\''") + "'\n" +
		"printf 'BASH_ENV=%s\\n' \"${BASH_ENV:-}\" >> '" + strings.ReplaceAll(outFile, "'", "'\\''") + "'\n" +
		"while IFS= read -r _; do :; done\n"
	if err := os.WriteFile(agent, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	client := New(Launch{
		Command: agent,
		Cwd:     home,
		Profile: detect.AgentProfile{ID: "fake", Name: "Fake"},
	}, Handlers{})
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	defer client.Stop()
	var lines []string
	for attempt := 0; attempt < 100; attempt++ {
		raw, err := os.ReadFile(outFile)
		if err == nil && len(raw) > 0 {
			lines = strings.Split(strings.TrimSpace(string(raw)), "\n")
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(lines) < 4 {
		t.Fatalf("fake agent did not report PATH: %v", lines)
	}
	shimDir := filepath.Join(paths.RuntimeDir(), "permission-shims")
	if !strings.HasPrefix(lines[0], shimDir+string(os.PathListSeparator)) {
		t.Fatalf("agent PATH = %q, want prefix %q", lines[0], shimDir)
	}
	if lines[1] != filepath.Join(shimDir, "screencapture") {
		t.Fatalf("resolved screencapture = %q, want shim", lines[1])
	}
	hooks := filepath.Join(paths.RuntimeDir(), "permission-shell-hooks")
	if lines[2] != "ZDOTDIR="+hooks {
		t.Fatalf("agent ZDOTDIR = %q, want %q", lines[2], hooks)
	}
	if lines[3] != "BASH_ENV="+filepath.Join(hooks, "bash-env.sh") {
		t.Fatalf("agent BASH_ENV = %q", lines[3])
	}
}
