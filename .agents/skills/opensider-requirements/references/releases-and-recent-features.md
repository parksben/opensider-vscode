## Composer popup stacking

- Composer menus must appear above both pinned and overlay session lists. Closing a menu restores the normal composer/list stacking without changing copy or interaction.

## Native Feishu quote and custom connector emoji

- UI-origin Feishu replies use a native Markdown quote with the blue user-message prefix and no simulated column or extra padding. Multiline user text stays quoted.
- Custom connectors use selectable emoji icons, defaulting to 🔌. Creation and editing expose an Icon / 图标 selector with 🔌, 🧩, 🛠️, ⚙️, 🤖, 📡, 🌐, 📦, 🗂️, 💡; built-in icons remain unchanged and legacy custom icons fall back to 🔌.

## Run-history divider hover width

- Hover and keyboard focus highlight the divider while keeping its width at 1px. Only active pointer dragging thickens it; release restores 1px.

## Feishu interactive cards synchronized with panel

- Main and group daemon tasks expose permission, question, and plan requests in both Feishu and the panel. One successful response settles the request exactly once and marks the other card operated; expired/cancelled requests cannot be revived.
- Reopening the panel retrieves daemon interaction snapshots, including recent resolved states, scoped by local session. Ordinary Host interactions keep their existing route and must not collide with daemon IDs or silently auto-authorize daemon requests.

- Custom connector icon selection is forwarded through Host save payload into CustomInput.Icon; otherwise form selection never reaches persistent storage.

## Direct conversation startup

- Startup opens the conversation instead of the legacy Agent welcome list. Agent detection and automatic connection work on fresh and existing installations; connection progress stays in the composer. Preserve explicit missing-host guidance and existing Agent settings/retry/cancel paths.

## Feishu permission routing correction

- Interaction hooks must use the local session ID rather than main/group task kind. UI-origin main prompts carry the selected permission policy into the task snapshot; auto/unattended policies bypass permission cards while questions/plans remain interactive. Feishu-origin tasks default to ask.

## UI-origin bound-group interaction parity

- Host-generated permissions/questions/plans in Feishu-bound ordinary sessions delegate to the same daemon interaction coordinator. A dedicated IPC connection waits for the result without blocking the main event/control connection; unbound sessions retain their existing UI route. Auto permission policy is handled before delegating.

## Feishu Agent workflow mode parity

- Persist workflow ModeID independently from permission Policy for main/group sessions. UI config sync updates desired mode/policy; running tasks retain their snapshot and subsequent tasks apply pinned mode before session creation and prompt. Plan must not be overridden by automatic permissions.

## Expanded custom connector emoji picker

- New and legacy-unset custom connectors default to 🌿; preserve saved emoji including 🔌. Choose icons from a categorized popup with Tools / 工具, Technology / 科技, Office / 办公, Nature / 自然, Creative / 创意, Symbols / 符号 tabs. Provide approximately 100 options, selection feedback, scroll, Escape and outside-click dismissal. Built-in icons remain unchanged.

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

## Feishu/UI concurrency hotfix (2026-12-30)

- A Feishu-bound session can run a Feishu-origin turn while the panel sends, queues or stops messages; panel actions must act on the same daemon queue that owns the running turn. Send now interrupts the active turn and drops daemon-queued tasks before submitting the new message; Stop cancels the active turn, clears queued daemon tasks and both ends observe idle. The panel never assumes the interruption succeeded before the daemon acknowledges it.
- Panel sends must not fail silently: the daemon accepts prompts while another session or a queue operation is in flight, and a rejected send keeps the error visible instead of silently dropping the optimistic message.
- Daemon queue state must self-heal: a task panic or an orphaned running flag must not wedge a session queue. Every exit path clears running and a watchdog recovers stuck queues.
- The daemon journal revision is authoritative: the panel stops bumping its local revision optimistically on edit-resend and checkpoint restore, and adopts the revision returned by the daemon.
- Both plugins (browser and VS Code) ship the fix as patch releases.

## Release 0.6.4

Publish the Feishu/UI concurrency hotfix that keeps daemon cancel and panel prompts responsive under in-flight turns, via local multi-platform builds; install macOS arm64 locally.

## Single conversation runtime (2026-12-30)

