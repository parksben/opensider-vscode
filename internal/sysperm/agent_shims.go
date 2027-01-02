package sysperm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"opensidervscode/internal/log"
	"opensidervscode/internal/paths"
)

const permissionShimDirName = "permission-shims"

var agentShimMu sync.Mutex

// EnsureAgentCommandShims creates the macOS PATH shims that route
// permission-sensitive commands through the single shared Helper app.
// It returns the shim directory, or "" when shims are unavailable.
func EnsureAgentCommandShims() string {
	agentShimMu.Lock()
	defer agentShimMu.Unlock()
	if runtime.GOOS != "darwin" || !autoOnboardingSupported() {
		return ""
	}
	cli := agentShimRuntimeCLI()
	if cli == "" {
		return ""
	}
	dir := filepath.Join(paths.RuntimeDir(), permissionShimDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Log("permission shims mkdir failed: " + err.Error())
		return ""
	}
	cliArg := shellSingleQuote(cli)
	type shim struct {
		name    string
		target  string
		content string
	}
	var shims []shim
	if fileExists("/usr/sbin/screencapture") {
		shims = append(shims, shim{
			name:   "screencapture",
			target: "/usr/sbin/screencapture",
			content: "#!/bin/sh\n" +
				"exec " + cliArg + " permissions run --require screen -- /usr/sbin/screencapture \"$@\"\n",
		})
	}
	if fileExists("/usr/bin/osascript") {
		shims = append(shims, shim{
			name:   "osascript",
			target: "/usr/bin/osascript",
			content: "#!/bin/sh\n" +
				"exec " + cliArg + " permissions run -- /usr/bin/osascript \"$@\"\n",
		})
	}
	if target := lookPathOutsideDir("ffmpeg", dir); target != "" {
		targetArg := shellSingleQuote(target)
		shims = append(shims, shim{
			name:   "ffmpeg",
			target: target,
			content: "#!/bin/sh\n" +
				"sensitive=0\n" +
				"for arg in \"$@\"; do\n" +
				"  case \"$arg\" in\n" +
				"    avfoundation|x11grab|gdigrab|kmsgrab|pulse|alsa|coreaudio|dshow) sensitive=1; break ;;\n" +
				"  esac\n" +
				"done\n" +
				"if [ \"$sensitive\" = 1 ]; then\n" +
				"  exec " + cliArg + " permissions run -- " + targetArg + " \"$@\"\n" +
				"fi\n" +
				"exec " + targetArg + " \"$@\"\n",
		})
	}
	if target := lookPathOutsideDir("sox", dir); target != "" {
		targetArg := shellSingleQuote(target)
		shims = append(shims, shim{
			name:   "sox",
			target: target,
			content: "#!/bin/sh\n" +
				"sensitive=0\n" +
				"for arg in \"$@\"; do\n" +
				"  case \"$arg\" in\n" +
				"    coreaudio|-d) sensitive=1; break ;;\n" +
				"  esac\n" +
				"done\n" +
				"if [ \"$sensitive\" = 1 ]; then\n" +
				"  exec " + cliArg + " permissions run -- " + targetArg + " \"$@\"\n" +
				"fi\n" +
				"exec " + targetArg + " \"$@\"\n",
		})
	}
	if target := lookPathOutsideDir("cliclick", dir); target != "" {
		targetArg := shellSingleQuote(target)
		shims = append(shims, shim{
			name:   "cliclick",
			target: target,
			content: "#!/bin/sh\n" +
				"exec " + cliArg + " permissions run -- " + targetArg + " \"$@\"\n",
		})
	}
	if len(shims) == 0 {
		return ""
	}
	for _, item := range shims {
		if err := writeShimFile(dir, item.name, item.content); err != nil {
			log.Log("permission shim write failed for " + item.name + ": " + err.Error())
			return ""
		}
	}
	return dir
}

func agentShimRuntimeCLI() string {
	if override := strings.TrimSpace(os.Getenv("OPENSIDER_PERMISSION_SHIM_CLI")); executableFile(override) {
		return override
	}
	if strings.HasSuffix(filepath.Base(os.Args[0]), ".test") {
		return ""
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
			exe = resolved
		}
		if filepath.Base(exe) == paths.RuntimeBinaryName() && executableFile(exe) {
			return exe
		}
	}
	if path := strings.TrimSpace(paths.RuntimeBinaryPath()); executableFile(path) {
		return path
	}
	return ""
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func executableFile(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && !st.IsDir() && st.Mode()&0o111 != 0
}

func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func lookPathOutsideDir(name, skipDir string) string {
	skipAbs, _ := filepath.Abs(skipDir)
	searchDirs := append(filepath.SplitList(os.Getenv("PATH")), filepath.SplitList(paths.AgentPathEnv(""))...)
	for _, dir := range searchDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		absDir, _ := filepath.Abs(dir)
		if absDir == skipAbs {
			continue
		}
		candidate := filepath.Join(dir, name)
		if executableFile(candidate) {
			return candidate
		}
	}
	if path, err := exec.LookPath(name); err == nil && executableFile(path) {
		absPath, _ := filepath.Abs(path)
		if filepath.Dir(absPath) != skipAbs {
			return path
		}
	}
	return ""
}

func writeShimFile(dir, name, content string) error {
	path := filepath.Join(dir, name)
	if raw, err := os.ReadFile(path); err == nil && string(raw) == content {
		return os.Chmod(path, 0o755)
	}
	tmp, err := os.CreateTemp(dir, ".shim-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := fmt.Fprint(tmp, content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
