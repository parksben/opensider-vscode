---
name: opensider-tech-design
description: OpenSider for VS Code technical design and implementation decisions (how and why this approach). Use when modifying or reviewing the Go host, extension host/webview, ACP runtime, state mirror, conversation lifecycle, composer/model/mode handling, connectors/Feishu, automation, native helper, or release design.
---

# OpenSider for VS Code technical design

This skill replaces the former `docs/TECH_DESIGN.md` and is the canonical source of technical design decisions (**how and why this approach**). Read the relevant reference before changing code and update it before implementing.

## Architecture quick map

- Host entrypoint: `cmd/opensider-vscode-host`.
- Go runtime: `internal/acp`, `internal/agentrun`, `internal/detect`, `internal/models`, `internal/modes`, `internal/sessioncfg`, `internal/connectors`, `internal/automation`, `internal/uistate`, `internal/install`, `internal/sysperm`.
- Extension host: `packages/extension/src/` (VS Code API: terminals, editors, file picker, webview).
- Side panel: `packages/extension/src/sidepanel/` (`App.tsx`, `persist.ts`, `state-cache.ts`, `host-mirror.ts`, `recovery-merge.ts`, components, i18n).
- Shared wire protocol: `packages/extension/shared/protocol.ts`.

## References

- [core-and-runtime.md](./references/core-and-runtime.md) — running-turn messaging, workspace cache performance, streaming performance, session take-over, native permissions helper, scheduled tasks/quick commands, navigation, composer options, titles, restore checkpoints, worktree guidance.
- [connectors-and-feishu.md](./references/connectors-and-feishu.md) — connectors/Feishu bridge, Agent connector setup, Feishu parity and fixes, OpenCode/Gatekeeper fixes, recent UX design through Hermes fix and releases 0.6.2–0.6.6.
- [releases-and-recent-design.md](./references/releases-and-recent-design.md) — 0.6.7 and recent 2026-12-30/31 design notes: UI polish, context ring, idle timeout, queue/interrupt, Agent catalog/onboarding, state preservation.
- [recent-design-2027-01-01.md](./references/recent-design-2027-01-01.md) — stale connector daemon handshake/auto-replacement, restore-checkpoint/regenerate revision sync, session deletion tombstones.
- [recent-design-2027-01-02.md](./references/recent-design-2027-01-02.md) — long-running work keep-alive guidance in built-in Agent prompt and workspace skill content.
- [recent-design-2027-01-03.md](./references/recent-design-2027-01-03.md) — single Helper in-place upgrade, compatibility markers, streaming exec, per-target Automation, Agent PATH shims, unified auto-ensure and cross-platform permission alignment.

## Rules

- Do not recreate `docs/TECH_DESIGN.md`; this skill is the source of truth.
- For a design change or follow-up, add a new dated section to the most relevant reference (or add a new reference file and list it here) before changing code. Do not rewrite historical dated sections.
- `opensider-requirements` records **what and why**; `opensider-development` records build/test/release. The browser counterpart lives in `../opensider/.agents/skills/opensider-tech-design/`; mirror shared panel rules there.
