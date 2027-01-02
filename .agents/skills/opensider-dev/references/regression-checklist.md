# Regression audit checklist

Use this before and after every code change. It distills the verification steps that caught the state-loss and stale-mirror regressions; adapt the scope to the change surface, but never skip the baseline/after comparison.

## 1. Before editing

- Read root `AGENTS.md` and the relevant canonical project-skill references (`opensider-requirements`, `opensider-tech-design`, `opensider-development`). If a requirement/copy is new, confirm the wording with the user first.
- **Docs gate (before source edits)**: finish the `opensider-requirements` and `opensider-tech-design` reference updates first. Add a dated section to the most relevant reference (or create a new reference file and list it in that skill's `SKILL.md`), and record the updated reference paths in your final summary. Do not defer this to the commit step.
- Inspect `git status --short` and recent history. Note uncommitted work; never overwrite unrelated changes.
- Reproduce the symptom with a focused test or existing harness when fixing a bug. For state/mirror issues, inspect actual state/index/body files before and after reopen, not just UI assertions.
- Record a baseline for the validation commands you will run:
  - `go test ./...`
  - `node --experimental-strip-types --test 'packages/extension/src/**/*.test.ts'`; note failure names. The historical `turn-replay.test.ts` extensionless-import failure is a known baseline failure; verify it is unchanged rather than assuming.
  - `cd packages/extension && npx tsc --noEmit` (must be clean; missing i18n keys are real runtime bugs).
  - `cd packages/extension && npm run build` after the final source edit before validating webview behavior.
- Never attribute a new failure to "pre-existing" or "environment" unless you verified it against the baseline; never weaken, skip or delete an assertion to make a test green.

## 2. Change-surface verification matrix

| Change surface | Required focused checks | Required end-to-end / regression checks |
| --- | --- | --- |
| State persistence, mirror, patch/full save, recovery merge, archive, split files (`internal/uistate`, `host-mirror.ts`, `recovery-merge.ts`, `persist.ts`, `state-cache.ts`, `App.tsx` state effects) | `internal/uistate` Go tests; `host-mirror.test.ts`; `recovery-merge.test.ts`; `go test ./...` | `node scripts/verify-state-cache.mjs` when available; shared panel logic must also be validated in the browser repo's sandbox harnesses (`verify-state-mirror.mjs`, `verify-state-cache.mjs` ×3, `verify-archive.mjs` ×3, `verify-session-recover.mjs`, `verify-panel-recovery.mjs`, `verify-restore-checkpoint.mjs`, `verify-cross-end.mjs`, `verify-first-connect.mjs` local + mirror) |
| Conversation lifecycle: queue, send now, stop, take-over, restore checkpoint, edit-resend, cross-end Feishu, view reload | Focused unit tests for changed helpers; `App.tsx`/connector tests if touched | Browser sibling `verify-cross-end.mjs`, `verify-restore-checkpoint.mjs`, `verify-panel-recovery.mjs`, `verify-session-recover.mjs`, `verify-queue-send-now.mjs`/`verify-steer-*` when touched |
| Composer, model/option discovery, Agent switch/mode/permission, session model | Any changed option-memory/mode tests; `tsc --noEmit` | `npx tsc --noEmit`; browser sibling composer gates: `verify-agent-modes-ui.mjs`, `verify-agent-modes.mjs` (default and `FAKE_OPTIONS=opencode FAKE_MODES=config`), `verify-composer-opencode-options.mjs`, `verify-session-model.mjs`; `verify-agent-switch*.mjs` when switching/guards change |
| Agent catalog, guided install, onboarding, Agent order/icons/i18n | `agent-order.test.ts`; `agent-install.test.ts`; `go test ./internal/detect/... ./internal/host/...`; `npx tsc --noEmit` to catch missing i18n keys | Browser sibling `verify-agent-catalog.mjs` and `verify-first-connect.mjs` (local + `SCENARIO=mirror`); check runtime candidates exclude uninstalled/unsupported/disabled Agents |
| Connectors / Feishu / automation / UI pages | Focused Go tests; frontend unit tests for changed helpers | Browser sibling's relevant `verify-feishu-*.mjs`, `verify-archive.mjs`, `verify-restore-checkpoint.mjs`, `verify-cross-end.mjs`; search `scripts/verify-*.mjs` in the browser repo for the affected surface |
| Release artifacts | Full Go tests; full TS tests; `npm run build`; `npx tsc --noEmit` | All shared conversation/composer gates + [release-checklist.md](./release-checklist.md) |

When no test covers a changed edge, add focused unit tests (prefer existing test files) that fail before the fix and cover the edge. For user-visible state/conversation behavior also verify in the browser sibling sandbox when feasible, because that repo owns the full harness suite.

## 3. State and data-safety checks

For any touch to state writes, merges, mirrors, archives, recovery or migrations, explicitly verify all of these:

- A partial or stale webview snapshot or older window state cannot delete host-mirrored sessions. Host workspace saves union sessions by id with tombstones (`deletedSessions`, `MergeWorkspace`, `writeIndexPatch`); unknown fields are preserved.
- Deletion is explicit via tombstones; a missing session in a partial state is never a deletion.
- A stale mirror replay must not re-apply an old full mirror on top of a live panel: it must not reset drawer/active-tab/draft state or unarchive ordinary archived sessions.
- `hostAddsHistory` compares against live memory and only counts history-bearing session IDs the local state does not already know. Same-id metadata-only recovery placeholders are upgraded only when marked `recoveryPending`; ordinary archived sessions are never unarchived by a stale mirror.
- Archived sessions keep their body file and never get overwritten by empty panel bodies; restore brings the exact body back.
- Recovery imports/restored sessions include full validation metadata, especially `historyRevision` matching the daemon binding/journal. Verify the normal send path, not just UI display.
- Work only in temp/sandbox state paths. Never run `rm`, truncation or overwrite against live `~/.opensider-vscode*`; never stop/restart the connector daemon during an active turn.
- After validation, inspect actual state/index/body files before and after reopen to catch silent preservation bugs.

Detailed invariants and layer boundaries are in [state-mirror-safety.md](./state-mirror-safety.md). The browser repo carries the same shared panel files (`host-mirror.ts`, `recovery-merge.ts`, `App.tsx` state effects, `i18n.ts`, protocol types); keep both in parity.

## 4. Execution discipline

- After the final source edit, rebuild `packages/extension` and rerun affected checks. Do not claim completion from a build made before later edits.
- Run race-prone state/cache/archive harnesses sequentially (3 repeats) in the browser sibling instead of parallel batches; parallel Chromium/host load causes timeout flakes that hide real races.
- Browser repo harnesses use `packages/extension/dist`; edit source, rebuild, then run. Use `PATH="/opt/homebrew/bin:$PATH"` if `go` is missing in the non-login shell.
- If a harness fails, inspect the call log, screenshot/DOM and sandbox files. Distinguish a stale selector/environment failure from a product regression by checking the baseline commit or aria/role contract; report honestly.
- Clean up temp scripts/logs/screenshots you created and verify `git status` is clean after committing.

## 5. Final diff audit before committing

- Review `git diff` for accidental debug logs, temp files, generated artifacts, or unrelated changes.
- Check both repositories for parity when shared panel logic, protocol fields, Agent UI/i18n or state merge rules changed; mirror fixes and rerun the counterpart's tests/build/typecheck.
- Confirm no new user/agent-facing copy slipped in without user approval.
- Confirm the canonical skill references were updated: `opensider-requirements` and `opensider-tech-design` for behavior/design changes, and `opensider-development` for build/test/harness/release changes. Do not recreate the removed `docs/*.md` files.
- Re-run `go test ./...`, TS tests, `npx tsc --noEmit` and `npm run build` after the final edit; compare failure names with baseline.
- Commit in English with Conventional Commits, include the required trailer, and push immediately. Do not release unless explicitly requested and all release gates pass.

## Added validation for 2026-12-31 permission selector and automation notification changes

- Composer/Agent/permission changes: run `verify-agent-modes-ui.mjs`, `verify-agent-modes.mjs` (default and `FAKE_OPTIONS=opencode FAKE_MODES=config`), `verify-composer-opencode-options.mjs`, `verify-session-model.mjs`, `verify-first-connect.mjs`, `verify-agent-switch*.mjs`, `verify-composer-layout.mjs`, and browser `verify-tab-control.mjs`; confirm old four-level menu absent and ACP `permissions` option behavior in both repos.
- Automation/notification changes: run Go `internal/automation` and `internal/connectors` tests, Host automation protocol tests, and browser `verify-ui-polish.mjs` with assertions for hidden card `lastError`, detail error, conditional Feishu delivery section, bot default, multi-group selection, saved `crons.json`; verify legacy jobs remain bot-only and Feishu-disabled sends nothing.
- Keep both repos mirrored and re-run state mirror/cache/archive safety harnesses because panel persisted fields and wire protocol changed.

## Added validation for 2027-01-03 single-Helper permission routing

- Verify upgrader preserves exactly one `OpenSider Permission Helper.app` (same path/bundle ID), keeps `helper-version=2`, updates `helper-revision`, resets Helper TCC grants to `needs_action` once, and lets old/new hosts coexist without rebuilding/reverting the Helper or adding a second app.
- Verify macOS Agent PATH shims route `screencapture`, `osascript` (including stdin), conditional `ffmpeg`/`sox`, and `cliclick` through the Helper; missing screen permission fails visibly instead of writing a blank image.
- Verify only System Events is proactively managed for Automation; other AppleScript targets do not trigger System Events onboarding and are prompted per target at runtime.
- Run both Go suites sequentially (parallel browser/VS Code runs can starve connector timing tests), check Windows/Linux cross-compilation, and smoke-test a real screenshot/AppleScript plus unchanged user data.
