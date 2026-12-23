# Technical design

## Running-turn messaging

- Determine the thinking placeholder from the last settled user message, but suppress it while that message has `awaitingSteer`.
- Keep native steering for eligible plain-text queue items. For other immediate sends, pass `interrupt: true` to the Host prompt; the Host owns cancellation and replacement ordering.
- Keep the session marked running across the interrupted turn so the replacement prompt can start without flushing the rest of the queue. Set the replacement turn's start time after the interrupted turn settles.
- Preserve the immediate prompt's bind metadata until it is accepted or rejected. On `prompt.busy`, remove its transcript bubble and return it to the queue head; if the interrupted turn has already ended, finish that superseded state and resume queue flushing.

## Workspace cache performance

The VS Code storage shim uses synchronous JSON.stringify/localStorage, unlike browser chrome.storage. Large transcript writes therefore directly block the webview main thread and may fail at its quota. Store full state in IndexedDB keyed by workspace; migrate the existing scoped localStorage entry only after the new transaction commits. Keep lightweight settings in the shim and serialize cache writes in order. Host mirrors remain the recovery authority.

Use a fixed persistence window reading the latest snapshot instead of cancelling it on each streamed chunk. Deduplicate unchanged hide flushes while retaining forced mirror seeding and archive acknowledgements. Handle steering side effects outside React updaters, flush before lifecycle/user sends, and add a timer fallback when animation frames pause.

## Streaming performance

- Each host ACP stream frame is not a React state boundary. `App` accumulates `update` payloads per local session and applies them once in the next animation frame.
- Usage updates remain separate and are not converted into transcript messages.
- Transcript persistence stays suppressed while a turn is running; only settings changes persist immediately. A `turn.end` or panel shutdown writes the final transcript once.

## Session take-over context

`buildForkContext` keeps the newest messages: it fills from the end of the transcript with a 20,000-character budget. Each message body (text plus tool markers) is clipped to 4,000 characters keeping both ends, and only the last eight tool markers are kept with each label clipped to 120 characters. The prior head slice kept only the oldest turns, so a long session replaying itself through `session/new` (for example after regenerating once the context was full) answered an old task. The `User:` / `Assistant:` block format and `wrapForkContext` wrapper stay unchanged so `repairCollapsedMessages` and existing stored sessions remain compatible.

## Restore checkpoint

- `checkpoint.ts` (`checkpointRestoreTarget`) accepts only a settled user message and returns the messages before it plus the removed message. Assistant, unknown, and `pending` user messages are rejected.
- `App.restoreCheckpointFromMessage`: if the session is running, send `cancel` for its bound ACP id and finish the local turn first. Clear HITL cards, the session queue and queue-edit state, pending bindings and pending replay state. Patch the session with `messages: prior`, `acpSessionId: undefined`, `acpByProvider: undefined` (every old ACP binding carries the dropped turns), `pendingForkContext: prior.length > 0 ? buildForkContext(prior) : undefined`, `todos: []`, the recomputed automatic title (placeholder when `prior` is empty, manual titles kept), and bump `replaySeq`. When ready, clear `appliedModelRef` and request `session/new` immediately; offline, `tryBindCurrent` takes the same path after reconnect. The next prompt carries the prior context through `pendingForkContext`; the removed prompt is not sent automatically.
- `ChatPane` wraps each non-pending user row in a named `group/user-turn` and renders the checkpoint row above the bubble: opacity-zero placeholder so layout never jumps, fading in on hover or focus-within, hidden while that message is being edited. The button uses a lucide `RotateCcw` icon and the `restoreCheckpoint` label. Clicking opens `ConfirmDialog`; confirming calls `onRestoreCheckpoint(messageId)` and proceeds only if it returns true.
- On confirmation ChatPane leaves edit / queue-edit mode while preserving any draft already in the composer. Only when the composer has no text or attachments does it restore the removed prompt's `stripEnvPrompt(textOf(content))` and attachments and focus the editor. Workspace files are not rolled back.