- Every conversation — panel-only and Feishu-bound alike — executes in the connector daemon: one queue, one journal, one interaction coordinator and one turn state machine. The extension Host no longer runs ACP turns; it keeps agent detection, model/mode/option catalogs, title generation and UI state, and relays daemon events. Feishu connectors only relay messages in and out.
- Panel sends, send-now, stop, edit-resend, regenerate and checkpoint restore use the same daemon commands for every session. Panel journal revisions are authoritative for panel-only sessions too, and daemon journals resync to a reopened panel.
- The daemon is installed and kept running even when Feishu is not configured, so turns keep running with the browser or VS Code closed.
- Steering (Host-ACP-only) is replaced by the queue plus send-now interrupt. Permission, question and plan prompts use the daemon interaction cards for every session; workspace mode auto-approves file-edit permissions and unattended auto-answers questions and plans.
- Auto artifacts in the browser panel are collected by the daemon from the workspace outputs directory per turn.

## Release 0.6.5

Publish the single conversation runtime (panel and Feishu conversations execute in the connector daemon) using local multi-platform builds; install macOS arm64 locally.

## Cross-end queue and interrupt consistency (2026-12-30)

- All queued messages — whether sent from the panel or from Feishu — live in the daemon queue and are rendered by the panel in the same queue list. A Feishu message that arrives while a turn is running is listed as a queue entry, never as a pending chat bubble.
- Send now interrupts the running turn, promotes that queued message to the front of the daemon queue and keeps every other queued message (from either end) queued in order afterwards.
- Stop cancels the running turn and clears the pending queue; both the daemon queue and the panel's queue list end up empty.
- Queued entries can be sent now, reordered and removed from the panel queue list; editing is offered for panel-originated entries only. The daemon queue stays authoritative and a reopened panel restores the queue list from it.
- Any change touching the conversation pipeline must complete the full conversation lifecycle verification before a release: queueing, send now, stop, restore checkpoint, edit-resend, cross-end panel/Feishu interrupt and continue flows, panel reload and archive/state restore.

## Idle-based execution timeout (2026-12-30)

- A conversation turn must not be aborted because of wall-clock duration. The timeout only cancels a turn after 5 minutes without new streamed output, tool activity or interaction progress, so long-running tasks with continuous output can finish.
- Waiting for a user's permission, question or plan answer pauses the idle timeout until the interaction resolves.

## Release 0.6.6

Publish cross-end queue mirroring (Feishu entries shown in the panel queue list), the idle-based turn timeout, and the pinned option / per-conversation model fixes; build locally for six targets and reinstall locally.

## Composer capabilities follow the selected conversation (2026-12-30)

- Opening or switching to a conversation must keep every composer capability visible and usable for that conversation's agent and model: agent switcher, model picker, reasoning-effort option, engine mode switch and permission mode switch. Engines that advertise reasoning effort per model (OpenCode) must show the effort option as soon as the conversation's own model is restored, without the user re-picking the model.
- Every change touching the composer, agent connection, model/option discovery or session switching must pass the composer capability regression checks (agent switcher, model picker, effort option, agent mode switch, permission mode switch) before release.

## Agent-initiated switching for Agent / model / effort / engine mode / permission (2026-12-30 continued)

- The Agent must be able to switch its current conversation's Agent, model, reasoning effort, engine mode and permission mode through the injected session configuration context and the `sessions switch` CLI (`--agent`, `--model`, `--effort`, `--mode`, `--permission`). `sessions config` and the injected context must show the current Agent/model/options/mode/permission, the permission values, and available engine mode ids when known; invalid permission values or unavailable mode ids are rejected with a clear error.
- Switching from either the UI controls or the Agent's tool updates the panel UI immediately (agent/model/effort/mode/permission controls and per-session state), while the currently running turn keeps its bound Agent/model/effort/mode/permission and is not interrupted; the new configuration takes effect from the next turn, including turns already waiting in the session queue.
- Feishu-bound sessions and panel-only sessions share the daemon-owned desired session configuration, so an Agent-initiated switch persists even when the panel is closed and is adopted by the panel when it reopens.

## Daemon session attribution and tool discoverability (2026-12-30 continued)

- Page takeover must keep working for conversations executed by the connector daemon: workspace browser commands written by a daemon turn are attributed to that conversation's local session id, the tab-control list keys on the same id, and the side panel shows the held pages for the selected conversation. Turn completion parks the hold and late commands do not re-take the tab.
- Every capability exposed to Agents must have a discoverable CLI path and clear failure mode. `sessions help`/`--help` and `sessions config` expose the remaining flags (`--mode`, `--permission`) and available values. Session config/switch work without the panel open; session management commands (list/get/create/update/delete) fail fast with a clear error when the OpenSider Host or panel is not reachable instead of waiting for a long timeout.
- Daemon-run turns must never be interrupted by switching an Agent/model/effort/mode/permission; the switch applies to the next turn, including queued tasks, and the composer controls update immediately.


