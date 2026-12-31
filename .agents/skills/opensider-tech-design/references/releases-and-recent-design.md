- **Verification**: Added `internal/addonenv` tests for nested venv + uv archive charset-native disabling and active-environment-only scanning; `go test ./internal/addonenv` passes in both repos, and the local Hermes ACP `initialize` probe returned normally in 2.2s.

## Composer popup stacking

- The sticky composer creates a stacking context that traps its absolute menus below the session drawer (z-index 20/30). Add a `cs-composer-layer` class to the composer wrapper and elevate that context to z-index 40 only while it contains an expanded control. Keep the main pane unisolated so the wrapper can stack above the sibling drawer; do not raise the transcript or permanently raise the composer.

## Native Feishu quote and custom connector emoji

- Replace the empty 4px column in BuildPanelReplyCard with a Markdown block using `> ` on every line of the escaped user text; retain the colored prefix and separate conclusion block.
- SaveCustom validates emoji against the supported choices and persists Icon rather than hardcoding custom; omitted icon preserves an existing selection. ConnectorIcon renders custom emoji with a legacy fallback. CustomConnectorModal provides an accessible selected-button grid and includes icon in save payload; add localized Icon / 图标 labels.

## Run-history divider hover width

- Remove group-hover/group-focus-visible width overrides from the non-dragging divider span in AutomationHistoryPage. Retain the existing dragging width and 8px hit target.

## Feishu interactive cards synchronized with panel

- Daemon retains bounded interaction snapshots and broadcasts feishu.interaction on creation/resolution; feishu.interactions reads snapshots and feishu.interactionReply validates a session-scoped action using the same validator as Feishu callbacks. Resolve uses once for first-response-wins and broadcasts the confirmed summary.
- Host forwards both IPC commands and emits a snapshot event on panel state refresh. Panel merges snapshots by interaction ID, ignores stale pending events after resolution, and renders daemon cards separately from numeric Host permission/cursor IDs. Responses keep the card pending until daemon confirmation; snapshot fetch after response handles event/reply ordering.

- Custom connector icon selection is forwarded through Host save payload into CustomInput.Icon; otherwise form selection never reaches persistent storage.

## Direct conversation startup

- Remove the onboarding-based AgentSetup rendering branch and onboarding gate in autoConnectTarget. Keep legacy onboarding persistence for compatibility, but no longer let it control startup UI/connection. Browser missing-host BridgeSetup remains; VS Code retains status/error recovery and Agent settings without a welcome list.

## Feishu permission routing correction

- Interaction hooks must use the local session ID rather than main/group task kind. UI-origin main prompts carry the selected permission policy into the task snapshot; auto/unattended policies bypass permission cards while questions/plans remain interactive. Feishu-origin tasks default to ask.

## UI-origin bound-group interaction parity

- Host-generated permissions/questions/plans in Feishu-bound ordinary sessions delegate to the same daemon interaction coordinator. A dedicated IPC connection waits for the result without blocking the main event/control connection; unbound sessions retain their existing UI route. Auto permission policy is handled before delegating.

## Feishu Agent workflow mode parity

- Persist workflow ModeID independently from permission Policy for main/group sessions. UI config sync updates desired mode/policy; running tasks retain their snapshot and subsequent tasks apply pinned mode before session creation and prompt. Plan must not be overridden by automatic permissions.

## Expanded custom connector emoji picker

- Store the emoji catalog as embedded JSON in internal/connectors and import the same file into the panel so backend validation and UI choices cannot drift. Default to 🌿 and retain older choices. Extract a portal picker with viewport-constrained positioning, tab keyboard navigation and selected-button focus. CustomConnectorModal sends the selected icon through its existing save flow.

## Patch release 0.6.2

- Publish the accumulated per-session configuration, Feishu interaction/settings synchronization, connector emoji, and startup refinements as 0.6.2. Build all platform artifacts locally, publish checksums with GitHub Release, then install the local macOS arm64 build.

## Edit-resend and cross-end ordered conversation history

