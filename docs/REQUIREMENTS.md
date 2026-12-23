# Requirements

## Running-turn messaging

- An unread steering message remains a normal user message and must not show a new-turn thinking placeholder beneath it.
- Queue “Send now” steers plain text when the active agent supports steering. Otherwise, it interrupts the active turn and sends the selected queue item immediately.
- Remaining queued messages keep their relative order. If the Host rejects an immediate prompt as busy, restore that item at the front of the queue.

## Workspace cache performance

- Full transcripts must not be synchronously serialized into webview localStorage on settings changes or repeated hide events.
- Keep the cache scoped to each workspace, preserve existing scoped history during migration, and keep Host mirror recovery available if caching fails.
- Streaming must not starve queue/settings persistence or reorder steering and lifecycle events.

## Running-turn performance

- While a turn is running, typing, switching sessions, and interacting with the page must remain responsive.
- Streamed ACP updates are coalesced into an animation-frame batch before rebuilding React message state.
- The UI must not write or mirror transcript bodies on every stream frame. It may persist settings immediately and transcript state at turn end or panel shutdown.

## Session take-over context

- When a fresh ACP session takes over a local transcript (regenerate, revise, fork, agent switch, or `session/load` fallback), the carried prior context must keep the most recent turns of the current task, not the oldest turns of the session.
- Truncated context must fill from the newest message backwards. Oversized commands and tool labels must be capped so they cannot crowd out recent conversation, and the context must stay in the `User:` / `Assistant:` transcript shape used by recovery parsing.

## System permissions (macOS / Windows / Linux)

- On macOS, microphone, screen recording, accessibility, and automation (Apple Events) must be granted to a stable app identity instead of a bare host binary. Both plugins share `OpenSider Permission Helper.app` under `~/.opensider/runtime/` (fixed bundle ID, Info.plist usage descriptions, and app icon).
- Permission onboarding is a native window: a draggable OpenSider icon (dragged as a file URL), each permission's status combined with its action in one per-row button, and "Reveal in Finder". A clickable row button triggers the matching authorization request (including the Apple Events prompt for Automation via `AEDeterminePermissionToAutomateTarget`, which registers the Helper in the Automation list) and then opens the matching System Settings pane; granted rows show a disabled "Granted" button. Opening the window automatically opens the first needed System Settings privacy pane and triggers standard authorization requests where available (microphone, accessibility, screen recording, automation). Screen Recording / Accessibility lists still accept the dragged icon, while Automation relies on the system prompt rather than drag-and-drop. Reopening from the sidebar or CLI refreshes the state.
- Onboarding must not interrupt normal chat or startup. The settings page has a System permissions section whose card background/border/radius matches the other settings cards, with clear spacing between the heading and rows and above the final note; Refresh and the bottom permission-guide button (zh 「权限申请引导」 / en "Permission request guide") are explicit labeled buttons (never tiny icon-only targets), and each row combines status and entry in one button: `granted` shows a disabled "Granted" button, actionable statuses open the helper/Settings flow, and all capabilities share the same styling. Status refreshes on page mount, locale change, window focus/visibility change, and via a silent poll while any row is `needs_action` or `unknown` so permission changes appear promptly without flashing loading. When an Agent tool call contains recording/screen/automation commands, the Host checks the relevant permissions and opens onboarding for missing ones (debounced per capability). `permissions.status` / `permissions.open` wire commands and `opensider permissions status|open|ensure|run` CLI expose the same capability; old Hosts returning `host.unsupported` degrade silently in the panel.
- On macOS, `permissions run -- <command>` and helper-backed operations run inside the Helper App launched through LaunchServices so TCC attributes them to the Helper's stable identity. Commands run directly under the Host / Chrome / VS Code process tree still belong to their own responsible apps and must not be reported as granted by the Helper.
- The VS Code host prepends a platform-specific `[System permissions]` context block to every user prompt, naming the host binary's `permissions` commands and explaining the current OS strategy: macOS Helper App ownership, `ensure` + draggable window + `run` TCC attribution and possible re-grant after updates; Windows global microphone privacy with `open microphone`, no per-app screen/automation grant, and UAC; Linux X11/Wayland, `xdg-desktop-portal`, `ydotool`, and PipeWire/PulseAudio diagnostics via `status`. Recovered history strips this ambient line. The bundled setup skill documents the same three-platform permission model.
- Windows has no equivalent per-app draggable grant: the permissions panel shows diagnostics/guidance, opens `ms-settings:` deep links for microphone privacy, and explains that screen capture/UI automation need no per-app grant while elevation uses standard UAC.
- Linux shows platform diagnostics: X11 usually needs no grant; Wayland screen capture depends on `xdg-desktop-portal` ScreenCast and automation on `ydotool`/uinput/AT-SPI. Provide actionable guidance instead of a fake draggable permission window.
- The Helper is created from the current host binary and ad-hoc signed when no Developer ID is available; updates or rebuilds can change the signing identity and require re-granting, which the permissions panel must surface. A future Developer ID signature can keep the same Helper bundle ID for stable grants.