## Release 0.6.7

Publish Agent-initiated switching for Agent, model, reasoning effort, engine mode and permission mode with immediate next-turn UI sync, plus fast-failing session management commands with discoverable CLI help.

## UI polish: list states, hairlines, and card actions

- All list pages (Agents, Connectors, Scheduled tasks, Quick commands) use the same disabled language as the Agents page: a disabled card is slightly faded/grayscale as a whole.
- Clickable elements share a neutral hover state (lighter neutral gray) and active state (slightly heavier neutral gray) with no color hue. Session rows keep their pseudo-element implementation rather than switching to a background utility.
- Clickable elements keep the default cursor; do not show a pointer hand on hover.
- Every 1px hairline border is rendered as a 0.5px inset box-shadow instead of a CSS border: cards, inputs, separators, menus, table cells, editor/preview chrome included. The composer input is the explicit exception: its border stays 1px in both idle and focus states.
- Scheduled-task execution history: the two content column header bars have no bottom rule. The left history list defaults to 160px, is at least 160px, never exceeds 50% of the content width, and its drag clamping adapts to that range. Its row hover/active styling follows the session list.
- Connector cards: action icon buttons have no gap between them; the action group has 24px spacing to the content and to the switch, and buttons exist only while the card is hovered (removed from layout and margins otherwise, while the switch keeps at least 24px from the content). Built-in connectors also expose the edit button, never show a delete button, and delete icons use the danger color.
- Quick-command cards: content, hover-only action buttons and the switch sit on one row, vertically centered in the card, with 24px between each group.
- Scheduled-task cards keep their current layout; only the bottom-right action buttons are shown on card hover.

## Conversation latency and context-usage ring reliability (2026-12-30 continued)

- The composer context-usage ring must reliably appear from Agent `usage_update` events and persist per conversation so reopening the panel keeps it.
- Incremental state persistence and mirroring must not rewrite or resend unchanged large pinned transcripts; checkpoints/persists only carry changed sessions.
- Host state patches must preserve multi-window workspace merge semantics, tombstones and the shared global preferences file.

## Scheduled-task idle timeout (2026-12-31)

- A scheduled-task run must be cancelled only after a continuous period of silence (default 5 minutes) with no streamed output, tool activity or Agent interaction request, not after a fixed wall-clock duration from prompt start; long tasks that keep producing output or tool updates must be allowed to finish.
- When the idle watchdog fires, the run still records `execution timed out`; a user stop still records `run interrupted`.

## Feishu group ordering

- The Feishu group settings list sorts on load by each bound group's last completed conversation time (latest assistant reply; fallback to binding timestamps), newest first with a deterministic tie-break. After the page has loaded, incoming conversation or binding updates must not reorder existing cards; newly discovered groups append and removed groups disappear. Search filtering preserves the frozen order.

## Connector delete popover and run-history splitter width

- Deleting a custom connector uses the same adjacent confirmation popover as scheduled-task deletion, anchored to the delete button. The confirmation copy states the connector name and that its saved credentials, instructions and configuration are permanently removed and cannot be undone.
- In the scheduled-task detail page, the draggable divider between the run-history list and the detail pane is 0.5px at rest and on hover; while dragging, the highlighted bar expands to 3px.

## Non-clickable connector and quick-command cards

- Connector and quick-command list cards are not clickable: clicking the card body no longer opens editing or detail views. Editing, configuration and other actions stay behind their explicit buttons (including the hover Edit action).

## Feishu event consumer lifecycle and consecutive queued messages

- Consecutive Feishu group messages sent while a turn is running must both enter the daemon's conversation queue in order (and appear in the panel queue), rather than the second message being lost.
- Feishu event consumers must never outlive their daemon: shutdown, restart or Feishu reload stops the child `lark-cli event consume` process trees and waits for them; stale consumers left by a crashed daemon are cleaned up before new consumers start.
- Sandboxed verification hosts must not install or replace the user's OS daemon service; they run a sandbox-local daemon with the sandbox home.

## Live CoT stage height stability

- While a turn is live, the stage below the user message must only grow: every new streamed chunk, thought block, tool card or step replacement may raise its height, but a later shorter step must not shrink it or move history and the user message back down. The pending “Thinking” placeholder and the live assistant message share a monotonic minimum height for that turn.
- When the turn ends, the live minimum height is released once so the message settles to its actual folded height. Finished turns are no longer kept staged until the next user message; opening historical conversations never adds a live stage.


