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
