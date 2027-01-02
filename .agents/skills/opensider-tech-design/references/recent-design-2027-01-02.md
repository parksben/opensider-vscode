# 2027-01-02 design notes

## Long-running work keep-alive guidance

- `internal/connectors/prompt.go` adds `ExecutionGuidance()` returning the confirmed `## Long-running commands and scripts` section. It explains that OpenSider cancels a turn after 5 minutes without new output or tool activity, and instructs the Agent to print or stream progress regularly (at least once every 2–3 minutes), split long work into shorter stages with progress reports, poll in short intervals instead of one long blocking wait, and prefer commands/scripts that emit incremental output.
- `PromptPreamble()` includes `ExecutionGuidance()` after `IdentityPrompt()`, so daemon `processTask` (panel/main/group), `automation.RunJob` and the Host legacy `connectorPromptPreamble` inject it on every turn. `WorkspaceAppendix()` prepends the same section before `ConnectorSkill()` for parity with the browser plugin's generated workspace `AGENTS.md` / `CLAUDE.md` (the VS Code host does not write workspace instruction files).
- No idle-timeout thresholds or watchdog logic change, and no user-visible UI copy changes. Tests assert the guidance is present in `PromptPreamble` and `WorkspaceAppendix`; the same change is mirrored in `opensider`.