## Composer border, fade overlap, and quick-card hover stability

- The composer input border stays 1px (idle and focus) rather than using the 0.5px hairline treatment; the running progress border keeps its existing conic treatment.
- The transcript's bottom fade mask must never paint over the composer: when message content scrolls and the bottom fade is visible, the composer's top border must remain visible.
- Quick-command list cards must not change height on hover or when their hover-only edit/delete actions appear. The content block, action buttons and switch stay vertically centered in the row; cards without a last-used timestamp keep the same minimum row height whether or not an action button is present.

## ACP Agent catalog, guided installation, and first-run onboarding (2026-12-31)

- Both the browser and VS Code plugins list the union of the official ACP registry (`https://cdn.agentclientprotocol.com/registry/v1/latest/registry.json`), existing built-in profiles, and locally detected/configured Agents. Deduplicate only through verified canonical aliases; preserve existing local provider IDs, launch behavior and enabled/disabled preferences.
- Startup uses an embedded verified snapshot plus the last-known-good per-plugin cache immediately; background refresh runs at most once per 24 hours with bounded requests. Offline or registry errors retain the last-known-good catalog and never remove local Agents. Current official icons are bundled locally; future/unknown entries use a generic icon and remote SVG is never rendered inline.
- Catalog listing, installation, platform support, enablement, daemon resolvability and recent usage are distinct states. Only installed, platform-supported and enabled Agents are runtime candidates for auto-connect, composer/Agent selection, automation, session config and enable-count guards.
- Uninstalled catalog entries show `一键安装` when at least one installed, enabled, platform-supported Agent resolvable by the daemon can act as a helper; the currently selected/connected provider need not be ready. When no helper exists, the entry shows `安装教程` instead of a muted `未安装` label. Platform-unsupported entries are non-actionable.
- The installation guide creates a separate ordinary conversation explicitly bound to the helper provider and submitted through the daemon conversation path. It does not interrupt existing turns or modify the source conversation. Registry metadata is untrusted reference data; the helper verifies official installation docs and guides the user, and no remote install command or npx/uvx probe is executed automatically.
- Installation completion is confirmed only by fresh local detection. After confirmation the user is offered to switch the installation-guide conversation (never the source conversation silently) to the installed Agent; declining keeps the helper. For a new user, successful detection auto-connects the new Agent and returns to the conversation.
- Tutorial modal for entries without a helper uses verified official CLI installation docs (or a safe fallback when no verified URL exists): buttons `打开官方安装文档`, `安装完成，重新检测`, `关闭`, and steps: 1. 按官方文档安装 Agent CLI。2. 按需完成配置或登录。3. 返回 OpenSider，重新检测并连接。
- During tutorial/Agent-assisted installation, fresh local detection polls every 5 seconds for at most 10 minutes, coalescing scans, avoiding repeated registry fetches or install probes, cleaning timers, and restoring the original deadline/context across panel reload. Authentication/configuration failures keep useful errors and keep detecting without reconnecting the same failed CLI on every tick; manual retry resets the attempt.
- First-run onboarding waits for hydration, replay readiness and a healthy completed Host scan. It tries installed/enabled Agents (remembered first, then recent/stable order) once per automatic cycle, advancing on failure and stopping on user cancel; if all candidate connections fail, show actual errors instead of claiming no CLI. If no usable local CLI exists, show a modal at most once per panel open/refresh with: `当前未找到可连接的 Agent CLI。你可查看 OpenSider 支持的 Agent 清单，按官方教程安装对应 Agent CLI。安装完成后即可开始使用。` Buttons `查看支持的 Agent` / `稍后`; confirm navigates to the Agents page, later does not loop. Missing/error/host-loading/catalog-loading/scanning states never count as no CLI, and the existing missing-Host recovery remains.
- Agent page order sorts usable installed entries first, then remaining installed, then uninstalled; within groups actual last daemon task-start time descending, then stable name/ID tie-break. Usage is persisted per plugin for both panel and Feishu tasks; selection/probe/title generation/queued-not-started tasks do not count. The visible list order is computed only when entering the Agents page and freezes for the page lifetime, matching Feishu group settings: live usage/status/progress/install/catalog updates patch rows in place without reordering or moving icons; newly discovered entries append, removed entries disappear, filtering keeps frozen order, and re-entering the page re-sorts from fresh data.

## Session state preservation and recovery (2026-12-31)

