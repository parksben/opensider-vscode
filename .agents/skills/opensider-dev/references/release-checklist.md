# Release preflight checklist

Canonical procedure and exact commands: [opensider-development/build-and-release.md](../../opensider-development/references/build-and-release.md) (`Release (local)`). Do not start a release unless the user explicitly asks, and confirm the hand-written release-note wording with the user before publishing.

## Before building

- [ ] `git status` clean; all intended changes committed and pushed in both plugins if shared behavior changed.
- [ ] User-facing / agent-facing copy changes confirmed with the user.
- [ ] `opensider-requirements` and `opensider-tech-design` skill references updated for all behavior/design changes.
- [ ] Required tests pass, with only documented pre-existing failures (compare against baseline):
  - `go test ./...`
  - `node --experimental-strip-types --test 'packages/extension/src/**/*.test.ts'` (known baseline: `turn-replay.test.ts` extensionless-import failure)
  - `cd packages/extension && npx tsc --noEmit && npm run build`
- [ ] Shared panel behavior has also passed the browser sibling's relevant conversation/composer/state gates (see [regression-checklist.md](./regression-checklist.md)).
- [ ] Full conversation lifecycle gates in the browser sibling pass when shared conversation/state logic changed: `verify-cross-end.mjs`, `verify-state-cache.mjs` (3×), `verify-archive.mjs` (3×), `verify-restore-checkpoint.mjs`, `verify-panel-recovery.mjs`, `verify-session-recover.mjs`, `verify-first-connect.mjs` (local + mirror).
- [ ] Composer capabilities stay intact when composer/Agent/connection/session switching changed: `verify-agent-modes-ui.mjs`, `verify-agent-modes.mjs` (default and `FAKE_OPTIONS=opencode FAKE_MODES=config`), `verify-composer-opencode-options.mjs`, `verify-session-model.mjs`.
- [ ] Agent catalog/onboarding changes: `verify-agent-catalog.mjs` and both first-connect scenarios.

## VS Code release build

- [ ] Bump `packages/extension/package.json` version to tag without `v`; commit + push.
- [ ] Build six target host binaries with `-ldflags "-X opensidervscode/internal/version.Version=$tag"`:
  - darwin arm64/x64: `CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0`; x64 uses `CC="clang -arch x86_64"`.
  - linux/x64/arm64 and windows x64/arm64: `CGO_ENABLED=0`.
  - Verify `otool -l packages/extension/bin/opensider-vscode-host` shows `min.os <= 13.0`; if warning "built for newer 'macOS' version" appears, `go clean -cache` and rebuild.
- [ ] Build extension: `cd packages/extension && npm run build && npx tsc --noEmit`.
- [ ] For each target, ensure `packages/extension/bin` contains only the matching host binary, then package: `npx vsce package --allow-missing-repository --target <target> --out ../../dist-release/opensider-vscode-<target>.vsix`.
- [ ] Verify each VSIX contains only the matching target host binary under `extension/bin/`.
- [ ] Generate `dist-release/SHA256SUMS`: `cd dist-release && shasum -a 256 opensider-vscode-*.vsix > SHA256SUMS`.
- [ ] Write hand-written 2–3 line English release summary; review commit titles as material only, never paste a commit list. Confirm wording with user.
- [ ] Disable `.github/workflows/release.yml` before pushing the tag; create/push tag; verify no workflow run; `gh release create` with six VSIX + `SHA256SUMS`; re-enable workflow.
- [ ] Self-check: release asset count is exactly 7 (six VSIX + `SHA256SUMS`), version in `package.json` equals tag without `v`, release body is the hand-written summary, and latest release API resolves to the new tag.

## Never

- Do not rely on GitHub Actions (billing-locked; pushing a tag only fails the workflow).
- Do not overwrite an existing release silently; use `gh release upload --clobber` for assets and `gh release edit --notes-file` for notes.
- Do not claim a release is complete without verifying asset count, versions, `SHA256SUMS` and release body.