## Navigation rail and pages

- The right edge is a fixed narrow icon rail with `Sessions`, `Agent`, and `Settings` (lucide icons, tooltip, keyboard focus). The active icon uses the brass accent color plus a gray rounded-rectangle background with no decorative indicator line. Switching changes the main area and remembers the active tab (default `Sessions`); switching tabs keeps the chat view mounted so drafts, scroll position, and running state are preserved.
- The update indicator moves from the header button to a notification dot on the right rail's Settings icon. Hovering shows the existing update tooltip copy (`发现新版本` / `Update available`); clicking Settings opens the settings page. The header no longer renders an update button; automatic/manual release-check prompts are unchanged.
- The header keeps connection status, error retry, and a centered dynamic title (current session title / `Agent` / `Settings`). In the Sessions tab the drawer toggle moves to the top-left of the header (before the centered title) with safe horizontal spacing/padding so long titles truncate without touching the button; status/retry stay on the right. Its icon uses the VS Code-style sidebar toggles: the filled right-sidebar `layout-sidebar-right` when pinned and the hollow `layout-sidebar-right-off` when auto-hidden.
- Sessions tab: chat stays in the main area; the session list becomes a left-side drawer. While auto-hidden, a thin edge-attached icon-only button (lucide `ChevronRight`, `>`-like) is visible on the left; hovering the left edge hot zone or clicking the button opens the drawer, and the button hides as soon as the drawer starts opening. The overlay slides/fades in from the left over chat, stays open while hovered, closes on pointer leave (short delay) or Escape, and supports right-edge resizing with left-layout drag/keyboard direction. Pinned turns it into a regular left sidebar that occupies layout width instead of covering chat. Drawer mode/width persist; auto-hide is the default, legacy `sessionsOpen: true` migrates to pinned. The drawer's old Sessions/Settings tabs are removed.
- Agent tab: shows all connectable agents from the Host with icon, name, and status; a small hint at the top reads 「点击以切换系统默认 Agent」; the active agent is highlighted. Clicking an agent reuses the existing `pickAgent` flow, including the running-task confirmation dialog, connecting progress/cancel, and scanning/empty/error states with rescan. First-run/unconnected onboarding remains on the Sessions tab.
- Settings tab: the former settings panel becomes a standalone page. All sections share the same card background, border, radius, and action-button height/border/hover style. Theme and language use full-width horizontal segmented button groups whose inner active option has no border and is distinguished only by background plus shadow under the single outer group border; the system permissions panel and version info stay, with explicit labeled buttons, merged status/action controls, and prompt refresh behavior; Check update and Uninstall sit in one row.
- The active session transcript must not gain a horizontal scrollbar because long URLs, inline code, code blocks, tables, or other unbreakable content exceed the container width: prose and code must wrap/break, wide tables and Mermaid scroll only inside their own wrappers, and the outer transcript scrolls vertically only.

## Restore checkpoint

- Hovering a sent user message reveals a centered Restore Checkpoint row above the message bubble; it must also be visible when keyboard-focused.
- Clicking asks for confirmation. Confirming removes that user message and every later message from the local transcript, cancels any running turn in that session, clears its todos, queue, and pending cards, drops every old ACP binding for the session, rebuilds the prior context from the remaining messages, and starts a fresh ACP session with that context ready for the next prompt. The removed message is not resent automatically. Workspace files already changed by the agent are not reverted.
- The first user message offers the same action: confirming clears the transcript, resets an automatic title, keeps a manually written title, and starts a fresh ACP session.
- If the composer is empty, the removed user message's text and attachments are restored into it so it can be edited and resent; an existing draft is never overwritten.

## Session titles

- New and untitled sessions show the default `New Chat` / `新会话` label without storing that label in the session data.
- After the first exchange has a user message and an Agent reply, the connected Agent summarizes a short title in an isolated request that does not enter or pollute the chat context and does not add messages or progress to the sidebar.
- The default label remains visible while the title is being generated. Once generated, the session shows the summarized title. A manual rename takes effect immediately and stays fixed; later messages and late generation results must not overwrite it.
- Existing non-empty titles (including old titles derived from the first message) are not regenerated automatically, and later messages do not change them. Only when the first exchange no longer exists (clearing or editing the first user message, restoring a checkpoint to empty history) does an automatic title reset to the placeholder and regenerate after the next first reply.
- Failures, timeouts, unsupported old Hosts, or empty results keep the placeholder without blocking chat or showing a global error. The same failed exchange is not retried on every streaming update; a later exchange may retry. Deleting, renaming, disconnecting, restoring checkpoints, and editing the first message must discard stale requests and late results so a title is neither generated twice nor written to the wrong session.
