package host

import (
	"strings"
	"testing"
)

func TestPermissionPromptHintIsAlwaysPresentAndSingleLine(t *testing.T) {
	got := (&Host{}).permissionPromptHint()
	if !strings.HasPrefix(got, "[System permissions] ") {
		t.Fatalf("missing prefix: %q", got)
	}
	if !strings.HasSuffix(got, "\n\n") {
		t.Fatalf("missing trailing blank line: %q", got)
	}
	body := strings.TrimSuffix(got, "\n\n")
	if strings.ContainsAny(body, "\r\n") {
		t.Fatalf("permission hint must stay on one line: %q", got)
	}
	if !strings.Contains(body, "permissions") {
		t.Fatalf("hint does not name the permissions CLI: %q", body)
	}
}

func TestAutoEnsureAllowedOnlyDuringLivePrompt(t *testing.T) {
	cases := []struct {
		name    string
		runtime *acpRuntime
		want    bool
	}{
		{"nil", nil, false},
		{"binding replay", &acpRuntime{binding: true}, false},
		{"binding while prompting", &acpRuntime{binding: true, prompting: true}, false},
		{"idle", &acpRuntime{}, false},
		{"live prompt", &acpRuntime{prompting: true}, true},
	}
	for _, tc := range cases {
		if got := autoEnsureAllowed(tc.runtime); got != tc.want {
			t.Fatalf("%s: autoEnsureAllowed = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMaybeEnsurePermissionsSkipsReplayAndIdle(t *testing.T) {
	update := map[string]any{
		"sessionUpdate": "tool_call",
		"kind":          "execute",
		"rawInput":      map[string]any{"command": "osascript -e 'tell application \"System Events\" to keystroke \"a\"'"},
	}
	for _, runtime := range []*acpRuntime{nil, {binding: true}, {}} {
		h := &Host{}
		h.maybeEnsurePermissions(update, runtime)
		if h.permTried != nil {
			t.Fatalf("permission onboarding must not run for runtime %#v", runtime)
		}
	}
}