- A partial webview cache or older window state must never delete Host-mirrored sessions. Host workspace saves union sessions by id with deletion tombstones; a local cache that is a strict subset of Host history yields to the richer Host mirror, and missing history-bearing sessions are merged without overwriting live local sessions or running turns. A stale replayed mirror must not reset panel UI state (drawer pin, active tab, draft) or unarchive ordinary archived sessions when the missing history is already represented locally; only metadata-only recovery placeholders are upgraded in place from host transcripts.

## 2026-12-31：ACP permissions selector, scheduled-task delivery, and card cleanup

- The composer removes OpenSider's custom four-level permission menu and instead renders ACP-advertised `category: "permissions"` select options alongside the Agent mode selector; absent permission options fall back to interactive permission cards. Panel-origin turns no longer use hidden permission policy; Feishu-origin/automation/utility/title policies are preserved.
- Scheduled-task cards hide the duplicate run-error line under the status; the detail page remains the place to see the error.
- Scheduled-task forms add a Feishu-only Message delivery section: Bot is checked by default, Group chats can be checked to select multiple bot-present groups for result-card fanout. Legacy jobs remain bot-only by default.

## Panel interaction card lifecycle (2026-12-31)

- Daemon-synced permission, question and plan cards in the panel must disappear immediately after the user confirms them; resolved "selected" summary cards are no longer rendered.
- At most one unresolved daemon interaction card is shown per local session; additional pending requests surface one by one after the current card settles. Resolved snapshots remain only for stale-replay de-duplication, not for display.

## Live Agent model catalog refresh (2026-12-31)

- After an Agent CLI's model configuration changes following connection, the model picker must show newly added, removed or updated models without reconnecting or restarting the Host: opening the model picker immediately refreshes the selected Agent's catalog, and returning focus to the panel forces a short-deduped refresh so newly configured models appear right away while the existing list stays visible.
- Successful refreshes reconcile against the latest authoritative catalog (new models become selectable immediately, removed models disappear, surviving models keep their display names and current selection, falling back to a valid model when the current one is gone); failed or empty refreshes keep the existing list and never blank the picker. Refreshes coalesce per Agent, stale connection results are discarded, and the scheduled-task model picker also bypasses its long TTL cache when opened.

## Session deletion durability (2027-01-01)

- Deleting a local session must stick across webview reload/reopen even when the Host mirror or cached snapshot still holds a pre-deletion copy. Deletions are persisted as `deletedSessions` tombstones (id → ISO deletion time, pruned after 30 days) and merged/filtered on both the panel and Host.
- Host and panel hydration/merges must never resurrect a tombstoned session from a stale mirror or partial cache; sessions updated after their tombstone (explicitly recreated) survive. Tombstoned sessions are removed from the Host index and their body files are cleaned up by the normal orphan pass.
- Mirror writes carrying a deletion must not wait for asynchronous cache writes: closing or refreshing right after deleting still delivers the deletion to the Host.
- Feishu journal-derived `feishu-group-*` sessions also obey deletion tombstones: journal events at or before the deletion time cannot recreate or merge back into the deleted session, and deleting a group session clears its journal even when no local binding remains. New journal messages after the deletion time may still create a fresh external-group session; active bindings and the Feishu main session keep their journal recovery behavior.

## Agent availability refresh and UI/form polish (2027-01-01)

- Agent availability in the Agents page tracks the machine in real time: uninstalling a CLI and re-entering or refocusing the Agents page triggers a fresh local scan (and stale resolved command caches are discarded), so the row falls back to the existing one-click install or install tutorial action instead of showing a working toggle. Reinstalling the CLI restores it without restarting the Host or clearing data manually.
- Navigation puts Agents directly under Sessions, moves the group-chat settings entry just above Settings without a divider, replaces its Feishu logo with a message-bubble group-chat icon modeled on lucide `messages-square`, and redraws the connector icon as a two-tone plug shaped after lucide `plug`, tilted from lower-left to upper-right with accent seam and cord-collar details so it does not read too thin. Both new icons are scaled to match the visual bounds and stroke weight of the other 28px rail icons instead of filling the full viewBox.
- The Agents page no longer shows a connection progress card; connection progress stays only at the bottom of the chat composer.
- Scheduled-task Cron descriptions now cover the complete accepted 5-field grammar (named months/weekdays, month filters, DOM/DOW OR semantics, lists/ranges/steps and multi-time schedules) while still falling back to the raw expression for expressions that cannot be described naturally.
- Scheduled-task Message delivery is one multi-select dropdown combining the Bot and every group chat, with a check icon for selected rows instead of checkboxes; the persisted `notify` structure stays compatible with existing jobs.