- Editing preserves only the prefix before the replaced user message; discard obsolete ACP bindings, queued messages, streams, artifacts and interactions. Never restore old snapshots into a new branch. Apply to both plugins and Feishu main/bound groups.
- UI-origin prompts for Feishu-bound sessions are executed by the same daemon queue as Feishu-origin prompts. Seed retained UI history with stable message IDs before the first cross-end turn, invalidate outdated ACP context when history adds missing UI messages, and rebuild from prior journal messages when needed. Same-session turns serialize; unrelated sessions remain parallel.
- Incoming Feishu messages scroll only the selected conversation when the scheduler accepts execution, not when queued or replayed. Acceptance carries stable message ID for deduplication.
- Add a branch revision to daemon task/event snapshots and a reset endpoint for group/main journal history. Reset only idle queues (reject concurrent reset), clear old ACP context, and ignore obsolete revisions in the panel. Non-Feishu edit resets clear provider bindings and reject retired ACP replay.
- Delivery changed by user request: after verification publish browser v0.11.3 and VS Code v0.6.3, then locally install both releases.

- Daemon turns use a fresh ACP session and reconstruct prior conversation from the ordered journal (existing context budget applies), avoiding stale shared ACP persistence or session/load fallback. This intentionally prioritizes cross-end history correctness over reuse; retained user/assistant history is canonical, while transient tool traces are not replayed to the Agent.

## Release 0.6.3

Publish verified conversation branch isolation, ordered UI/Feishu history and accepted-message scrolling using local multi-platform builds; install macOS arm64 locally.

## Feishu/UI concurrency hotfix

Root cause chain (code inspection plus the 2026-12-30 incident journal):

- `groupPollLoop` calls `syncGroups` every 30s and `syncGroups` held `d.groupMu` across `ChatList` and `ChatMembersList` lark-cli calls (each up to 30s). `submitPanelConversation` (`feishu.panelPrompt`) takes the same `groupMu`, so a panel send could block for an entire poll.
- Daemon IPC (`ipc.go handleConn`) handled requests serially per connection. The Host shares one connection for every connector command, so a blocked `feishu.panelPrompt` queued `feishu.mainCancel` behind it. The Host relay times out at 10s; the panel had already called `finishTurn` and later sends rolled back their optimistic message on the rejected promise. The Feishu turn then ran to its own 15-minute timeout and the panel stayed silent.
- `feishu.mainCancel` only cancelled the active task, never dropped queued daemon tasks, never notified the panel, and silently returned `cancelled:false` when it could not resolve the chat key.
- For daemon-bound sessions, panel "send now" bypassed interrupt handling and appended to the daemon queue only.
- `drainQueue` had no panic recovery and `q.running` was cleared only by the loop exit, so a panic left the queue permanently running.

Fixes (Phase 0, both plugins):

- `handleConn` serves every request in its own goroutine, so long handlers (interactions, cancel waits) never stall other commands on the same connection.
- `syncGroups` and `handleMemberEvent` fetch chat lists and members outside `groupMu` and apply member snapshots to freshly loaded state; the periodic poll no longer blocks conversation commands.
- `feishu.mainCancel` resolves the chat key from `chatKey`, the session binding, or the active task's session; cancels the active task; drops queued tasks (default, opt out with `dropQueued:false`); waits for the active task up to `waitMs`; broadcasts `feishu.busy{cancelled}` and `feishu.queuedCleared`; and returns `{cancelled, reason, chatKey, activeMessageId, droppedQueued, droppedMessageIds, revision}`.
- `feishu.panelPrompt` accepts `interrupt:true`: drops queued daemon tasks, cancels and waits for the active turn, then enqueues the new prompt. Panel "send now" uses it; Stop awaits the cancel ack before clearing its running state.
- `drainQueue` guards a single draining loop, recovers per-task panics, and a 30s watchdog recovers `running && !draining` queues.
- Host relay timeouts are raised for prompt and cancel commands; the panel surfaces `feishu.panelPrompt` and `feishu.mainCancel` failures and drops optimistic revision bumps in edit-resend and checkpoint restore.
- Daemon logs cancel, interrupt, queue-drop and rejected-prompt outcomes so `daemon.log`/`host.log` carry the state transitions needed for future diagnosis.

Phase 1 (unified single-runtime daemon) remains the structural fix; this hotfix removes the failure modes without changing ownership yet.

## Release 0.6.4

Publish the Feishu/UI concurrency hotfix that keeps daemon cancel and panel prompts responsive under in-flight turns, via local multi-platform builds; install macOS arm64 locally.

## Single conversation runtime

