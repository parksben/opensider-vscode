package connectors

import "testing"

func TestPanelAutoApprovePermissionsOnlyOpenCodePanelTasks(t *testing.T) {
	cases := []struct {
		name     string
		task     *chatTask
		provider string
		want     bool
	}{
		{"opencode panel auto", &chatTask{PanelOrigin: true, AutoApprovePermissions: true}, "opencode", true},
		{"opencode case insensitive", &chatTask{PanelOrigin: true, AutoApprovePermissions: true}, "OpenCode", true},
		{"non-panel task", &chatTask{PanelOrigin: false, AutoApprovePermissions: true}, "opencode", false},
		{"non-opencode provider", &chatTask{PanelOrigin: true, AutoApprovePermissions: true}, "copilot", false},
		{"legacy policy alone", &chatTask{PanelOrigin: true, Policy: "unattended"}, "opencode", false},
		{"nil task", nil, "opencode", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := panelAutoApprovePermissions(tc.task, tc.provider); got != tc.want {
				t.Fatalf("panelAutoApprovePermissions = %v, want %v", got, tc.want)
			}
		})
	}
}
