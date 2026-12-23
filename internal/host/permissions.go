package host

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"opensidervscode/internal/log"
	"opensidervscode/internal/sysperm"
)

const permissionAutoOpenWindow = 45 * time.Second

func (h *Host) handlePermissionsStatus(msg map[string]any) {
	requestID := str(msg["requestId"])
	locale := str(msg["locale"])
	report := sysperm.StatusReport(locale)
	h.sendPermissionsReport(requestID, report)
}

func (h *Host) handlePermissionsOpen(msg map[string]any) {
	requestID := str(msg["requestId"])
	locale := str(msg["locale"])
	capabilities, err := capabilitiesFromMessage(msg["capabilities"])
	report := sysperm.StatusReport(locale)
	if err != nil {
		report.Error = err.Error()
		h.sendPermissionsReport(requestID, report)
		return
	}
	report, err = sysperm.Open(capabilities, locale)
	if err != nil {
		report.Error = err.Error()
	}
	h.sendPermissionsReport(requestID, report)
}

func (h *Host) sendPermissionsReport(requestID string, report sysperm.Report) {
	payload := map[string]any{"type": "permissions.report", "report": report}
	if requestID != "" {
		payload["requestId"] = requestID
	}
	h.send(payload)
}

func capabilitiesFromMessage(raw any) ([]sysperm.Capability, error) {
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case string:
		return sysperm.ParseCapabilities([]string{value})
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			if text, ok := item.(string); ok {
				parts = append(parts, text)
			}
		}
		return sysperm.ParseCapabilities(parts)
	case []string:
		return sysperm.ParseCapabilities(value)
	default:
		return nil, fmt.Errorf("invalid permission list")
	}
}

func (h *Host) maybeEnsurePermissions(update map[string]any) {
	capabilities := sysperm.CapabilitiesForUpdate(update)
	if len(capabilities) == 0 {
		return
	}
	now := time.Now()
	var fresh []sysperm.Capability
	h.mu.Lock()
	if h.permTried == nil {
		h.permTried = map[sysperm.Capability]time.Time{}
	}
	for _, capability := range capabilities {
		if last, ok := h.permTried[capability]; ok && now.Sub(last) < permissionAutoOpenWindow {
			continue
		}
		h.permTried[capability] = now
		fresh = append(fresh, capability)
	}
	h.mu.Unlock()
	if len(fresh) == 0 {
		return
	}
	go func() {
		report, opened, err := sysperm.Ensure(fresh, "")
		if err != nil {
			log.Log("permission ensure failed: " + err.Error())
			return
		}
		if opened {
			log.Log("permission onboarding opened for " + permissionNames(fresh) + " (" + report.Platform + ")")
		}
	}()
}

func permissionNames(capabilities []sysperm.Capability) string {
	names := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		names = append(names, string(capability))
	}
	return strings.Join(names, ",")
}

func (h *Host) permissionPromptHint(text string) string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	lower := strings.ToLower(text)
	matched := false
	for _, word := range []string{
		"录音", "录屏", "麦克风", "屏幕录制", "自动化", "辅助功能", "语音",
		"osascript", "screencapture", "ffmpeg", "system events", "apple events",
		"applescript", "cliclick", "xdotool", "screen recording", "microphone",
	} {
		if strings.Contains(lower, word) {
			matched = true
			break
		}
	}
	if !matched {
		return ""
	}
	cli := "opensider-vscode-host permissions"
	if exe, err := os.Executable(); err == nil && exe != "" {
		cli = fmt.Sprintf("%q permissions", exe)
	}
	return fmt.Sprintf(
		"[System permissions] For macOS microphone/screen recording or UI automation, first run `%s ensure <microphone screen accessibility automation>` and run the sensitive command through `%s run -- <command>` so it uses the OpenSider permission helper.\n\n",
		cli, cli,
	)
}
