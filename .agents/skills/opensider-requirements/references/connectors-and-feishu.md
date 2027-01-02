## Connectors and Feishu bridge (2026-12-27)

- Add a Connectors page with five non-deletable built-ins (Feishu, Meegle / Feishu Project, GitHub, GitLab, Figma) and user-defined connectors using a standard template (name, description, Agent instructions Markdown, credential/env entries). Built-ins can be configured/enabled/edited; custom connectors can be added, edited, deleted.
- The connector list toolbar contains only a name filter and the Add custom connector button, matching the scheduled-task list style; no subtitle, security footnote or refresh button. Unconfigured connectors show a Configure button styled like the Settings permission authorization button instead of an enable switch; configured connectors show the switch. Icons, Configure buttons and switches are vertically centered in each card.
- Built-in brand marks use colored iconfont SVGs (Feishu #35160190, Meegle #43756102).
- Built-in connectors stay isolated from the user's existing local CLI/Skill/MCP configuration: OpenSider credentials are injected only into wrapper child processes; GitHub/GitLab use dedicated `GH_CONFIG_DIR`/`GLAB_CONFIG_DIR` directories and ignore external host/token overrides; Feishu/Meegle use OpenSider-specific profiles.
- Connector management is exposed to the Agent through the shared System Prompt/Skill: list all built-in/custom connectors and their configured/enabled state (never secret values), document `connectors list|save|enable|disable|delete|connect` commands, and allow chat-driven setup of GitHub/GitLab/Figma, custom connector CRUD, and Feishu/Meegle onboarding. Detailed usage guidance is injected only for enabled connectors. Secrets may be written via stdin or entered in the UI; prompts/logs/output never echo them.
- A connector transitioning from unconfigured to configured is enabled by default unless explicitly disabled. The custom connector Agent instructions field reuses the shared `FullscreenTextarea` fullscreen editor used by scheduled tasks and quick commands; its placeholder briefly explains that a custom connector is essentially a prompt telling the Agent how to use credential variables with a CLI/API/service.
- The sidebar Agent entry is renamed to plural `Agents` in both locales and placed after Connectors, before Settings.
- Connector-related backend, validation and onboarding error messages shown in the UI must be localized for both Chinese and English UIs; known errors map to localized copy, and unknown third-party CLI details are wrapped with a localized prefix.
- The Figma connector icon uses the current official favicon SVG from figma.com (cross-checked against iconfont #22994382 geometry). The Agents management page maps official brand icons for built-in agents where available — at minimum the local Cursor, OpenCode, GitHub Copilot, Claude Code, Codex, Gemini, Qoder and Hermes, plus CodeBuddy, Qwen, Kimi and Trae — and falls back to the default Bot icon for unmapped agents (iFlow, generic).
- Connector and Agent list cards render icons directly without any outer rounded rectangle, border or gray background wrapper; icons are vertically centered in the card at 1.6× the previous size (connectors 18→29, agents 16→26).
- Matching the scheduled-task list, the Connectors and Agents list headers show a count bubble on the right of the title: total connectors (built-in + custom) and total agents (including disabled).
- The Agents list has a name filter toolbar at the top (filter only, no add/new button), matching the scheduled-task/connectors style. On every list page (sessions, scheduled tasks, quick commands, connectors, agents), the top filter/toolbar row stays fixed outside the scroll area and does not scroll with overflowing content.
- Agent cards no longer render a `当前` / "Current" tag next to the Agent name/title; cards only show the icon, name, command and enable switch.
- The description line (second line) of connector list cards must not end with a period in either Chinese or English; strip trailing sentence periods at render time without changing stored descriptions.
- Connector list card interaction: clicking a configured/connected built-in card opens its detail/edit modal (GitHub/GitLab/Figma can update credentials or Base URL; Feishu/Meegle can reconnect/configure); clicking a custom connector card or its Configure button opens the edit modal directly; every configured connector (including custom) can be enabled/disabled from the card switch without losing saved config or credentials.
- Only enabled and configured connectors are injected into Agent context. Every interactive prompt (normal sessions, scheduled tasks and Feishu-originated turns) receives the connector Skill and a unified OpenSider Agent identity preamble. When asked who the agent is or what it can do, it must answer as OpenSider Agent, name the actual driving Agent and known model, describe OpenSider capabilities and state that actual capabilities depend on currently available tools/connectors. Do not invent unavailable capabilities.
- Credentials never appear in plaintext config, logs, UI, prompts, Skills or Agent process env. Store secrets in the OS keychain (AES-GCM file fallback with 0600 permissions and UI notice); expose `connectors run <id> -- <cmd>` and `connectors request <id>` wrapper commands that inject credentials only into the child process or broker authenticated REST requests, redact secrets from output and block credential-dumping subcommands. Skills only describe usage and credential key names.
- Feishu setup defaults to one-click create-and-connect: install/upgrade official `lark-cli`, run `config init --new --name <profile>`, open the official launcher permissions/events/callbacks link and verify it, run `auth login --recommend` device flow automatically (open browser + poll `--device-code`), enable the connector, start the background daemon and send a main-session welcome. A subdued manual path accepts existing AppID/AppSecret and asks the user to configure permissions/events/callbacks in the developer console with a recheck action.
- Add the pinned, non-renameable/non-deletable "飞书 · 主会话" session (hidden while Feishu is disabled), main-session welcome on first connection, and Feishu icon button next to the session title (official SVG, tooltip "在飞书中聊天") that creates/opens a bound group chat and sends a group welcome. Group messages sync into plugin session history and get a reaction while running, then a final Card 2.0 result only (no process stream). Support text/post/images/files; poll chat list to clean deleted chats (unbind original sessions, delete bridge-created sessions/data).
- Group proactivity: with only owner + bot respond to every message including @all/no mention; with multiple human members respond only to explicit @bot by default, @all ignored unless per-group "respond to @all" option is enabled (default off). When another human joins, send one notice explaining explicit @ is required; return silently when back to single-user.
- Adapt Feishu interactive requests to Card 2.0 interactive cards: `cursor/ask_question` (buttons for simple single-select choice, forms with select/multi-select for multiple/multi-select questions), `session/request_permission` (permission option buttons) and `cursor/create_plan` (accept/reject). Use `card.action.trigger` over the long connection to correlate callbacks, verify operator (owner + triggering user; main chat owner only), reply to ACP immediately and update cards to answered/selected/expired; default 10-minute timeout replies cancelled and updates the card. Non-interactive scheduled task runs keep automatic answers.
- Meegle connector wraps the official `meegle` CLI: host selection (`project.feishu.cn` default, `meegle.com`, custom domain), automatic CLI install/profile creation, Device Code `--phase init`/`--phase poll` web authorization opened automatically and polled, isolated profile enforced by the wrapper, sensitive auth/config/profile commands blocked, OAuth token kept only in Meegle CLI keychain.
- The Feishu daemon must keep running after the VS Code window closes via a user-level OS service (macOS LaunchAgent, Linux systemd user, Windows logon task), falling back to a host child with a UI warning if registration fails. Multiple windows share one daemon and global main session; bound sessions remain workspace scoped. Use a machine-level Feishu AppID consumer lock across browser/VS Code plugins to avoid duplicate replies. Scheduled task completion/failure notifications are sent via Feishu DM (current scope: cron status only). Update docs first and confirm all new copy before writing it into UI/skills/cards.

## Connectors (2026-12-27 continued)

- **One-click Agent setup for built-in connectors**: Every built-in connector (Feishu, Meegle, GitHub, GitLab, Figma) has a "One-click connect" button in the UI without a decorative icon (a loading spinner may remain while busy). Clicking creates a new OpenSider conversation and automatically sends a setup message so the Agent can check and reuse existing browser/local CLI logins and complete configuration through secure commands instead of asking the user to click through forms. Credentials must never appear in model context, logs, or chat; when administrator approval, CAPTCHA, login, or manual upload is unavoidable, the Agent explains why and guides the user. Custom connectors keep the edit form.
- **Feishu auto-configuration and branding**: Auto-created Feishu apps default to the name `OpenSider` and the OpenSider logo avatar. Setup verifies and fills bot ability, required scopes, websocket event subscriptions, and card callback automatically where possible, and guides the user for publishing/administrator approval. Existing-app manual setup performs the same checks/configuration but does not rename the app or change its avatar.
- **Secure import and staged connect commands**: Add `connectors import-auth` (reuse local `gh`/`glab` login without echoing tokens), `connectors import-clipboard` (import a copied token and clear the clipboard), and `connectors connect feishu|meegle --start/--poll/--finish` so Agent setup is non-blocking and never force-opens a browser.

## Feishu connector interaction fixes (2026-12-27 continued)

- **Immediate reaction in the main chat**: Incoming Feishu direct messages should get the `OnIt` reaction immediately on receipt (same as group chats), including while queued, and the reaction is removed after the turn finishes.
- **Respect the selected Agent and disabled agents**: Feishu tasks must use the currently selected/default Agent. Disabled agents (such as a locally installed but disabled Cursor CLI) must never be launched as fallbacks or open their auth pages. When the main provider is not synced yet or unavailable, fall back only to enabled available Agents and clear incompatible model/session identifiers when the provider changes.

## Feishu main session parity (2026-12-27 continued)

- **Main session feature parity**: The "Feishu · Main chat" session in the extension UI must support the same interactions as regular sessions: normal chat, checkpoint restore, editing/resending user messages, regenerating assistant replies, forking, stopping the active turn, queueing while running, and renaming; operations must no longer be skipped just because of the `feishuMain` flag.
- **Checkpoint restore must rewind messages and Agent context**: Confirming checkpoint restore in the main session must remove the target user message and everything after it from both UI and Feishu journal, reset the daemon ACP session/card context, and make the next turn carry the retained history as context.
- **Feishu private-chat replies must not accumulate old content**: Each Feishu direct-chat turn should reply only to the current user message. When reusing an existing ACP session, assistant messages replayed by `session/load` are for context restoration only and must not be concatenated into the current reply sent back to the user.
- **"Chat in Feishu" group reuse and notice dialog**: Clicking "Chat in Feishu" next to a regular session title checks whether the session already has a bound Feishu group; if not, it creates one named after the session's display name, and if present it reuses it without creating another group. The extension UI then shows a notice dialog telling the user to chat with the Agent in the Feishu group "XXX" (actual group name); the dialog has a single bottom-right "Got it" / "知道了" button that closes it.
- **Feishu Q&A reply cards have no title**: Ordinary Agent reply cards in Feishu group chats and the main chat show only the body content without an "OpenSider" header; connection welcome cards, automation notifications, and interaction cards keep their titles.
- **Chat-in-Feishu entry on the main session**: The Feishu main session ("Feishu · Main chat") also shows the official Feishu icon button beside its title; clicking it opens that main session's existing Feishu direct chat via its `mainChatId` applink without creating a group, and shows a main-session-specific notice dialog telling the user to find the Feishu app (bot name when available, otherwise OpenSider) in the Feishu message list to chat with the Agent, with a single "Got it" button. If the main chat ID is missing, reuse the existing Feishu-unavailable error message.

- **OpenCode must not trigger macOS Gatekeeper native-addon dialogs**: Starting OpenCode file watching (including one-shot title-generation sessions) extracts an embedded `watcher.node`, which triggers the "cannot verify / unopened .xxx.node" Gatekeeper dialog and blocks replies. The OpenCode profile must inject both `OPENCODE_DISABLE_FFF=true` and `OPENCODE_EXPERIMENTAL_DISABLE_FILEWATCHER=true` so the file-watcher service returns a no-op and never extracts/loads that addon; never modify, re-sign, or delete the user's OpenCode binary.
- **Task-result notifications enter main-session context**: When a scheduled task result is pushed to the Feishu main chat, it must both send the card and enter the main session's context so a follow-up question in the main chat makes the Agent aware of which task result the user is asking about. Notifications are injected once into a successful main-session turn and are not repeated; failed/cancelled turns keep them pending for retry.

## Connector manual setup and macOS permission fixes (2026-12-27 continued)

- **Meegle manual connect must not trigger a Gatekeeper dialog or timeout**: Clicking "Connect manually" for Meegle must not show the system "cannot verify / not opened `meegle-darwin-arm64`" prompt; `meegle config init --host ...` must finish normally and advance to authorization instead of failing with `meegle config init --host timed out after 20s`.
- **Fix existing installs and audit other connectors**: The fix must take effect for users who already have the CLI installed, not only fresh installs. Feishu manual setup and managed app creation rely on the npm-installed native `lark-cli` binary and carry the same quarantine risk, so it is covered too. GitHub, GitLab, and Figma manual token forms do not install or execute native CLIs in Host, but wrapper execution of `gh` / `glab` also clears quarantine to avoid later system verification prompts.

## Connector site pre-collection (2026-12-27 continued)

- **Collect the GitLab site before connecting**: Whether connecting from the connector list via "One-click connect", the detail modal via Agent setup, or manually with a token, collect the target GitLab site URL from the user first (company/self-hosted guild or official `https://gitlab.com`). Unconfigured GitLab forms must not silently submit the default official URL. Normalize/validate before connecting (add `https://` when missing, trim trailing slash, reject invalid schemes and embedded credentials), persist it to `baseUrl`, and pass it into the Agent setup prompt; for non-`gitlab.com` sites explicitly pass `--hostname <host>` to `import-auth` / `import-clipboard` and verify against that site.
- **Audit other connectors for required site information**: Meegle already supports a custom site (`host`), so its list-card one-click setup must also show a site input first (default `project.feishu.cn`, editable), and its detail Agent setup/manual connect must validate and persist it. Feishu and Figma are official SaaS with no self-hosted site field; GitHub currently supports `github.com` only (GitHub Enterprise site support is not added in this change).
- **Unify global Switch visuals**: Use the connectors list switch as the site-wide style reference (solid `--brass` track, white circular knob); update `AutomationSwitch` (scheduled tasks / quick commands) and the Agents page enable switch to match while preserving behavior, disabled states and accessibility.

## Feishu message push and Agent session management (2026-12-27 continued)

- **Push Agent message to Feishu chat**: For regular sessions bound to a Feishu group and for the Feishu main session, the hover action row under Agent messages shows a Feishu icon button left of Copy (tooltip "Push this message to Feishu chat" / "推送此消息到飞书聊天"). Clicking sends the message body directly through the Feishu app to the bound group chat, or to the main chat for the main session. Show the button only when a push target exists (Feishu enabled and binding / `mainChatId` present), disable it for empty markdown or in-flight push, and report failures through the existing notice bar without a success dialog.
- **Agent awareness and CRUD for OpenSider regular sessions**: The Agent can list regular OpenSider sessions (excluding the read-only Feishu main session) and create, inspect, rename, and delete them. Creating a session creates and binds a Feishu group automatically when Feishu is enabled (use `--no-feishu-group` to skip); group creation failure still keeps the session and reports the failure in the result. Operations run against the live panel's authoritative state so changes appear immediately; they do not switch the user's selected session, and deletion reuses the existing session cleanup and detaches any bound Feishu group as an external group per the section above.
- **Identity capability copy**: When asked what the Agent can do, the zh/en IdentityPrompt must mention viewing and managing regular OpenSider sessions (create, rename, delete; excluding the Feishu main session), while keeping the caveat about actually enabled tools/connectors.

## Feishu quoted replies and push icon styling (2026-12-28 continued)

- **Push button Feishu icon defaults to gray**: The Feishu icon in the Agent message action bar ("Push this message to Feishu chat") is muted monochrome by default, matching Copy/Continue/Fork/Regenerate, and shows the colored Feishu mark only while hovered; pushing/success feedback stays unchanged.
- **Agent replies quote the user message in Feishu**: Final Agent replies to incoming Feishu user messages in group chats and the main chat must be sent as replies to the original message so Feishu displays a quote of that user message, making concurrent replies easy to tell apart. Panel-originated main-chat prompts with no corresponding Feishu message remain normal sends; if quote-reply sending fails, fall back to a normal send so no reply is lost.

## Chat-in-Feishu entry moved to footer (2026-12-28 continued)

- **Location and style**: Move the "Chat in Feishu" icon button beside the session title into the composer footer (to the right of the Agent-mode and permission pills) as an icon + label pill: Feishu icon plus "Chat in Feishu" / "在飞书中聊天". Hover/ripple interaction matches the two existing footer pills; at narrow widths it collapses to the icon only and exposes the label via tooltip. Remove the button from the session header.
- **Per-session isolation**: The footer button's busy state, action, and notice must correspond to the currently selected session; switching sessions must not inherit another session's in-flight state or open/notify the wrong group or main chat. Group creation captures the initiating session ID and config, and completion shows the matching group name.

## Push icon brightness and pending spinner (2026-12-28 continued)

- **Brighten the gray Feishu icon**: Because the logo is a filled block, its monochrome default in the "Push this message to Feishu chat" action looks heavier than neighboring line icons; raise its brightness in the idle state so it matches their visual weight, while hover still reveals the colored Feishu mark.
- **Spinner while sending**: After clicking push, the pending state should show a rotating loading icon (spinner) instead of a pulsing/static logo, remaining clearly visible during the request and switching to the success check when done.

## Feishu group welcome stays out of the plugin UI (2026-12-28 continued)

- **Send group welcome only to Feishu**: The welcome card sent when clicking "Chat in Feishu" creates and binds a group chat must only be delivered to the Feishu group; it must not be written to the session journal or shown in the OpenSider session transcript. Existing historical group welcome messages are also filtered out on load/sync. Keep the main-session first-connection welcome behavior unchanged.

## Feishu group owner on creation (2026-12-28 continued)

- **Make the user the Feishu group owner**: When Agent flow or "Chat in Feishu"/session management creates a group, the create request must set the authorized user as group owner while keeping the creating bot as group manager, so the user can manage or dissolve the group in Feishu. Existing bound groups remain unchanged.

## Feishu group settings layout and other-user access (2026-12-28 continued)

- **Group settings layout**: Put each Feishu group checkbox before its label; align the "Open in Feishu" and "Disconnect" action buttons to the right.
- **Respond to other users**: Add a per-group "是否响应其他用户" setting, unchecked by default (including existing bindings). When off, non-owner human members mentioning the bot do not trigger an Agent task; the bot replies "您当前无权与机器人聊天，如需开通请联系 {name}", where `{name}` is the authorized owner's Feishu name (fallback `管理员`). When on, other human members can chat with the bot normally.

## Standalone Feishu group chats page and member icon (2026-12-28 continued)

- **Standalone Feishu group chats page**: Extract Feishu group management from the connector detail into a top-level page at the same level as Connectors. Place its entry below Settings in the nav rail, separated by a divider (showing connector-extension capability), using the full-color Feishu icon. The page has a top name filter plus refresh action and a list of bound Feishu group cards matching the visual style of other list pages.
- **Member count icon**: The number at the top-right of each group card is the human member count (excluding bots); place a users icon matching the number's font size before it.
- **Group option copy**: Rename the first group option to "是否响应 @所有人".
- **Nav divider spacing**: Increase the vertical margin around the divider above the Feishu group chats nav entry to 4px (double the previous 2px).

- **Centered empty-session state**: When a new session has no messages, vertically center the greeting, composer, and footer actions (Agent/permission selectors, chat-in-Feishu) together in the content area instead of showing the old centered logo plus bottom-pinned composer. Use a Codex/Claude-like larger greeting: Chinese `今天一起做点什么？`, English `What shall we build today?`.
- **Quick command placeholder hint**: Extend the composer placeholder with `输入#使用快捷指令` / `Type # to use a quick command`, following the existing `@` / `/` hint style.
- **Header title centered on the row**: Center the header title relative to the full row (not shifted by unequal side control widths), ellipsize long titles on one line, and keep at least 24px spacing from side buttons.
- **Empty-state greeting spacing**: Increase the gap between the empty-session greeting and composer from 16px to 24px.
- **Align header title with window center**: Center the header title against the full window/viewport (including the right nav rail width in the centering bounds) so it lines up with the window title bar center, while keeping ≥24px side clearance and single-line ellipsis.

## Navigation rail two-tone icons (2026-12-28 continued)

- **Two-tone nav rail icons**: Replace the single-color lucide line icons for Sessions, Scheduled tasks, Quick commands, Connectors, Agents, and Settings with one consistent set of dual-color linear iconfont icons.
- **Theme and state adaptation**: The primary strokes inherit the button text color while accent details use the theme accent (`--brass`), keeping light/dark themes, active states, and existing unread dots legible; the full-color Feishu group chat entry and divider stay unchanged.

## Navigation rail two-tone icon optical size (2026-12-28 continued)

- **Match the Feishu icon's visible size**: The six two-tone nav icons rendered smaller than the bottom Feishu icon because the iconfont artwork occupies only ~65% of its viewBox; increase their rendered size to 28px so their visible glyphs match the 18px full-bleed Feishu mark while keeping the 36px buttons and rail width unchanged.

## Group settings page copy (2026-12-28 continued)

- **Rename page title and entry tooltip to "群聊设置"**: Change the Feishu group chats page header title and its nav rail entry tooltip/aria copy from "飞书群聊" to "群聊设置", with the English copy changed to "Group chat settings"; leave other Feishu-related in-page messages unchanged.

## Compact Feishu footer button label (2026-12-28 continued)

- **Shorten "在飞书中聊天" to "飞书聊天"**: Change the footer action bar's Feishu entry label to "飞书聊天" while keeping the icon, icon-only narrow mode and tooltip behavior unchanged; leave other Feishu copy surfaces (notice title, group card action) unchanged.

## Feishu connector uses wrapped lark-cli first (2026-12-28 continued)

- **Always operate Feishu through the connector's wrapped lark-cli**: The Agent must run every Feishu action via the official `lark-cli` through the OpenSider connector wrapper — never curl/raw HTTP or `connectors request feishu` OpenAPI — following `+shortcuts` > typed commands > `lark-cli api` escape hatch.
- **Check CLI capabilities before answering**: Before claiming an operation is unsupported, inspect `lark-cli <domain> --help`, `lark-cli skills list/read`, and `lark-cli schema`; treat lark-cli help/skills as the source of truth over OpenAPI memory.
- **Add chat operation guidance**: List common chat/message shortcuts (`+chat-list`, `+chat-search`, `+chat-members-list`, `+chat-update`, `+messages-send`); group dissolve/delete has no built-in shortcut, so confirm with the user then use `lark-cli api DELETE /open-apis/im/v1/chats/<chat_id> --as bot`, and remove the old Feishu REST fallback copy.

## Dissolve Feishu group from group settings (2026-12-28 continued)

- **Replace "Disconnect" with "Dissolve group chat"**: In Group chat settings, remove the per-group "Disconnect" button and replace it with "解散群聊" / "Dissolve group chat"; keep "Open in Feishu" and both response toggles unchanged.
- **Inline confirmation**: Clicking opens the same anchored confirmation popover used for session deletion (group name, detail "The group chat will be dissolved in Feishu and unbound from OpenSider. This cannot be undone.", cancel and dissolve actions); outside click, Esc and cancel dismiss it, and nothing runs before confirmation.
- **Dissolve first, then unbind**: On confirm, call Feishu to dissolve the group first; only after success remove the local binding and refresh the group list (bridge-origin sessions keep the existing session-cleanup behavior). If dissolving fails, keep the binding and show an error for retry. Existing session deletion unbinding stays unchanged.

## Show every bot group chat and add app owner as manager (2026-12-28 continued)

- **Show all chats the bot is in**: Group chat settings should list not only chats created by OpenSider sessions but also chats created by other users or the current user where the bot is a member; each card shows name/member count and exposes the two bot response settings ("Respond to @all" and "Respond to other users").
- **Hide dissolve when not sovereign**: Show "Dissolve group chat" only when the chat was created by OpenSider (session/bridge binding) or the bot itself is the group owner; external chats where the bot is only a member keep "Open in Feishu" and both response toggles but hide dissolve. Cards disappear after dissolve or when the bot leaves/is removed.
- **Make the app owner a manager on creation**: Groups created via OpenSider sessions keep the bot as owner (preserving management/dissolve sovereignty) while automatically adding the Feishu app owner (current authorized user, not other group members) as a group manager; existing groups where the user is owner stay compatible.
- **Grant required Feishu scopes**: Add chat manager write, creator-operate-as-owner, and chat delete scopes to the required Feishu permissions so existing apps can be guided to complete them on recheck.

## External group chats create UI sessions and sender labels (2026-12-28 continued)

- **Create a session when an external group starts chatting**: For group chats not created by OpenSider where the bot has no ownership (created by other users or the user themselves), once the bot receives messages and chats there, automatically create a matching OpenSider session named after the group (fixed session id derived from the Feishu `chat_id`); messages and future history belong to that session, and it is restored from journals even when chats happen while the panel is closed.
- **Prefix user messages with the sender name**: In external group sessions (including messages from other members when "Respond to other users" is enabled), render user messages with the sender display name prefix (`Name: content`) to make multi-user history easy to follow; OpenSider-created/bridged groups and the Feishu main session keep their existing rendering without the extra prefix.

## Navigation rail quick and connector icon replacements (2026-12-28 continued)

- **Replace the quick commands icon**: Swap the QR-like quick-command rail icon for a lightning icon from the same iconfont style (#45168319 `基础图标-极速`), keeping its size, active state and tooltip unchanged.
- **Replace the connectors icon**: Swap the plug rail icon for a connected-nodes icon from the same iconfont style (#45168744 `设备与通讯-链接`) to express linking multiple external services; keep the primary `currentColor` + accent `var(--brass)` palette so it matches the other rail icons and Feishu entry.

## Spin the Feishu chat button icon while pending (2026-12-28 continued)

- While the composer's Feishu chat button is pending (creating/binding a group chat), keep its colored Feishu icon and animate it with a spin; keep the button disabled to prevent duplicate actions.

## Inject current Feishu group context into group prompts (2026-12-28 continued)

- **Current group context**: when a Feishu group message is passed to the Agent, include the current chat's `chat_id` and group name in the prompt and state that references like "this group", "当前群", or "这个群" mean the current chat; group actions such as dissolving should use this `chat_id` directly instead of listing unrelated groups or asking the user which group to act on unless they explicitly name another group.

## Replace connectors nav icon with puzzle piece (2026-12-28 continued)

- **Replace the connectors icon with a puzzle piece**: Following how mainstream Agent/developer products depict connectors and integrations with puzzle/plugin imagery, replace the hard-to-recognize nodes icon on the Connectors rail entry with the same iconfont set's two-tone puzzle icon (#45168373 `基础图标-拼图`), keeping its size, active state, and overall icon style consistent with the other rail icons.

## Restore plug icon for connectors nav entry (2026-12-28 continued)

- **Use a plug/wiring connector icon**: Since the puzzle icon is also not obvious enough, switch the Connectors rail entry to the same iconfont set's plug icon (#45168717 `设备与通讯-插头`) so it is immediately recognizable as a connector/wiring plug; keep the 28px size and `currentColor` + `var(--brass)` styling.

## Tilt connectors plug icon diagonally (2026-12-28 continued)

- **Tilt the plug icon**: Rotate the Connectors rail entry's plug icon 45 degrees clockwise so it reads as a diagonal plug/wiring connector instead of a stiff upright one; keep its iconfont source, 28px size, and palette unchanged.

## Preserve and repair Feishu session group bindings (2026-12-28 continued)

- **Keep session-created group bindings intact**: Groups created through the Feishu chat button must stay bound to the originating OpenSider session; periodic group sync or concurrent state writes must not replace them with external synthetic bindings, which would hide the push-to-Feishu action in the composer and the dissolve action in Group chat settings.
- **Self-heal damaged bindings**: When an external synthetic binding matches a `binding` event in a real session journal, migrate it back to the real session binding and backfill provider/ACP metadata; also give newly created bindings a 2-minute protection window so a temporarily stale `ChatList` does not remove them.

## Feishu empty copy, model picker icon, and permission detail punctuation (2026-12-28 continued)

- **Feishu group empty-state copy**: When Group chat settings has no bound group chats, show the updated Chinese copy pointing to the 「飞书聊天」 action at the bottom of the conversation composer; align the English copy with the composer's "Chat in Feishu" action.
- **Model selector icon**: Replace the conversation composer model selector's `Cpu` icon with the more fitting lucide `BrainCircuit` icon.
- **Permission row descriptions without trailing periods**: Remove trailing sentence periods from every system permission row description (granted and needs-action, zh/en, all platforms); keep the bottom note paragraph punctuation unchanged.

## Show the Feishu groups rail entry only when Feishu is connected (2026-12-28 continued)

- **Entry and divider follow connection state**: Show the right rail's "Group chat settings" entry and the divider above it only when the Feishu connector is configured and enabled; when disconnected or disabled they are not rendered and take no rail space.
- **Fallback from stale page state**: If the persisted active tab is "Group chat settings" but the Feishu connector is not connected/enabled, switch back to the "Connectors" tab once connector state resolves so the user is not left on a page with no visible entry.

## Sync Feishu connection state and main-session model config (2026-12-28 continued)

- **Show entries and buttons right after setup completes**: Whether Feishu is connected from the Connectors page or by the built-in "Set up & connect" Agent session, the right-rail Group chat settings entry (with its divider) and the composer's Feishu chat button must appear immediately without refreshing the panel.
- **Use the currently selected Agent and model for the first message**: The Feishu main session (including messages sent directly from Feishu) must use OpenSider's selected provider/model instead of falling back to OpenCode's default free model, which can error and leave the first message stuck thinking.
- **Do not lose main-session config sync during daemon startup**: Provider/model/workdir values sent while the connector daemon is starting must still be written and persisted to the Feishu main session state.

## Avoid archived sessions when falling back selection (2026-12-28 continued)

- **Do not fall back to archived sessions after Feishu toggle or session removal**: When the selected virtual Feishu main session is removed because the Feishu connector was disabled, or when the selected session is deleted/cleared and selection has to move, the fallback must be a session that can actually be opened. Archived sessions keep only metadata in panel state (`messages: []`, `archivedAt` set), so selecting one shows the empty-chat hint even though its transcript is still on disk.
- **Self-heal archived selection state**: If persisted or runtime state points selection at an archived session, move selection to the first non-archived session; when no selectable session remains, create a fresh empty session so the conversation area never gets stuck on a misleading empty state.

## Detach Feishu group binding as external when deleting a session (2026-12-28 continued)

- **Session deletion unbinds without dissolving the Feishu group**: Deleting a session with a bound Feishu group must not call the dissolve API; the group and bot remain in Feishu.
- **Convert the group to an external group and preserve response settings**: The binding is converted in place to an `external` binding (`sessionId = feishu-group-<chatId>`), preserving group metadata and the "Respond to @all" / "Respond to other users" settings. The group stays visible in Group chat settings, both settings remain editable, and later group messages follow the external-group session flow.
- **Clear the deleted session journal to prevent reattachment**: Remove the deleted session's Feishu journal so group sync's repair logic cannot reattach the external binding to the deleted session or carry old session context into future group messages.
- **Deleting an orphan group session also clears its journal**: Deleting a `feishu-group-<chatId>` session must clear its leftover journal even when the panel has no matching binding, and `feishu.unbind` without a binding must clear the supplied session journal.
- **Journal-derived sessions must obey deletion tombstones**: After a session is deleted, `connectors.state`, `feishu.message`, and `connectors.feishuReplay` must not recreate or merge that session from journal events at or before the deletion time (`createdAt <= deletedAt`); only newer messages may create a fresh external-group session. Host must not broadcast unreferenced `feishu-group-*` journals as panel-only journals; active-binding journal recovery and the Feishu main session stay unchanged.

## Feishu main session is not renameable (2026-12-28 continued)

- **No rename entry in the session list**: Hovering the "Feishu · Main chat" session row must not show a rename pencil button; its title always displays the localized default "Feishu · Main chat" / 「飞书 · 主会话」, ignoring and clearing any previously persisted custom title.
- **Block the rename path end to end**: `renameSession` ignores `feishuMain`, and the Agent session update command continues to reject the main session; all other main-session interactions (chat, checkpoint restore, fork, stop, queue) stay unchanged.

## Feishu chat button spinner and remove success notice dialog (2026-12-28 continued)

- **Use a standard loading spinner while pending**: While the composer's "Chat in Feishu" button is creating/binding a group chat, replace the spinning Feishu logo with the standard lucide `LoaderCircle` + `animate-spin` spinner used elsewhere; keep the button disabled to prevent duplicate actions and keep the layout unchanged.
- **No in-app success notice after opening Feishu**: After clicking "Chat in Feishu" successfully opens the Feishu applink (regular session group create/reuse or main-session direct chat), do not show the in-app notice modal; the Feishu page itself explains the next step. Keep the existing error message when creation fails and there is no existing binding to fall back to.

## Use the official GitLab Tanuki logo for the connector icon (2026-12-28 continued)

- **GitLab connector uses the official Tanuki mark**: Replace the GitLab icon in connector lists and details with the official four-color Tanuki logo (`#E24329` / `#FC6D26` / `#FCA326`), keeping the existing `size` dimensions and layout alignment unchanged.

## Show Feishu task execution process in the plugin UI (2026-12-28 continued)

- **Show live process for Feishu tasks in the plugin UI**: The "Feishu · Main chat" session and sessions driven by Feishu group messages must show reasoning, tool calls, and streamed answer text in the plugin session UI like regular sessions instead of only the final answer; Feishu reply cards still send only the final result without process.
- **Merge process and final reply without duplicate bubbles**: Streamed process and the final journal reply merge into one assistant message; local UI persistence keeps the process, while the journal still stores only the final reply so clearing local UI state can still restore the final conclusion from the journal.
- **Use the official Meegle icon**: Replace the Feishu Project (Meegle) connector icon with the official `20251121-114942.png` from the Meegle site (no matching SVG was found; the PNG is bundled locally), keeping the existing `size` dimensions and layout alignment unchanged.

## Preserve running turns and drafts when switching panels (2026-12-28 continued)

- **Switching between sidebar and detached window must not interrupt a running session/task**: A turn already in progress must keep running; opening the detached webview or returning to the sidebar must not rebind it to a new session, reconnect/restart the Agent, or drop output.
- **Refresh restores in-progress content and running state**: Refreshing the sidebar or detached webview mid-turn must restore the user message, reasoning, tool calls and streamed text already produced, keep the composer in the running state (Stop button), and keep appending later output until the turn settles. A finished last turn must also be restorable after refresh.
- **Feishu tasks recover too**: Feishu main-session and group-triggered tasks restore their streamed process and running state after a panel switch/refresh and continue receiving updates.
- **Composer draft survives**: Unsent composer text and attachments must survive sidebar/detached switching and refresh; sending or clearing removes the draft.

## Feishu main session model options (effort) sync (2026-12-28 continued)

- **Show and persist model config options in "Feishu · Main chat"**: The Feishu main session has no ACP session id, but model-specific session config options for the selected model (such as OpenCode `deepseek/deepseek-flash`'s `thought_level` / effort option) must be shown, remembered, and applied like in regular sessions instead of being hidden because the runtime stayed on the default model.
- **Apply options to Feishu tasks**: Model config option values selected in the Feishu main session (such as effort) must sync with the main-session config to the connector daemon and be applied to the corresponding ACP session when a Feishu main-session task runs, without changing per-model memory for regular sessions.
- **Do not hijack other sessions**: Resolving model config options for the Feishu main session must never modify a running or idle ACP session bound to a regular session; use an unbound session or an independent probe when needed, and refresh option definitions promptly after a model switch.

## Auto-push UI-origin replies to Feishu with a user-message block (2026-12-28 continued)

- **Auto-push conclusions for UI-originated messages**: For the Feishu main session and OpenSider-created/bound Feishu group chats, when a user message is sent from the OpenSider plugin UI, automatically push the Agent's final conclusion to the corresponding Feishu chat after the turn finishes.
- **Lightweight user-message quote**: The pushed card shows the user message with a lightweight quote style matching Feishu native quotes — transparent background, thin left accent rule and text hierarchy (prefix copy: `用户消息：`), with only the rule and prefix in the accent color instead of a large filled block; the conclusion appears below, and long text must be escaped/truncated without breaking the card payload.
- **Push failures and cancellation too**: Cover normal, failed, and cancelled/stopped outcomes with short fallback text (for example `已停止本轮执行`, `执行失败：…`, `（没有返回内容）`); skip internal interrupted replacement turns.
- **Remove the manual push button**: Remove the hover "push this message to Feishu chat" action, its pending/pushed state and related i18n keys; remove or leave the old `feishu.pushMessage` path without UI callers.
- **Only OpenSider-created groups**: Regular-session auto-push applies only to OpenSider-created/bound groups (binding origin session/bridge); external groups and Feishu-originated messages keep existing behavior and never receive duplicate cards.
- **Background continuity**: When browser/VS Code is closed, Feishu-origin chat and tasks still run in the independent connector daemon as long as the Feishu connector is enabled/configured and its OS daemon service is running; UI-origin auto-push does not alter the daemon-only path.

## Per-session Agent / LLM / effort switching with next-turn activation (2026-12-28 continued)

- **Independent Agent per session**: Regular sessions, the Feishu main session, and Feishu group-bound sessions each keep their own Agent/model/effort configuration; switching the selected session's Agent never affects other running or idle sessions.
- **Immediate UI state, untouched active turn**: Both direct UI controls and natural-language Agent requests update the UI selection immediately; the currently running turn keeps its original Agent/model/effort, labels, and cancel target, and the new selection applies only to subsequent turns.
- **Natural-language switching**: The Agent can inspect and request a switch through new session config/switch CLI commands; after success it briefly explains the change and that it takes effect next turn without claiming the current turn uses it.
- **Non-blocking switching**: Remove the blocking "running task, confirm before switching Agent" modal and interrupt-all logic; switching is always non-blocking, latest action wins, and failed validation/connection keeps or rolls back to the previous working configuration with an error.
- **Feishu switching stays daemon-owned**: Feishu main/group session switches are watched and persisted by the connector daemon so they work while browser/VS Code is closed; on panel reconnect UI hydrates from persisted daemon state.
- **Background continuity**: With the Feishu connector enabled/configured, its independent OS service (browser `com.opensider.connectors` / VS Code `com.opensider.vscode.connectors`) keeps consuming Feishu events, running tasks, and sending cards after plugin processes close; Agent switching uses the daemon-owned control channel and never depends on Host/panel.

## Resizable task-detail split (2026-12-28 continued)

- **Draggable divider**: The split between the run-history list and result pane on the task detail page is draggable and persists the chosen width.
- **Sensible bounds**: Minimum left width ~140px and minimum right width ~200px; narrow panels clamp to available width so both panes remain usable.
- **Interaction feedback**: Hover highlights the divider, dragging thickens/highlights it, and release restores the idle/hover style; set a column-resize cursor and disable text selection while dragging, consistent with the session drawer resize. Support keyboard arrow adjustment and accessible separator semantics.

## Concurrent sessions on different Agents isolation fixes (2026-12-29 continued)

- **Parallel runs never interrupt each other**: Two sessions bound to different Agents can execute simultaneously; connecting, switching to, or replaying one Agent's session must not stop, clear, or misjudge another running session or its background replay/keep-alive state. Only a real host process exit ends those sessions' running state with per-session `turn.end` events.
- **Provider-scoped catalogs and config**: Session creation/reload checks and refreshes the target provider's own model catalog/fallback instead of the currently selected provider's catalog or pending model; each session's desired config is persisted independently and concurrent Host reads/writes cannot drop updates.
- **UI state routed per session**: Context-usage rings, tool/replay provider/model labels, and stream/end events route by session and turn binding so background updates cannot pollute the selected session; reloading restores running-turn bindings with the snapshot's provider.
- **Verification**: Added a Host concurrency test where two sessions on different Agents prompt at the same time and assert models/effort/prompts only reach their own runtimes.

## Scheduled-task Feishu notification title and run details (2026-12-29 continued)

- **Emoji title prefix**: Scheduled-task result cards no longer use the text prefix `定时任务：`; the title is `⏰ <task name>`.
- **Structured header**: The card body starts with four fixed lines for schedule, run start time, run duration, and status, followed by the conclusion/error body and `打开 OpenSider 查看完整结果。`.
- **Readable schedule**: Common cron expressions render in natural Chinese (`每天 09:00`, `每隔 15 分钟`, `每周一至周五 08:00`, `每月 15 日 10:05`); one-time tasks render `仅一次 · YYYY-MM-DD HH:mm`; complex expressions fall back to the original cron. Start time uses local `YYYY-MM-DD HH:mm:ss`; duration shows one decimal second under a minute and minutes/seconds or hours/minutes/seconds above.

## Hermes switch stuck at 2/6 starting process fix (2026-12-29 continued)

- **Hermes connect no longer stalls at the starting step**: Local Hermes ACP itself completes `initialize` in about 2 seconds on this machine (v1.1.2, local plugin loading), while the stall came from OpenSider synchronously scanning all of `~/.hermes` (tools, historical environments, uv caches: ~290k files / 11GB) and running `codesign`/`xattr` on native modules before launch.
- **Fast while keeping Gatekeeper protection**: Before launch only the active Hermes environment, required tools, and uv cache native modules are scanned; already-trusted files are persisted by path + size + mtime so unchanged files skip `codesign`/`xattr`; collection and signing run concurrently so first connect finishes in seconds and later connects faster, and progress advances to handshake normally.
- **Cancellation/update safety**: Changed fingerprints (Hermes update/file changes) are re-trusted; cache writes use temp file + rename and missing directories do not block connect.


## Scheduled-task message delivery (2026-12-31)

- Feishu-enabled scheduled tasks can push results to the bot private notification (default checked; existing behavior with card + main journal notification) and optionally to multiple selected bot groups.
- Group pushes send the same result card without writing the main-session notification journal; one failing group must not block bot push or other groups. When Feishu is not configured/enabled, no notification is sent.
- Old jobs without notification config behave as bot-only; editing/saving preserves existing settings. UI shows the delivery section only while Feishu is configured, authorized, and enabled.

## Stale daemon auto-replacement and restore-checkpoint/regenerate fixes (2027-01-01)

- **Stale daemon auto-replacement**: After a Host update or restart, if the running connector daemon's version/binary differs from the current Host, the Host must terminate and replace it with the new daemon instead of reusing any process that answers IPC. Older daemons lacking new requests (such as `feishu.panelPrompt` and `feishu.sessionConfig`) silently break panel sends, restore checkpoint and regenerate after upgrades.
- **Restore checkpoint and regenerate must take effect**: Confirming restore checkpoint / regenerate must reset the conversation branch through the daemon and actually invoke the Agent; on failure the optimistic update is reverted and the error is surfaced. The panel's `historyRevision` must stay in sync with the daemon's authoritative revision so resets and sends still work across multiple panels or recovered daemon state.
- **Existing users are covered automatically**: Upgrading users must not have to manually kill stale processes; the new Host validates and replaces stale daemons on startup/connection.

## 飞书消息正文内嵌工作区图片（2027-01-03）

- **图文混合展示**：Agent 回复中符合 OpenSider 工作区图片识别规则的本地 Markdown 图片（`outputs/...`、`browser/screenshots/...`，含嵌套目录），在发送到飞书的会话结果卡片和面板回推卡片中，应上传到飞书并以 `![alt](img_key)` 在原文位置内嵌展示，保持文字与图片顺序，而不是留下飞书无法访问的本地路径。
- **识别规则与 UI 一致**：只识别 `artifact-link` 同样接受的工作区相对图片路径；支持 `./`、URL 编码、中文/空格、反斜杠归一化、query/fragment 去除和大小写不敏感前缀；拒绝 `..`、绝对路径、Windows 盘符、外链/协议链接、其他目录、非图片文件、缺失文件和符号链接逃逸；Markdown 代码块/行内代码中的图片语法不处理。
- **降级不阻塞消息**：图片不存在、非法、超过 10 MB、数量超过单条消息上限、上传失败或格式不受支持时，降级为 alt 文本（alt 为空则移除该图片语法），文字消息仍正常发送；不丢文本、不重复发送、不改变现有引用回复与 fallback 行为。
- **覆盖范围**：覆盖 `finishTask` 的飞书会话/群聊/面板回合结果和 `pushPanelReply` 的 UI 回推结论；覆盖浏览器插件与 VS Code 插件。交互卡片、欢迎/设置卡片、定时任务通知卡、纯文本消息和非图片工作区链接保持现状；外链图片不下载不上传。
- **工作区兼容**：浏览器与 VS Code 插件都使用当前会话真实 workspace root 解析图片；Host/daemon 增量传递 cwd/workspace，缺失时按现有任务/绑定/工作区回退，不改状态 schema、不触碰用户已有会话数据。
- **权限与文案**：使用现有飞书 `im:resource` scope 与 bot 身份上传，不新增授权流程；Agent prompt/skill 已规定正确的 workspace-relative 图片格式，本期不改 Agent 可见文案，也不新增用户可见提示文案。

## Panel session binding revision inheritance and legacy repair (2027-01-03)

- **Bindings created from panel sessions inherit the branch revision**: creating a Feishu group binding for an existing panel session must seed `historyRevision` from `panelRevisions[sessionId]` instead of zero. Otherwise the next panel send carries the UI revision and the daemon rejects it with history-changed before queueing, so the page flashes, the optimistic message disappears and no task starts.
- **Existing inconsistent bindings self-heal**: when loading/saving state, a session/bridge binding whose `historyRevision` is lower than the panel revision for the same session adopts the higher value. The repair is idempotent and non-destructive: it keeps `panelRevisions`, journals, session bodies, pins, archived state and unknown data semantics untouched, leaves external bindings and the main session alone, and requires no user cleanup or session recreation.
- **Strict revision checks remain**: genuinely mismatched UI revisions are still rejected. Reset still increments the authoritative revision once and writes it back; queue/send-now, restore checkpoint, regenerate, edit-resend, duplicate idempotency and interrupt behavior stay unchanged; first group sends keep/merge panel history through `HistorySeeded`.
