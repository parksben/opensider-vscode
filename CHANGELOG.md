# Changelog

[中文](https://github.com/parksben/opensider-vscode/blob/main/CHANGELOG.zh-CN.md)

## 0.6.1

Fix Feishu connector state and main-session Agent/model sync after setup, show Group chat settings only when Feishu is connected, and convert a session's bound Feishu group into an external group (preserving response settings) when the session is deleted.
Polish the chat and settings UI: use a standard loading spinner for the Feishu chat button, remove the redundant success dialog after opening Feishu, skip archived sessions when selection falls back, and refine Feishu copy, the model picker icon, and permission descriptions.

## 0.6.0

Refresh scheduled tasks and quick commands with filterable lists, sticky toolbars, last-run/last-used status, anchored confirmations, and a dedicated run-history page.
Add Agent enable/disable controls and a sidebar/window toggle that opens a focused standalone window, unify the panel background across light and dark themes, and refine session drawer hover and resize behavior.
Hide all restore-checkpoint actions while a turn is running and simplify macOS permission descriptions.

## 0.5.3

Reset stale macOS TCC records for a capability before opening its authorization prompt, so System Settings no longer shows an already-enabled Accessibility switch that prevents the settings page from detecting the grant.

## 0.5.2

Align the fullscreen edit button and refine the Markdown editor top bar with shortcut tooltips and updated overlay hints. Add built-in guidance for parallel repository work using git worktrees, with user confirmation before commit and merge.

## 0.5.1

Localized scheduled-task errors, replaced the one-time task toggle with an automatic time-based enable flow and an Expired marker, and made version-update prompts timely with a one-hour throttle and a fresh check when entering Settings. Also replaced native date/time inputs with a themed picker, switched recurring tasks to a validated cron expression field with live localized descriptions, added a fullscreen two-pane Markdown editor tab for scheduled-task prompts and quick commands with save, undo, redo, and unsaved-change prompts, and added install/update star and issue-feedback guidance.

## 0.5.0

Adds OS-level scheduled tasks with an independent persistent context, and # quick commands with a caret-anchored picker and composer chips. Scheduled tasks and quick commands are managed from compact sidebar modals with final-result-only run history, and one-time task completion, form styling and quick-command interactions were fixed.

## 0.4.9

Fixed the Agent page overflowing in narrow side panels, improved macOS system permissions on older macOS releases, and fixed the composer agent switcher menu not opening. macOS builds now target macOS 13.0, stale permission records are cleared after upgrading so Accessibility grants take effect, and the permission guide uses a normal window level with a single-instance guard.

## 0.4.8

Smoothed session drawer width dragging in both pinned and auto-hide modes by updating width per animation frame without re-rendering the whole app, and renamed the Chinese pin tooltip to 「列表常驻」.

## 0.4.7

Removed the header's bottom divider and title icon, and strengthened the transcript scroll masks with a 36px eased gradient, matching the header background for the top edge and the conversation background for the bottom edge.

## 0.4.6

Replaced the drawer's spring-damped motion with a clean 300ms ease-out slide, keeping the left edge flush with the viewport with no gap during transitions.

## 0.4.5

Refined the session drawer with a hover-on-handle trigger, a 300ms spring-damped slide transition, a 300ms close grace period, and auto-collapse after switching sessions in auto-hide mode.
Generated new session titles from the first user message while the first turn runs, with manual renames always taking precedence.
Hid the Restore Checkpoint action above the running turn while a response is in progress.

## 0.4.4

Closed the skill picker as soon as the `/` query contains whitespace, so spaces no longer get captured by the menu.
Remembered reasoning effort and other agent options per model, restoring the user's choice after model switches, session reloads, and turn resets.

## 0.4.3

Added an interactive conversation navigator and unified overlay scrollbars across the panel.
Refined Settings permission controls with solid actions, ripple feedback, loading states, and more reliable macOS Automation authorization.
Kept skill filtering inline in the composer and refined header navigation with a borderless sidebar toggle.

## 0.4.2

Fixed macOS permission status so Screen Recording and Accessibility show as granted after re-authorization.
Cleared stale TCC records when the ad-hoc Helper identity changes and removed the direct-execution status fallback that could report the wrong process's permissions.
Permission status queries now consistently launch the Helper through LaunchServices with more reliable handling.

## 0.4.1

Added a conversation navigator rail for jumping between user messages in long chats.
Refined the UI with theme-aware auto-hiding overlay scrollbars and a calmer dot rail.
Fixed permission onboarding popping up on reload; it now appears only for live agent tool calls or explicit user action.

## 0.4.0

Redesigned the side panel with a right navigation rail, left session drawer, and dedicated Agent and Settings pages.
Added native system-permission onboarding with a shared macOS Helper and prompt-driven Automation setup.
Added agent-generated session titles, Restore Checkpoint history rollback, and transcript wrapping fixes.

## 0.3.20

Rebuilt sessions now carry the newest conversation turns instead of the oldest ones, so long chats stay on the current task after regeneration, forks, or agent switches.
Oversized messages and tool commands are clipped so recent context is preserved.

## 0.3.19

Full workspace transcripts now use IndexedDB instead of synchronous localStorage.
Streaming persistence and lifecycle ordering are corrected, and unchanged mirror flushes are deduplicated.

## 0.3.18

Streaming ACP updates are coalesced per animation frame, keeping typing and page interactions responsive during long agent turns.

## 0.3.17

Unread steering messages no longer show a misleading new-turn thinking placeholder.
Queue “Send now” interrupts the active turn when steering is unavailable, preserves remaining messages in order, and returns busy-rejected prompts to the front.

## 0.3.16

A reconnect no longer rewrites the agent you picked, or the answer that is still streaming.

- The host pushes its state mirror on every reconnect, and that copy is almost always older than the panel: a running turn's body is not persisted, and a large state takes seconds to land. It is now only restored when the panel has nothing yet — previously every reconnect reverted a fresh agent switch and wiped the running answer.
- Clicking the agent that is already connected repairs the display instead of doing nothing, and `ready` takes the connected provider from the host rather than trusting a selection the stale mirror may have rewritten.

## 0.3.15

Tool calls show up while the agent is working, not only after the turn ends.

- The step currently on stays on screen with its output until the next one starts, so a 400ms tool no longer flashes past empty.
- Thinking, tool and terminal titles can be collapsed mid-run — before, a click did nothing while the turn was running.
- The steer/queue menu now says what each mode does.

## 0.3.14

Steering now waits until the agent has actually read your message.

- While a steering message is buffered, the answer keeps streaming above it and the message is marked "Steering".
- Once the agent finishes a tool batch and starts talking again, that continuation appears below the message.
- Steers sent before the session is ready now wait their turn instead of quietly replacing the first message.

## 0.3.13

Copy images straight out of the preview.

- Right-click an image in the preview and pick "Copy image" — the picture itself lands on the clipboard, not its path.
- A short "Copied" line confirms it, and Cmd/Ctrl+C inside the preview does the same.

## 0.3.12

Copy a message you already sent, attachments included.

- Right-click any of your messages and pick "Copy message": the text goes to the clipboard and its attachments ride along.
- Paste it into the input box and the attachment chips come back with the text.

## 0.3.11

Messages you type while the agent is busy now stay in order.

- A message typed behind one that is still waiting waits too, instead of sneaking into the running turn ahead of it.
- When the turn ends, everything that piled up goes out as a single prompt in the order you wrote it.

## 0.3.10

A message sent while the agent is working now waits its turn on screen.

- While the agent has not read your steer message yet, its answer keeps streaming above it; once the agent accepts the message, the rest of the answer continues below it.
- Messages that cannot be steered (attachments, skills) wait in place with a "Waiting for the agent" line and go out as the next turn.

## 0.3.9

Steering and queueing are now decided by the send mode alone.

- In steer mode a message sent during a run stays in the transcript: text-only messages are injected into the running turn, while messages with attachments (or a skill, or an Agent without steering) show a "Waiting for the agent" line and go out as the next turn.
- Queue cards only appear in queue mode; a steer that arrives as the turn ends is sent immediately instead of being moved into the queue.
- The send-mode pill tooltip now reads "Message send mode: Steer / Queue".

## 0.3.8

The transcript keeps its usual look, and a single `~` is no longer read as strikethrough.

- Chat messages, plan cards and selection results render exactly as before.
- "约 2~3 个工作日 … 再 2~3 个工作日" stays as written; only `~~…~~` strikes.

## 0.3.7

Transcript Markdown gets a real heading hierarchy, and single tildes stop turning into strikethrough.

- Markdown is typeset with Tailwind Typography, themed to the panel: headings step down 20 / 16 / 14.5 / 13.5 px, the document title gets a hairline, and quotes, lists, rules and tables keep proper spacing.
- A single `~` stays literal ("约 2~3 个工作日 … 再 2~3 个工作日" is no longer erased), while `~~…~~` still strikes.
- Inline code no longer carries backticks.

## 0.3.6

The steer pill sits beside the permission pill instead of across the row.

- While a turn runs, the steer pill appears flush after the permission pill in the composer footer, with no horizontal gap between them.
- The context usage ring stays alone on the right, so the footer keeps its left cluster together.

## 0.3.5

Composer pills go flat, and the stage says "Thinking" until the first frame arrives.

- Agent, model, and reasoning-effort pills now match the footer pills: icon plus label, no border, no capsule background, and no chevron until you hover or open them.
- Pills sit flush with each other, and the steer pill moved to the right so it leads the context ring.
- After you send, the stage holds a spinner with a "Thinking" label until the first streamed frame replaces it.

## 0.3.4

The Agent switch moves into the composer, and connecting no longer shifts it.

- Agent, model, and reasoning-effort pills now sit together on the left of the input toolbar; only send stays on the right.
- While the host connects, the row under the input becomes the connection progress with cancel. That row keeps the same height, so the input box never moves when switching Agents.

## 0.3.3

Composer footer spacing and durable queues.

- The footer row now keeps a 6px gap below the composer; the 12px gap to the viewport edge is unchanged.
- Unsent queue messages now survive window reloads and reconnects, including text, attachments, and order.

## 0.3.2

Composer controls move into a footer row below the input.

- Send mode, Agent mode, and permission are now matching dropdown pills in a separate row under the composer; the send-mode Steer/Queue control is no longer a segmented switch.
- The context usage ring sits at the right edge of that row. The input toolbar keeps attachments, mentions, skills, model, reasoning effort, stop, and send.

## 0.3.1

Queue "Send now" steers while a turn is running and never interrupts it.

- A text-only queued message goes straight into the running turn (Hermes `/steer`).
- Attachments, skills, and Agents without native steering keep the message at the head of the queue and send it after the current turn ends. Sending no longer cancels the running turn.

## 0.3.0

Running turns can be steered, and the queue remains an explicit choice.

- While a turn is running, the composer defaults to steering: Enter sends the message into the current turn (Hermes `/steer`) instead of waiting. A Steer/Queue switch lets you queue the next message explicitly.
- Messages with attachments or skills, and Agents without native steering, keep the existing queue behavior; queue edit, remove and Send now still work.

## 0.2.3

macOS stops prompting for text-decoding modules in temporary Agent environments.

- The host now disables `charset_normalizer`'s native `cd`/`md` modules in venvs under TMPDIR, the OpenSider workspace, and `VIRTUAL_ENV`, not only in Hermes' managed runtime.
- A lightweight guard rechecks those venvs while an Agent session runs, so an environment created during a task is covered too.

## 0.2.2

macOS stops prompting for Hermes' text-decoding modules.

- The host moves `charset_normalizer`'s native `cd`/`md` modules aside before Hermes starts, so Python uses the package's pure-Python fallbacks. Ad-hoc signing was not enough: macOS 26 still denied those uv-installed modules because of their protected provenance attribute.
- The uv archive cache is covered too, so an environment built from cache no longer brings the prompt back.

## 0.2.1

macOS stops asking whether to trust Hermes' Python modules.

- The host ad-hoc signs the managed Hermes runtime (`~/.hermes/tools` and `~/.hermes/installs`) before starting the ACP server. This fixes files whose only problem was a missing signature; macOS 26 still denies the provenance-marked `charset_normalizer` native modules, which 0.2.2 now avoids.

## 0.2.0

Hermes Agent can now run in the sidebar, and a streaming turn keeps its place.

- OpenSider detects Hermes' ACP server (`hermes-acp` / `hermes acp`), shows its models, reasoning-effort option and edit-approval modes, and maps the ask / accept-edits / don't-ask levels to the permission policy.
- While a turn streams, the live area keeps a minimum height so the user's message stays put; the next message releases the previous stage.

## 0.1.8

Archived conversations stay out of the panel until you open them.

- Sessions idle for 30 days, or the oldest ones needed to keep the mirrored state under 16MB, are archived automatically every 30 minutes. The transcript stays on disk; only metadata remains in the panel.
- An "Archived" group at the bottom of the drawer restores a transcript on demand, so old chats no longer slow the view down.
- A failed webview message no longer breaks the sidebar: a post that throws, or one sent to a disposed webview, is logged and the next message still goes through.

## 0.1.7

The session list stops moving while several sessions run.

- Sessions are ordered by when they were created, not by the last update, so a running turn no longer reshuffles the drawer on every streamed chunk.
- The today / last seven days / older groups follow the creation time too: replying to an old chat no longer moves it into "today".

## 0.1.6

A running turn survives hiding the OpenSider view.

- Reopening the view mid-turn adopts the live turn, so the composer queues a new message instead of sending it into a session that is already working.
- A message sent into a busy session is put back into the queue rather than dropped; the agent's late output no longer appears under the wrong message.
- When the agent cannot reload an old session (`session/load` fails), the local transcript is carried into the next prompt instead of starting from a blank context.

## 0.1.5

Sessions no longer stop responding.

- The host reads the agent's output line by line with no upper bound. A single oversized line used to end the read while the agent kept writing, so the request in flight never returned and the panel stayed on "running" — OpenCode replaying a session that had read a PNG was a reliable way to hit it.
- Anything over 64KB is trimmed to a short preview before an update reaches the panel, so one image-heavy update can no longer exceed the size the host is allowed to send.
- Agents whose own CLI is uninstalled are no longer listed. Claude Code and Codex stayed because their ACP adapters remain installed and even bundle the engine; the picker now verifies the real `claude` / `codex` on your own directories.

## 0.1.3

macOS stops asking whether it should trust the files a session unpacks.

- The host signs an extracted native library before clearing its quarantine flag. Signing rewrites the binary, and when the launching app itself is quarantined macOS stamps the flag onto the file again, so clearing first left it in place and every session popped a handful of Gatekeeper warnings.
- The agent's native directory is cleaned before the sweep loop starts, which also covers executables the old extension-and-size filter never visited.
- The OpenCode profile opts out of the native fff module, so its dylib is not unpacked at all.

## 0.1.2

Every step of a running turn stays on screen.

- All tool calls and terminal commands stay expanded for the whole turn instead of collapsing as each one finishes, and the reasoning block being written expands too.
- An expanded result follows its own stream at the bottom; scrolling up releases the follow and coming back near the bottom picks it up again.
- Everything folds back when the turn ends, so no blank gap is left below the last reply.

## 0.1.1

Panel performance and a cleaner transcript.

- Persisting panel state is now debounced and fingerprinted, so streaming a reply no longer serializes the whole state on every chunk.
- Each message bubble memoizes itself, and the browser skips painting the off-screen ones.
- The transcript gives back the height it reserved for live tool calls once a turn ends, so no blank gap is left below the last reply.

## 0.1.0

First release, published from GitHub Releases. Not listed on the Marketplace.

- Side-panel chat with a local ACP agent CLI (Claude Code, Codex, Cursor, OpenCode, GitHub Copilot CLI, and others).
- Setup screen when no agent CLI is installed yet, with a prompt that points at the bundled skill.
- Workspace-scoped edits, selection chips, per-turn file diffs, and terminal cards for agents that speak ACP terminals.