- `feishu.panelPrompt` accepts panel-only sessions (no binding): `submitPanelConversation` maps them to kind `panel`, queues by session ID and stores per-session revisions in `FeishuState.panelRevisions`. Panel history seeds the journal only while the journal is empty; afterwards the journal is authoritative. Resets replace the branch, and edit-resend/regenerate keep the replacement user message in the new branch immediately (`feishu.historyReset` carries it so the panel and journal agree).
- `processTask` handles `panel` tasks without requiring Feishu configuration: no group/main state defaults, no Feishu card or reaction; the prompt rebuilds context from the journal (`BuildJournalContext`), streams `feishu.update`/`feishu.accepted`/`feishu.busy`/`feishu.message` keyed by the local session ID, and interactions publish snapshots only (`makeInteractionHook` skips `SendCard` when profile or chat ID is empty). Channel prompts (`channel:true`) run a turn without journaling a visible user message (takeover/bridge nudges).
- Daemon artifacts: `processTask` snapshots the workspace outputs directory around a turn and broadcasts `feishu.artifacts` when a single turn is active; the panel patches `session.artifacts`.
- Host: `connectorDaemonLoop`/`connectorDaemonCall` always ensure the daemon service (15s backoff) instead of only when Feishu is configured. `sendConnectorsState` includes all journal sessions (`JournalSessionIDs`) so a reopened panel resyncs from the journal; the panel's journal merge uses `panelRevisions` when no binding exists.
- Panel: `requestSession` is a no-op and every session uses the daemon paths (`daemonSession` always true): edit/regenerate/restore use `feishu.panelPrompt` resets, stop uses `feishu.mainCancel` with the acknowledgement, send-now passes `interrupt`, and steering is disabled.
- `agentrun`: workspace policy auto-approves file-edit permissions (`workspaceWritePermission`), unattended auto-answers cursor questions and plans with `autoCursorResult`.

## Release 0.6.5

Publish the single conversation runtime (panel and Feishu conversations execute in the connector daemon) using local multi-platform builds; install macOS arm64 locally.

## Cross-end queue and interrupt consistency

- The daemon queue is the single queue for every conversation. Panel submissions made while a turn is running go through `feishu.panelPrompt` right away and are queued by the daemon (`feishu.queued` broadcast carrying `source` and attachments). The panel keeps `queues` as a view of that queue: `feishu.queued` adds or updates entries, `feishu.accepted` and user journal messages (`feishu.message`) remove them when the task starts, `feishu.queuedCleared` removes dropped ones, and `connectors.state` includes a `queues` snapshot (`feishu.queuedSnapshot`) so a reopened panel restores the list. The panel no longer flushes a local queue on `feishu.busy:false`, and Feishu-queued messages are no longer `pending` chat messages, so `flushSteerHold` cannot resend them as panel prompts.
- `feishu.panelPrompt` with `interrupt:true` (Send now) holds the conversation queue (`chatQueue.hold`) while it cancels the running turn (`interruptConversation` keeps queued tasks and marks the cancelled turn superseded). When the request's `messageId` matches a queued task, the daemon promotes that task to the front instead of creating a duplicate, preserving its origin (a promoted Feishu message is still replied to as a Feishu reply); otherwise the new prompt is prepended. The hold keeps `drainOnce` from starting the next queued task until the replacement is in place, so Send now runs next while other queued entries stay queued behind it.
- `feishu.updateQueued`, `feishu.dropQueued` and `feishu.reorderQueued` edit, drop and reorder queued tasks for the panel queue list; `feishu.queuedSnapshot` returns the current queue per session for `connectors.state`.
- `feishu.mainCancel` keeps its default drop-queue semantics: Stop cancels the active turn, drops the pending queue (now including panel-queued tasks) and broadcasts `feishu.queuedCleared` so the panel's queue list clears in sync.

## Idle-based execution timeout

- `agentrun.Run` replaces the fixed 15-minute `context.WithTimeout` with an idle watchdog: a child context is cancelled only after `DefaultIdleTimeout` (5 minutes; `Options.Timeout` overrides it in tests) passes with no activity. Every ACP `session/update` (message/thought chunks, tool calls, plan/option updates) and every permission/question/plan request resets the timer.
- Pending interactive prompts hold `activeInteractions` while the user answers; the watchdog treats that period as activity, so waiting on an interaction card never times out a turn. The timer is touched again right before `session/prompt` is sent, and a timeout is still reported as `execution timed out` while parent cancellation reports `context.Canceled`.

## Release 0.6.6

Publish cross-end queue mirroring (Feishu entries shown in the panel queue list), the idle-based turn timeout, and the pinned option / per-conversation model fixes; build locally for six targets and reinstall locally.

