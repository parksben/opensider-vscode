# State mirror and recovery safety

Use this reference for any change touching `internal/uistate`, `host-mirror.ts`, `recovery-merge.ts`, `persist.ts`, `state-cache.ts`, background state replay, archive/restore, recovery imports, or migrations.

## Layer responsibilities

| Layer | Files | Contract |
| --- | --- | --- |
| Host workspace state | `internal/uistate/uistate.go`, `patch.go`, `sessions.go` | Workspace-split state merges by session id, keeps tombstones (`deletedSessions`), preserves unknown fields, merges global preferences, writes bodies atomically under `sessions/<id>.json`, and keeps archived bodies untouched. `MergeWorkspace` / `writeIndexPatch` handle full and patch saves. |
| Host wire | `internal/host` (`uistate` save handling, `hello`, `status`) | State is chunked above frame limits; `ui.state.set` accepts full state or `patch: true` + `sessionOrder` + changed sessions; Host advertises patch support and sends snapshots/replay. |
| Extension host / webview transport | `packages/extension/src/extension.ts`, `packages/extension/src/sidepanel/bridge.ts`, `background`-equivalent webview messaging | Relay/state-transfer must not drop chunks or replay a stale null/old snapshot as authoritative. |
| Panel cache | `packages/extension/src/sidepanel/persist.ts`, `state-cache.ts` | Workspace-keyed IndexedDB stores `meta` + one record per session; legacy localStorage transcripts migrate after cache commit. `saveStatePatch(payload, sessionOrder)` deletes only records absent from the deliberate session order. |
| Panel mirror decisions | `host-mirror.ts`, `recovery-merge.ts`, `App.tsx` | `preferHostState`/`acceptHostMirror` decide whether a Host mirror replaces local state; `mergeMissingHostSessions` heals missing sessions without replacing live ones. `App.tsx` tracks `loadedRef`, `sessionsRef`, `wroteAtRef` and persist debounce state. |
| Daemon/journal | `internal/connectors` | Journals are the last-resort recovery source for bound conversations. Recovered sessions must match binding `historyRevision` so normal sends pass revision validation. |

## Hard invariants

1. **Additive saves only.** Full and patch saves must preserve existing sessions missing from incoming state unless explicitly tombstoned/deleted. `sessionOrder` is never a deletion instruction on the Host side. Unknown/custom fields on sessions and top-level state must survive merges.
2. **Explicit deletion only.** VS Code uses `deletedSessions` tombstones (`mergeTombstones`, `MergeWorkspace`, `writeIndexPatch`); missing entries in a partial webview state must never infer deletion.
3. **Archived bodies are immutable from panel data.** When a session has `archivedAt`, the panel sends an empty body; Host save paths must preserve `bodyHash` and keep `sessions/<id>.json`. Archive only after verifying the body file exists. Restore reads the exact body.
4. **Hydration vs live memory.**
   - `preferHostState(local, host)` runs at hydration: richer Host history / newer savedAt can replace the local snapshot, but a local snapshot with extra history is not a strict subset.
   - `acceptHostMirror` runs after the panel is live: apply the full mirror only for true recovery (`!local`, `hostHas && !memoryHas`, or a genuinely newer mirror not superseded by our own write). A running turn or pending write blocks it.
   - `hostAddsHistory` must compare against **live memory** (`sessionsRef.current`), not just the hydration snapshot, and must require a history-bearing session id the local state does **not** know at all. A same-id metadata-only placeholder is not a missing session id.
5. **Recovery placeholders.** A metadata-only placeholder (`recoveryPending: true`, empty messages, archived metadata) may be upgraded in place by `mergeMissingHostSessions` only if `session.recoveryPending` is true and the incoming host session has history and is not archived. Ordinary archived sessions must never be unarchived by a stale mirror. After any merge into live state, keep `loadedRef.current.sessions` in sync with `sessionsRef.current`.
6. **Stale replay protection.** A stale replayed mirror must not reset panel UI state (drawer pin, active tab, draft, queued state) or unarchive sessions. When a stale mirror is rejected, still run `mergeMissingHostSessions` to heal truly missing sessions without replacing UI state.
7. **Saved revision consistency.** After manual recovery, set `historyRevision` to match the daemon binding/journal (and panel-only revisions as appropriate). Verify with a real prompt/revision path; never assume UI display means sending works.
8. **Sandbox only.** Verification must use temp workspace/home state; never edit live `~/.opensider-vscode` state while Host/panel is writing. Back up and stop writers before any manual recovery.

## Required tests and harnesses

VS Code repo:
- Go: `go test ./...` (especially `internal/uistate`, `internal/host`, `internal/connectors`).
- Unit: `node --experimental-strip-types --test packages/extension/src/sidepanel/host-mirror.test.ts packages/extension/src/sidepanel/recovery-merge.test.ts` plus full TS suite; `npx tsc --noEmit`.
- E2E: `node scripts/verify-state-cache.mjs` when the Playwright browser binary is available (covers legacy transcript migration, workspace isolation, latest-write ordering and IndexedDB reload).
- Inspect actual temp state files before/after reopen.

Browser sibling repo (source of the shared panel rules; use its sandbox harness suite):
- `go test ./internal/uistate/... ./...`; `host-mirror.test.ts`, `recovery-merge.test.ts`.
- `verify-state-mirror.mjs`; `verify-state-cache.mjs` ×3; `verify-archive.mjs` ×3; `verify-session-recover.mjs`; `verify-panel-recovery.mjs`; `verify-restore-checkpoint.mjs`; `verify-cross-end.mjs`; `verify-first-connect.mjs` local + mirror.
- Keep `host-mirror.ts`, `recovery-merge.ts`, `App.tsx` state handling and protocol types in parity with `../opensider`.
