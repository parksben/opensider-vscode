---
name: opensider-development
description: OpenSider for VS Code build, local development, architecture overview, verification and local release workflow. Use when setting up the repo, building the extension or Go host, running tests/typecheck/state-cache checks, or preparing a local VSIX release.
---

# OpenSider for VS Code development

This skill replaces the former `docs/DEVELOPMENT.md` and is the canonical source for build, local development, verification and release procedure.

## References

- [build-and-release.md](./references/build-and-release.md) — build commands, Extension Development Host, local six-target VSIX release procedure, README screenshots and banner.
- [architecture-and-behavior.md](./references/architecture-and-behavior.md) — architecture diagram/directory table, ACP streaming rules, Agent CLI detection, session continuity, state mirror, reply actions, language, skill/prompts.

## Quick commands

```bash
go build ./...
cd packages/extension
npm install
npm run build
npx tsc --noEmit
go test ./...
node --experimental-strip-types --test 'packages/extension/src/**/*.test.ts'
node scripts/verify-state-cache.mjs   # requires Playwright browser binary
```

Before any behavior/code change also load `../opensider-dev/SKILL.md` and follow `../opensider-dev/references/regression-checklist.md`; release work must pass `../opensider-dev/references/release-checklist.md`.

## Rules

- Do not recreate `docs/DEVELOPMENT.md`; this skill is the source of truth.
- Update the relevant reference here when build, test, verification or release procedure changes.
- The browser counterpart lives in `../opensider/.agents/skills/opensider-development/`.