## Composer capabilities follow the selected conversation

- `session.config` from the panel now applies the selected conversation's model to the Host metadata ACP session (`Host.applyDesiredConfigToPrepared`): it updates `pendingModelID`/`catalog.CurrentID`, calls `applyVirtualModel` and republishes models/options. With the single daemon runtime the panel no longer sends `session.use`, so without this step OpenCode's prepared metadata session stayed on its default model and its model-specific `thought_level` option disappeared from the composer when opening or switching to an existing conversation.
- `verify-agent-modes.mjs` covers a `session.config` model switch on the OpenCode shape, `verify-composer-opencode-options.mjs` reproduces the restored-conversation effort pill end to end, and `verify-agent-modes-ui.mjs` asserts the agent switcher, model picker, engine mode switch and permission mode switch are present and switchable.

## Agent-initiated switching for Agent / model / effort / engine mode / permission

- `sessionctl` CLI adds `--mode <mode-id>` and `--permission <ask|workspace|auto|unattended>` to `sessions switch`; daemon `handleFeishuSessionConfigCommand`/host `handleSessionConfigCommand` accept them with the same "at least one of" rule and validate permission values against `protocol.AgentPolicy` (engine modes are validated against synced `availableModes` when present). Both `config` responses now include `modeId`, `policy`, `availableModes` and `availablePermissions`.
- Daemon `FeishuState` gains `panelConfigs` (per-panel-session desired provider/model/optionValues/modeId/policy/availableModes/revision). `submitPanelConversation` snapshots the panel request's configuration there for panel-only conversations; `feishu.executionConfig` and `sessions switch` update main/binding/panel records in one place and broadcast `feishu.sessionConfig` with the full configuration. `switch` also updates pending queued tasks for that session so the next queued turn uses the new desired config while the active task's snapshot stays untouched.
- `connectors.SessionConfigSkill` and host `sessionConfigPromptPreamble` include Mode, Permission, permission values, engine mode ids (when known) and the expanded `sessions switch` usage/instructions; `daemon_feishu.go` passes `task.ModeID`/`task.Policy` into the prompt. Host/daemon `session.config` sync carries `modeId`/`policy` end to end.
- Panel `applySessionConfigPatch` handles `policy` alongside `modeId`; daemon `feishu.sessionConfig`/`feishu.executionConfig` events update the selected session's controls immediately and refresh connector caches. `handleConnectorsState` adopts `panelConfigs`/binding/main mode/policy for the selected session, and selection effects re-adopt stored per-session execution config; `ui-state`/panel persistence stays the source for UI controls while `feishu.sessionConfig` remains the daemon authority.

## Daemon session attribution and tool discoverability

- Daemon `processTask` records each `tool_call`/`tool_call_update` tool trail per local session (`command_attribution.go`). `feishu.resolveCommandSession` lets the Host resolve a browser command id (falling back to `browser/commands`, then a single active task) to the local session id, so page commands, artifacts and takeover cards carry the local conversation id instead of relying on Host-side ACP runtimes that no longer execute daemon turns.
- Panel page-tool and card matching accept the local session id as well as legacy ACP ids (`localIdForAcp`, `cardBelongsToSession`, `continueAfterBorrow`, `continueAfterTakeover`); daemon turns send `control.anchor` for the local session id, panel `feishu.busy:false` sends `control.park` to park holds when a turn ends, and the control list looks up the selected conversation by local id first.
- `sessionctl` CLI adds `sessions help`/`--help` and documents the mode/permission flags, values and the panel-open requirement for management commands. The Host writes a heartbeat file (`host.alive`) while watching session commands; the daemon checks it before forwarding and fails fast when the Host is gone. The browser service worker and VS Code extension immediately answer `sessions.commandResult {ok:false}` with a clear error when no panel/webview is open.
- Tests cover mode/permission switching (panel-only and bound), queued task adoption, daemon command attribution, CLI help/config fields, and the sandbox e2e flows `verify-session-switch.mjs` and `verify-page-takeover-daemon.mjs` in addition to the existing conversation lifecycle suite.


## Release 0.6.7

Publish the Agent session-switching tools (mode/permission support end to end) and fast-failing session management commands; verify with the Go suites and composer capability checks.

## UI polish implementation notes

