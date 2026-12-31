---
name: opensider-requirements
description: OpenSider for VS Code product requirements and behavior decisions (what and why). Use when changing or reviewing user-visible behavior, feature scope, or expected behavior in chat, sessions, state persistence, Agent connections, connectors/Feishu, automation, UI copies, or composer behavior.
---

# OpenSider for VS Code requirements

This skill replaces the former `docs/REQUIREMENTS.md` and is the canonical source of product requirements (**what and why**). Read the relevant reference before changing behavior and update it before changing code.

## References

- [core-runtime-and-ui.md](./references/core-runtime-and-ui.md) — running-turn messaging, workspace cache, performance, session take-over, permissions, scheduled tasks, install/update skills, navigation/pages, composer options, checkpoints, titles, local worktree guidance.
- [connectors-and-feishu.md](./references/connectors-and-feishu.md) — connectors and Feishu bridge behavior and fixes (2026-12-27 through 2026-12-29), including parity with the browser plugin.
- [releases-and-recent-features.md](./references/releases-and-recent-features.md) — releases 0.6.2–0.6.7 and recent 2026-12-30/31 features: single runtime, queue/interrupt consistency, idle timeout, composer capabilities, Agent-initiated switching, Agent catalog/onboarding, state preservation.

## Rules

- Do not recreate `docs/REQUIREMENTS.md`; this skill is the source of truth.
- For a behavior change or follow-up, add a new dated section to the most relevant reference (or add a new reference file and list it here) before changing code. Do not rewrite historical dated entries.
- `opensider-tech-design` records **how and why this approach**; `opensider-development` records build/test/release. The browser counterpart lives in `../opensider/.agents/skills/opensider-requirements/`; update both when behavior applies to both plugins.
