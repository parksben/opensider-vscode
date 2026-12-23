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

## Session titles

- New and untitled sessions show the default `New Chat` / `新会话` label without storing that label in the session data.
- After the first exchange has a user message and an Agent reply, the connected Agent summarizes a short title in an isolated request that does not enter or pollute the chat context and does not add messages or progress to the sidebar.
- The default label remains visible while the title is being generated. Once generated, the session shows the summarized title. A manual rename takes effect immediately and stays fixed; later messages and late generation results must not overwrite it.
- Existing non-empty titles (including old titles derived from the first message) are not regenerated automatically, and later messages do not change them. Only when the first exchange no longer exists (clearing or editing the first user message, restoring a checkpoint to empty history) does an automatic title reset to the placeholder and regenerate after the next first reply.
- Failures, timeouts, unsupported old Hosts, or empty results keep the placeholder without blocking chat or showing a global error. The same failed exchange is not retried on every streaming update; a later exchange may retry. Deleting, renaming, disconnecting, restoring checkpoints, and editing the first message must discard stale requests and late results so a title is neither generated twice nor written to the wrong session.