- Neutral interaction tokens: `--hover` is the lighter neutral gray overlay and `--hover-strong` the slightly heavier active/selected overlay, both with equal RGB channels in dark and light themes. Session rows use `::before` with `--hover` for hover and `--hover-strong` for selected so no `bg-*` utility is needed.
- Hairlines: a `.cs-edge` family draws `inset ... 0.5px var(--cs-edge-color)` and composes `--tw-shadow` / ring variables. `--cs-edge-color` defaults to `var(--line)` and is overridden with arbitrary-property classes for focus/hover colors. Markdown, composer, datepicker, preview and editor CSS use equivalent 0.5px inset shadows (deliberate 2px dashed dropzone and 3px blockquote rules stay as-is).
- Default cursor: a global rule sets `cursor: default` on buttons, role=button/switch/menuitem/tab elements, anchors and `.cursor-pointer`; existing pointer utilities are replaced. Resize handles keep `col-resize` and the image preview stage keeps grab/grabbing.
- Disabled list cards use `opacity-75` consistently with the Agents page. Connector/quick card action groups are hover-only with 24px spacing; quick command cards place content, actions and switch on one vertically centered row; scheduled-task cards keep their layout and reveal their bottom-right actions only on hover.
- Cron history rows reuse session-row pseudo-element hover/active styling, the split defaults to 160px (min 160px, max 50% of content), and the two header bars drop their bottom rule.

## Conversation latency and context-usage ring reliability

- Workspace IndexedDB cache stores `meta` plus one record per session under the workspace-scoped key; legacy single-record entries migrate on first load. Panel persistence tracks cheap per-session fingerprints and calls `saveStatePatch` with only changed sessions plus the full id order.
- `ui.state.set` gains `patch: true` + `sessionOrder`; Host `uistate.SavePatch` splits global/workspace settings, merges global preferences via `MergeGlobal`, reads only the workspace index (never hydrating unchanged bodies), merges changed sessions with tombstones/multi-window newest-wins rules into the index, preserves the writing window's `sessionOrder` (appending sessions only another window knows about), writes only changed `sessions/<id>.json` bodies, and prunes orphans. Legacy full saves remain supported; `TestPatchUpdatesOnlyChangedSessions` and `TestPatchPreservesSessionOrder` cover the changed-body, tombstone and ordering contracts.
- Host `hello`/`status` advertise `uiStatePatch`; the panel falls back to full state for older hosts. Context usage is persisted as `contextUsageBySession` in the mirrored state and restored by `fromPersisted`, and the panel round-trips it through patches so the ring survives reloads.

## Scheduled-task idle timeout

- `internal/automation.RunJob` replaces its fixed 15-minute `time.AfterFunc` with an idle watchdog: `runIdleTimeoutDefault` is 5 minutes (same silence window as `agentrun.DefaultIdleTimeout`), with `OPENSIDER_AUTOMATION_TIMEOUT_MS` overriding the silence window for tests/debugging. Every ACP `session/update` (text/thought chunks, tool calls, plan/option updates), permission request, cursor interaction and prompt start touches an atomic activity clock; the watchdog only cancels the ACP client when the gap since the last activity reaches the window.
- Timeout classification accepts both an ACP error and a graceful `stopReason: "cancelled"` response to the cancel request, recording `execution timed out` (user stop still records `run interrupted`). `automation_test.go` covers a streaming run that lasts longer than the configured idle timeout and a silent run that times out after the configured gap.

## Feishu group ordering

- `FeishuBinding` gains `lastCompletedAt` (Unix ms). The daemon `finishTask` persists the turn completion timestamp on the matching group binding and broadcasts `feishu.binding`, so panels keep a fresh completion time without waiting for a state refresh. `SortedBindings` (used by `bindingsSlice` and Host `connectors.state`) sorts snapshots by `lastCompletedAt` descending, then `updatedAt`, `createdAt`, and `chatId` ascending, removing Go map iteration randomness.
- Panel `feishu.binding` handlers replace an existing binding in place instead of removing and appending it. `FeishuGroupsPage` freezes its display order on load using `lastCompletedAt` and the latest assistant journal message timestamp for that session (descending, with deterministic tie-breaks); later bindings updates keep existing positions, new chats append, and search filters over the frozen order. The pure helper lives in `feishu-groups-order.ts` with unit tests.

## Connector delete popover and run-history splitter width

