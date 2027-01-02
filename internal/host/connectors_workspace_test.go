package host

import (
	"path/filepath"
	"testing"

	"opensidervscode/internal/paths"
)

func TestFillConnectorWorkspaceCwd(t *testing.T) {
	workspace := t.TempDir()
	paths.SetWorkspace(workspace, workspace, "workspace")
	t.Cleanup(func() { paths.SetWorkspace("", "", "") })
	h := &Host{}
	payload := map[string]any{}
	h.fillConnectorWorkspaceCwd(payload)
	if got := str(payload["cwd"]); got != filepath.Clean(workspace) {
		t.Fatalf("filled cwd = %q, want %q", got, workspace)
	}
	explicit := map[string]any{"cwd": "/custom/workspace"}
	h.fillConnectorWorkspaceCwd(explicit)
	if explicit["cwd"] != "/custom/workspace" {
		t.Fatalf("explicit cwd was overwritten: %#v", explicit)
	}
}
