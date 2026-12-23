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

## Restore checkpoint

- Hovering a sent user message reveals a centered Restore Checkpoint row above the message bubble; it must also be visible when keyboard-focused.
- Clicking asks for confirmation. Confirming removes that user message and every later message from the local transcript, cancels any running turn in that session, clears its todos, queue, and pending cards, drops every old ACP binding for the session, rebuilds the prior context from the remaining messages, and starts a fresh ACP session with that context ready for the next prompt. The removed message is not resent automatically. Workspace files already changed by the agent are not reverted.
- The first user message offers the same action: confirming clears the transcript, resets an automatic title, keeps a manually written title, and starts a fresh ACP session.
- If the composer is empty, the removed user message's text and attachments are restored into it so it can be edited and resent; an existing draft is never overwritten.