- `ConnectorsPage` replaces `ConfirmDialog` with `ConfirmPopover`, keeping an anchor ref for the hover action delete button and passing the connector title via the same `Delete · {name}` popover header and `connectorsDeleteConfirmDetail` description pattern used by scheduled tasks.
- `AutomationHistoryPage` renders the split-resize indicator at `w-[0.5px]` in both default and hover/focus states, expanding to `w-[3px]` only while `draggingSplit` is active.

## Non-clickable connector and quick-command cards

- `ConnectorsPage` renders the card content as a non-interactive `div[data-card-content]` instead of a clickable button; the explicit hover Edit action and primary Configure/one-click buttons remain the only entry points. `QuickListPage` drops the card role, tab index and click/key handlers, keeping the hover Edit action as the edit entry point and using a non-interactive card class without an active press state.

## Feishu event consumer lifecycle and consecutive queued messages

- `Daemon.restartFeishu` stops the previous consumer generation (cancel + wait on a `consumerDone` channel) before starting new consumers, and `RunDaemon` waits for consumer shutdown on SIGINT/SIGTERM. `runConsumer` starts `lark-cli` in its own process group, terminates the whole group on context cancellation, and kills leftover group members after `cmd.Wait` so wrapper and Node children cannot linger as orphans competing for Feishu long-connection events.
- A per-home registry (`connectors/event-consumers.json`) records active consumer process-group ids; `RunDaemon` calls `cleanupStaleConsumerProcesses` at startup, validates that a recorded group still looks like `lark-cli ... event consume ...` for the stored profile, kills it, and clears the file. Tests cover process-group termination and stale cleanup, plus two consecutive `handleMessageEvent` group messages queueing while a turn holds the queue.
- `EnsureServiceAndDaemon` skips `InstallDaemonService` when `OPENSIDER_DISABLE_DAEMON_SERVICE=1`, so sandboxed verification hosts start a detached daemon under the sandbox `HOME` and never overwrite the real user's LaunchAgent/systemd task. Detached sandbox daemons also receive `OPENSIDER_DAEMON_PARENT_PID` and stop their consumers when the owning Host disappears.

## Live CoT stage height stability

- `turn-stage.ts` exposes `liveStageId(messages, isRunning)` instead of a sticky staged id: a live stage exists only while running and the last settled message is an assistant without `durationMs`. Finished turns and opened history never receive the `.cs-live-stage` class; pending/held steer messages are still skipped by `lastSettled`.
- `useLiveStageFloor` in `ChatPane.tsx` attaches a `ResizeObserver` to the live stage node (both the pending placeholder and `MessageFrame` root while `stage` is true). On mount and on every size change it reads `getBoundingClientRect().height`, rounds up, and writes a larger inline `minHeight` only when the observed height exceeds the previous floor. Because the minimum height itself holds the box at the previous floor, content that shrinks cannot lower the height and never triggers a smaller floor; growth raises it monotonically. The hook keeps the floor in a ref (no React state/re-render per frame) and its layout-effect cleanup clears inline `minHeight` when live ends or the node unmounts, before paint.
- The base `.cs-live-stage` CSS clamp remains the starting floor; because it participates in the measured outer box, the first measurement starts at the baseline and the inline floor never drops below it while live. Ending the turn flips `stage` to false, removing the class and clearing the inline floor in the same commit so the folded message takes its real height. Scroll anchoring and `useThreadFollow` stay unchanged: a grow-only stage means upper messages can only move up during streaming and settle once at turn end.
- `scripts/verify-live-stage.mjs` samples stage outer height and inner content height per animation frame: outer height must not decrease while live even when content height drops after a step swap, and the class/inline floor must be gone after the turn completes. `verify-scroll-stability.mjs` continues to guard scroll offset and reading-position stability.


## Composer border, fade overlap, and quick-card hover stability

- `.cs-composer` uses `box-shadow: inset 0 0 0 1px var(--line)` and `:focus-within` uses the same 1px width with `var(--line-focus)` — the deliberate exception to the 0.5px `.cs-edge` hairline system. The running-state conic `::before` border stays 1px; inset shadows keep the change from affecting layout.
- `.cs-composer-layer` gets a base `z-index: 6` (the expanded-menu rule still raises it to `40`). The transcript fade pseudo-elements live at `z-index: 5` inside `.cs-thread-viewport`; keeping the sticky composer layer above them guarantees the bottom fade cannot paint over the composer's top border at fractional layout boundaries.
- `QuickListPage` adds `min-h-7` (28px) to `[data-quick-row]`, matching the hover action-button height. Revealing `[data-card-actions]` on hover no longer increases the row or card height for commands without a last-used timestamp, and the row's existing `items-center` keeps the content block, actions and switch vertically centered.
- `packages/extension/src/sidepanel/components/AutomationPages.tsx` carries the same quick-card row minimum height as the browser extension.

