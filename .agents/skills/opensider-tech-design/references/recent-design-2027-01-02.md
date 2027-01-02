# 2027-01-02 design notes

## Long-running work keep-alive guidance

- `internal/connectors/prompt.go` adds `ExecutionGuidance()` returning the confirmed `## Long-running commands and scripts` section. It explains that OpenSider cancels a turn after 5 minutes without new output or tool activity, and instructs the Agent to print or stream progress regularly (at least once every 2–3 minutes), split long work into shorter stages with progress reports, poll in short intervals instead of one long blocking wait, and prefer commands/scripts that emit incremental output.
- `PromptPreamble()` includes `ExecutionGuidance()` after `IdentityPrompt()`, so daemon `processTask` (panel/main/group), `automation.RunJob` and the Host legacy `connectorPromptPreamble` inject it on every turn. `WorkspaceAppendix()` prepends the same section before `ConnectorSkill()` for parity with the browser plugin's generated workspace `AGENTS.md` / `CLAUDE.md` (the VS Code host does not write workspace instruction files).
- No idle-timeout thresholds or watchdog logic change, and no user-visible UI copy changes. Tests assert the guidance is present in `PromptPreamble` and `WorkspaceAppendix`; the same change is mirrored in `opensider`.

## OpenCode permission fallback

- `internal/agentrun` adds a panel-only `AutoApprovePermissions` option (not a `PermissionPolicy` value). In `OnPermission`, when enabled, it scans ACP options for an `allow_once` option (OpenCode sends `optionId: "once", kind: "allow_once"`) and auto-selects only that; if no allow-once option exists it falls through to the normal interactive hook. It never auto-selects `allow_always`, and `OnCursor` / question / plan interactions remain interactive.
- `PanelConversationRequest` / `chatTask` carry the explicit boolean; `daemon_feishu.processTask` forwards it only for panel-origin tasks whose provider ID is `opencode` (never from `Policy` or legacy panel policy fields). Feishu-origin, automation, utility and title policy behavior is unchanged.
- The panel persists `autoApprovePermissionsByProvider` in existing persisted state (defensive default empty = ask) and sends the provider's boolean with `feishu.panelPrompt`. A fallback permission pill renders only for `opencode` when no native `category: "permissions"` option is advertised, using the confirmed zh/en copy in `i18n.ts`; toggling affects following turns and never clears pending permission cards. Tests cover allow-once auto response, missing allow-once fallback, denial of question/plan auto-answer, legacy policy isolation, persistence/restore and both locales.

## Artifact links and inline image preview

- Output guidance is added to shared `internal/connectors/prompt.go` (`PromptPreamble` and `WorkspaceAppendix`) so Agents emit workspace-relative Markdown links/images (`outputs/...`, `browser/screenshots/...`); no backward-compatible parsing of old non-conforming output is required. VS Code `resolveWorkspaceFile` opens relative artifact links in the editor; inline workspace Markdown images resolve relative to the window workspace root and render a bounded thumbnail through the existing `fs.preview` pipeline, opening the existing `ImagePreview` widget on click. Unresolved/external images keep normal rendering.

## Task execution guidance

- Add a shared `TaskExecutionGuidance()` section (in `PromptPreamble` and `WorkspaceAppendix`) covering sane parallel subagent boundaries and browser resource/page concurrency; mirrored in `opensider` alongside the browser `agents.md` updates. No browser tab automation exists in the VS Code plugin, so automatic Chrome tab cleanup is browser-plugin only.