## Long-running work keep-alive guidance (2027-01-02)

- OpenSider's built-in Agent prompt/skill must guide the Agent to keep long-running commands, scripts, builds, downloads and waits active so a turn is not cancelled by the 5-minute idle timeout: avoid 5 minutes of silence in a single step, print or stream periodic progress (for example at least once every 2–3 minutes), split work into shorter stages with progress reports, poll in short intervals instead of one long blocking wait, and prefer commands/scripts with incremental output.
- The guidance is injected on every runtime turn (panel, Feishu, scheduled tasks and legacy Host prompts) and included in the built-in workspace `AGENTS.md` / `CLAUDE.md` skill content; it does not change timeout thresholds or timeout behavior.

## OpenCode permission fallback, artifact display, execution guidance, and tab cleanup (2027-01-02 continued)

- **OpenCode permission fallback**: OpenCode 1.x and 2.x ACP expose only `model` / `effort` / `mode` and never advertise `category: "permissions"` or a permission-tier mode, and `opencode acp` has no `--auto` flag. For OpenCode sessions only, when no native ACP permission option is present, show an OpenSider fallback permission pill in the existing composer position: default `每次询问 / Ask every time`; `自动允许 / Auto-approve` automatically answers only `Allow once` (`allow_once`) permission requests, never `Always allow`, never edits OpenCode config, keeps questions/plans interactive, and explicit deny rules still apply. The preference is remembered per provider (agent) like the existing mode memory, always shows its real state, and never reuses legacy panel `Policy` / `agentMode` state. Both zh and en UI locales must show the finalized copy and tooltips.
- **Artifact links and inline images**: built-in prompt/skill guidance instructs the Agent to emit workspace-relative Markdown for deliverables and images (`[Report](outputs/...md)`, `![Chart](outputs/...png)`, `![Screenshot](browser/screenshots/...jpg)`); old non-conforming outputs need no backward-compatible parsing. In the panel, Markdown links resolving to those workspace artifacts open the existing preview/editor flow instead of an external browser URL; inline workspace Markdown images show a bounded thumbnail and open the existing image preview widget on click.
- **Task execution guidance**: built-in prompt/skill guidance instructs the Agent to use multiple subagents only for large, genuinely decomposable tasks with independent workstreams (not simple/tightly coupled work, with bounded goals, exact inputs, non-overlapping ownership and main-agent browser control), and to keep the number of simultaneously opened/loading browser pages small, matching concurrency to page weight and avoiding multiple heavy pages (Web IDE, Figma/editor, video, large dashboards) at once.
- **Automatic tab restoration (browser plugin)**: the browser extension tracks an explicit per-session/per-turn ledger of tabs it created via `openTab`, closes only those OpenSider-opened tabs when a task ends and removes `[接管中]` / `[Agent]` title marks from reused user tabs; user-opened tabs are never auto-closed and mid-task user closing/tab replacement/session isolation/takeover/unsaved-edit edge cases are handled conservatively.

## Release delivery and upgrade path (2027-01-03)

- **All fixes must ship in a new Release**: the panel compares the installed extension version with the latest GitHub Release tag and `update.md` stops when they are equal. Any behavior fix (including panel revision inheritance, permissions, artifacts, Feishu images and shell/PATH shims) must be delivered in a version-bumped patch Release whose tag matches `packages/extension/package.json`; unversioned `main` commits never reach existing users.
- **Old update prompts keep working**: the update prompt shown by released `0.7.3` points to `main`'s `SKILL.md`, so existing users can resolve the new tag and install the new target-specific VSIX. Skills packaged in the VSIX must be current, and after install the user runs **Developer: Reload Window**.
- **Stable Host must be refreshed reliably**: on activation the new extension must update the stable Host copy under `~/.opensider-vscode/runtime/bin/` from the VSIX's bundled Host when contents differ (SHA-256 comparison, not size/mtime); if the stable copy cannot be replaced (e.g. locked by an old process on Windows), the extension must run the bundled Host rather than silently falling back to a stale stable binary. The new Host must then replace any stale connector daemon.
- **Upgrade compatibility and verification**: upgrading from the previous release must preserve all `~/.opensider-vscode` state and permission data, keep only the single shared Permission Helper App and migrate old Helper/daemon processes in place, and be validated in sandbox by upgrading from the previous released VSIX with existing state and verifying the updated Host version and normal chat behavior.