## ACP Agent catalog, guided installation, and first-run onboarding (2026-12-31)

- **Catalog core (`internal/detect`)**: a dedicated catalog module replaces the legacy top-level `registryAgent` parser. It validates the official registry object (`version/agents/extensions`), parses `id/name/description/icon/repository/website` and platform-keyed `distribution.binary` / `npx` / `uvx` metadata, maps platform keys to runtime GOOS/GOARCH and marks unsupported platforms separately from installation. The embedded snapshot is the first offline fallback; a per-plugin atomic cache under `paths.SidebarHome()` is refreshed when older than 24 hours with bounded timeout/body size, and failures keep the last-known-good entry set. Detection never invokes `npx`/`uvx` or install commands.
- **Canonical union and shared resolution**: known registry IDs are mapped to existing built-in provider IDs through an explicit verified alias table (for example `claude-acp -> claude`, `codex-acp -> codex`, `github-copilot-cli -> copilot`; aliases verified individually). Unknown registry entries keep stable registry-derived IDs; built-in/local extras are always preserved. Sanitized catalog entries and locally resolved launch metadata are persisted atomically in the shared per-plugin location, so Host detection/model metadata and daemon `resolveAgentForChat` / `agentrun.resolveAgent` resolve installed catalog Agents without network access or a running Host. Disabled preferences remain in the existing shared file.
- **Protocol and runtime boundaries**: Go and TypeScript `AgentInfo` gain catalog metadata (description/source/icon key/docs/tutorial key/platform support) plus `lastUsedAt`. Runtime helpers such as `enabledAgentInfos`, `enabledAgents`, auto-connect, composer/Agent selector, automation, session config and Host enable guards filter to installed + platform-supported + enabled entries; Host `setAgentEnabled` validates and counts only installed Agents. Host `lastAgents` lists the full catalog, while uninstalled entries never enter runtime candidate lists.
- **Agent page UI**: `AgentPage` renders full catalog rows with local bundled icons, search, descriptions, installed toggles and action state (helper available -> `一键安装`; otherwise -> `安装教程`; unsupported platform -> non-actionable). The legacy `AgentSetup` catalog-empty branch is removed while `BridgeSetup` remains the missing-Host recovery. A pure frozen-order helper modeled on `FeishuGroupsPage` / `nextFrozenBindingOrder` sorts once on page entry/first data snapshot, patches rows in place on subsequent updates, appends newly discovered IDs, drops missing IDs, preserves order under search, and re-sorts only on remount/re-entry.
- **Guided installation and polling**: guide creation follows `startConnectorSetup`'s ordinary-session + `sendDaemonTurn` pattern but sets `providerId` explicitly to an installed/enabled/daemon-resolvable helper and does not gate on global `status === "ready"`. The guide prompt treats registry metadata as reference data. An installation record (target/helper/session/deadline) survives panel reload; tabs/buttons coalesce duplicate requests; a 5-second timer polls fresh local detection for at most 10 minutes, coalescing scans, avoiding registry refreshes/probes and cleaning timers on completion/dismissal/expiry/unmount. Detection-confirmed success offers switching only the guide session through existing `session.config` / daemon session-config paths. Auth/config failures are remembered per provider in the attempt cycle so polling keeps detecting without reconnecting the same failed CLI every tick; manual retry resets it.
- **First-run onboarding**: startup waits for hydration, replay readiness and a healthy completed Host scan. Automatic connect tries installed/enabled candidates (remembered, then recent/stable order) once per cycle with failure fallback and cancellation support; it never overwrites an explicit session provider or running turn. Only a healthy scan with zero installed, platform-supported, enabled Agents triggers the once-per-panel notice modal; missing/error/starting/scanning/catalog-loading states are excluded. Tutorial modal exposes verified official docs or safe fallback and manual re-detect; successful detection starts a bounded auto-connect (new user returns to the conversation; helper install prompts guide-session switch).
- **Usage tracking and sorting**: `processTask` records the resolved Agent at actual task start (after dequeue, before execution) for panel and Feishu tasks in shared daemon usage state; Host/panel exposes `lastUsedAt`. Sorting uses usable installed first, remaining installed, uninstalled; within groups `lastUsedAt` desc then stable ID/name. Live updates never reorder an open Agents page; only next page entry recomputes.
- **Tests/harnesses**: focused Go tests cover registry schema/cache/platform/alias union/shared Host+daemon resolution/usable guards/usage start; frontend tests cover frozen order and onboarding/install state transitions. Existing Agent/composer/first-connect/session-model/cross-end scripts remain release gates, plus a new catalog harness and visual checks.

## Session state preservation and recovery (2026-12-31)

- Workspace-split `uistate` (`MergeWorkspace` and `writeIndexPatch`) unions sessions by id and carries `deletedSessions` tombstones, so an omitted session in a patch cannot remove files. The shared `host-mirror.ts` now adds `hostAddsHistory` to prefer a strictly richer Host mirror over a partial local cache even when the local `savedAt` is newer, and `mergeMissingHostSessions` (in `recovery-merge.ts`) heals missing history-bearing/pinned/recoveryPending sessions on mirror rejection or hydration without replacing live sessions. `acceptHostMirror` evaluates `hostAddsHistory` against live memory and only for session IDs the panel does not already know, so an older replayed mirror cannot reset panel UI state; same-id metadata-only `recoveryPending` placeholders are upgraded in place by `mergeMissingHostSessions` when the host transcript is available.

## 2026-12-31 design notes

- Panel state drops the persisted `agentMode` policy field; legacy JSON is tolerated and ignored. `agentModeByProvider` remains the Agent-mode memory. Host/daemon policy defaults become empty for panel paths and explicit Feishu/automation/utility/title paths remain unchanged.
- ACP `configOptions` category `permissions` options already forwarded by Host `pushableOptions` are now rendered by `PermissionOptionSelect` and applied through `agent.setOption`/daemon `OptionValues`.
- Automation notification config is persisted per job (`notify.bot`, `notify.groups`, `notify.groupChatIds`), and `NotifyCronResult` supports multi-group fanout. Scheduled-task card UI hides `lastError` while detail keeps it.

## Panel interaction card lifecycle (2026-12-31)

- Keep resolved entries in `mergeInteractions` state and daemon snapshots for stale-pending protection, but render only the earliest unresolved interaction (`pendingInteractionForSession` ordered by `expiresAt`) for the selected local session. Confirmed cards disappear immediately and concurrent pending interactions queue one at a time.
- Panel-origin turns no longer inherit legacy permission policy (`PermissionPolicy` is empty), so ACP permission requests now reach daemon interaction cards; previously resolved states were rendered permanently as summary cards and stacked across repeated confirmations.

## Live Agent model catalog refresh (2026-12-31)

- Add panel→Host `models.refresh` (`providerId?`, `force?`) in both plugins. Provider state tracks `modelsRefreshActive` / `modelsRefreshQueued` / `modelsRefreshedAt`: requests coalesce per provider, automatic refresh uses a 15s TTL, explicit `force` bypasses it, and `connectSeq` drops stale results without touching the active runtime or user state.
- Refresh sources: run the profile's CLI `ListModels` command first when configured (Cursor / OpenCode, fresh process reads current config); if absent or empty, start a short-lived ACP probe client (`startProbeClient` → `Initialize` → `session/new`) and read the latest `configOptions` / `session.models`, then stop it. Copilot keeps its fallback catalog.
- Add `models.ReconcileCatalog(previous, fresh)`: non-empty `fresh` controls membership and order; preserve a richer previous display name when fresh falls back to the ID; keep previous `CurrentID` when still present, otherwise use fresh `CurrentID` or first model; empty fresh keeps previous so failures never blank the picker. Publish the reconciled catalog through `sendModelsFor`.
- `ModelSelect` calls `ChatPane.onRefreshModels` when opened (`menu`: force, 750ms UI dedupe); App refreshes forcibly on window `focus` / visible `visibilitychange` (`focus`: force, skipped within 2s of any refresh and throttled to 8s, bypassing the Host TTL) and non-force when hydrated + ready (`auto`, 15s dedupe). `refreshModelsFor`, `absorbSessionOptions` and `absorbConfigUpdate` update the refresh timestamp.
- `automation.models` gains `refresh?: boolean`; Host bypasses the 5-minute automation model cache when set and `AutomationModal` requests refresh when loading the selected Agent's models.
