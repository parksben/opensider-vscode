/**
 * 侧栏 webview 与扩展宿主之间的线协议。
 *
 * 只描述「聊天 + Agent」：Agent 探测、模型、会话模式、权限、会话与附件。
 * 浏览器那套（页面工具、标签接管、截图、划词）在 VS Code 里没有对应物。
 */

export type AttachmentKind = "image" | "file" | "folder";

export type AttachmentItem = {
  path: string;
  name: string;
  kind: AttachmentKind;
  missing?: boolean;
  /** 编辑器选区芯片：`path` 带行号保持唯一，`filePath` 才是真实文件。 */
  editorSelection?: boolean;
  pinned?: boolean;
  filePath?: string;
  relativePath?: string;
  languageId?: string;
  startLine?: number;
  endLine?: number;
  snippet?: string;
};

/** 编辑器里打开的一个文件，`@` 菜单用它替代原先的浏览器标签页。 */
export type EditorTab = {
  path: string;
  relativePath: string;
  name: string;
  languageId?: string;
  active?: boolean;
  dirty?: boolean;
};

/**
 * The file the user is looking at right now.
 *
 * This is ambient context — it answers "what does *this function* mean?" — and it is
 * pushed on every focus change, so it deliberately carries **no file contents**. The
 * agent already has the workspace and a read tool; shipping a window of source on every
 * cursor move would cost bytes continuously and go stale between the push and the
 * prompt. What travels is the pointer: where the user is, not what is there.
 */
export type ActiveFile = {
  path: string;
  relativePath: string;
  languageId: string;
  dirty: boolean;
  /** 1-based caret position. */
  line: number;
  column: number;
  /** Only set when a non-empty selection is highlighted. 1-based and inclusive. */
  selection?: { startLine: number; endLine: number };
  lineCount: number;
};

/**
 * The VS Code window this chat is happening in.
 *
 * Several windows can be open at once, and editor features (Playwright, the integrated
 * browser, opening a tab) follow whichever window they are pointed at. `id` is the
 * numeric `vscodeWindowId` those features use. It is omitted when the window's log
 * path does not carry one (some web hosts). `sessionId` changes when this window
 * reloads, so it identifies this load of the window rather than the process.
 */
export type EditorWindow = {
  /** Numeric VS Code window id. Absent when it cannot be read. */
  id?: number;
  /** `vscode.env.sessionId` for this window. */
  sessionId: string;
  /** `vscode.env.appName`, e.g. "Cursor" or "Visual Studio Code". */
  appName: string;
  /** `vscode.env.uriScheme`, e.g. "cursor" or "vscode". */
  uriScheme: string;
  /** Whether this window currently has focus. */
  focused: boolean;
};

/** 一条正在跑（或跑完）的命令，卡片和终端共用这一份状态。 */
export type TerminalState = {
  terminalId: string;
  command: string;
  cwd?: string;
  output: string;
  truncated: boolean;
  running: boolean;
  exitCode?: number;
  signal?: string;
};

/** Agent 报上来的上下文用量（ACP `usage_update`）。不报就没有这个控件。 */
export type ContextUsage = {
  /** 当前上下文里的 token 数。 */
  used: number;
  /** 上下文窗口总量。 */
  size: number;
  /** 本次会话累计花费，引擎给了才有。 */
  cost?: { amount: number; currency?: string };
};

/** 一轮里被写入的一个工作区文件。 */
export type ChangedFile = {
  path: string;
  relativePath: string;
  change: "created" | "modified" | "deleted";
  /** Line additions for this turn's edit. Omitted when the diff cannot be measured. */
  additions?: number;
  /** Line deletions for this turn's edit. Omitted when the diff cannot be measured. */
  deletions?: number;
  /**
   * Snapshot of the file before this edit (`null` = created / empty left side).
   * Used to open a per-change diff; omitted when the tool call carried no before text.
   */
  oldText?: string | null;
  /**
   * Snapshot of the file after this edit (`null` = deleted / empty right side).
   * Used to open a per-change diff; omitted when the tool call carried no after text.
   */
  newText?: string | null;
};

export type AgentModel = {
  id: string;
  name: string;
};

export type AgentPolicy = "ask" | "workspace" | "auto" | "unattended";

/**
 * Where a session's mode comes from: a config option (the spec-preferred shape) or the
 * legacy `modes` list. The panel renders both the same way; only the set path differs.
 */
export type AgentModeSource = "config" | "modes";

/**
 * Semantic class of a mode. Used **only** to pick an icon — never to decide behavior, so
 * a misclassification costs nothing but a wrong glyph.
 */
export type AgentModeKind =
  | "plan"
  | "build"
  | "ask"
  | "agent"
  | "edits"
  | "auto"
  | "full_access"
  | "unknown";

export type AgentModeOption = {
  id: string;
  name: string;
  desc?: string;
  kind: AgentModeKind;
};

export type AgentOptionValue = {
  id: string;
  name: string;
  desc?: string;
};

/**
 * A session config option the agent advertises beyond `mode` / `model` — spec categories
 * `thought_level` (the engine's own reasoning effort) and `model_config` (per-model
 * switches such as Claude's `Fast mode` or Cursor's `Fast`). The host pushes the whole
 * list verbatim; the panel renders only the categories it knows.
 */
export type AgentOption = {
  id: string;
  category?: string;
  name: string;
  type?: string;
  current?: string;
  values?: AgentOptionValue[];
};

export type AgentMark =
  | "cursor"
  | "opencode"
  | "claude"
  | "copilot"
  | "codebuddy"
  | "gemini"
  | "qwen"
  | "kimi"
  | "iflow"
  | "trae"
  | "qoder"
  | "hermes"
  | "generic"
  | "agents"
  | "codex"
  | "stepclaw"
  | "cursor_builtin";

export type AgentCaps = {
  models: boolean;
  questions: boolean;
  plans: boolean;
  todos: boolean;
  /** The Agent can absorb a message into its running turn (native steering). */
  steer: boolean;
};

export type AgentSource = "official" | "builtin" | "local";

export type AgentInfo = {
  id: string;
  name: string;
  mark: AgentMark;
  command?: string;
  installed: boolean;
  hint?: string;
  caps: AgentCaps;
  disabled?: boolean;
  description?: string;
  source?: AgentSource;
  iconKey?: string;
  docsUrl?: string;
  platformSupported?: boolean;
  lastUsedAt?: number;
};

export type AgentProgress = {
  phase: string;
  index: number;
  total: number;
  label: string;
};

/**
 * A skill installed globally on this machine. `name` is the identifier the CLI knows;
 * `alias` is the skill's own display name, which is what the probe menu lists.
 */
export type SkillItem = {
  name: string;
  alias: string;
  source: SkillSource;
  /** Absolute path of the skill's SKILL.md. */
  path: string;
  description: string;
};

/** Which global directory a skill came from: the small tag next to its name in the menu. */
export type SkillSource =
  | "claude"
  | "cursor"
  | "agents"
  | "codex"
  | "stepclaw"
  | "cursor_builtin";

/** 一段编辑器选区，随 prompt 一起发给宿主。 */
export type CodeAttachment = {
  path: string;
  relativePath: string;
  languageId: string;
  startLine: number;
  endLine: number;
  text: string;
};

export type ConnectorView = {
  id: string;
  kind: "builtin" | "custom";
  name: string;
  description: string;
  instructions?: string;
  icon: string;
  enabled: boolean;
  configured: boolean;
  config: Record<string, string>;
  credentialKeys?: string[];
  credentialSet?: Record<string, boolean>;
  createdAt?: number;
  updatedAt?: number;
};

export type FeishuBinding = {
  historyRevision?: number;
  chatId: string;
  name: string;
  sessionId: string;
  origin: "session" | "bridge" | "external" | string;
  canDissolve?: boolean;
  cwd?: string;
  providerId?: string;
  modelId?: string;
  optionValues?: Record<string, string>;
  modeId?: string;
  policy?: AgentPolicy;
  availableModes?: string[];
  configRevision?: number;
  acpSessionId?: string;
  acpSessionProvider?: string;
  respondToAll: boolean;
  respondToOthers?: boolean;
  memberCount: number;
  humans?: string[];
  humanNames?: Record<string, string>;
  bots?: string[];
  multiUserNotified?: boolean;
  createdAt: number;
  updatedAt?: number;
  lastCompletedAt?: number;
};

export type ConnectorPanelSessionConfig = {
  sessionId: string;
  providerId?: string;
  modelId?: string;
  optionValues?: Record<string, string>;
  modeId?: string;
  policy?: AgentPolicy;
  availableModes?: string[];
  configRevision?: number;
  updatedAt?: number;
};

export type FeishuState = {
  mainHistoryRevision?: number;
  ownerOpenId?: string;
  ownerName?: string;
  mainChatId?: string;
  mainWelcomeSent?: boolean;
  mainProviderId?: string;
  mainModelId?: string;
  mainOptionValues?: Record<string, string>;
  mainModeId?: string;
  mainPolicy?: AgentPolicy;
  mainAvailableModes?: string[];
  mainConfigRevision?: number;
  mainAcpSessionId?: string;
  mainAcpSessionProvider?: string;
  mainNeedsContext?: boolean;
  mainLastNoticeId?: string;
  bindings?: Record<string, FeishuBinding>;
  /** Branch revisions of panel-only conversations owned by the daemon runtime. */
  panelRevisions?: Record<string, number>;
  panelConfigs?: Record<string, ConnectorPanelSessionConfig>;
};

export type ConnectorJournalAttachment = { name: string; path: string };

export type ConnectorJournalEvent = {
  type: "message" | "binding";
  id?: string;
  role?: "user" | "assistant";
  text?: string;
  attachments?: ConnectorJournalAttachment[];
  sender?: string;
  source?: string;
  createdAt?: string;
  sessionId?: string;
  acpSessionId?: string;
  acpSessionProvider?: string;
  providerId?: string;
  modelId?: string;
  cwd?: string;
  chatId?: string;
  removedChatIds?: string[];
};

export type ConnectorQueuedMessage = {
  sessionId?: string;
  messageId: string;
  text: string;
  source?: string;
  attachments?: ConnectorJournalAttachment[];
  revision?: number;
};

export type ConnectorOnboarding = {
  connector: "feishu" | "meegle";
  step: string;
  mode?: string;
  appId?: string;
  profile?: string;
  host?: string;
  creationUrl?: string;
  permissionLink?: string;
  authUrl?: string;
  userCode?: string;
  error?: string;
  permissionsError?: string;
  daemonWarning?: string;
  warnings?: string[];
  manual?: boolean;
  ownerName?: string;
  updatedAt?: number;
};

export type DaemonStatus = {
  running?: boolean;
  startedAt?: number;
  feishu?: {
    enabled?: boolean;
    configured?: boolean;
    profile?: string;
    ready?: Record<string, boolean>;
    error?: string;
    botOpenId?: string;
    botName?: string;
    botAppId?: string;
  };
};

export type ExtToHost =
  | { type: "hello" }
  | { type: "connectors.command"; requestId?: string; command: string; payload?: Record<string, unknown> }
  /**
   * Ask the host to read the latest GitHub Release.
   * `announce` is the panel's first check after it loads: a newer tag should open the
   * update dialog. Later polls omit it and only refresh the header button.
   */
  | { type: "release.check"; announce?: boolean; requestId?: string }
  /**
   * `cwd` is where an ACP session runs and follows the active editor in a multi-root
   * workspace. `key` is the window's stable identity and is what persisted state is
   * filed under, so history does not move when the user switches roots.
   */
  | { type: "workspace.set"; cwd: string; key?: string; name?: string }
  /**
   * Which VS Code window this sidebar belongs to. Sent at startup and again when the
   * window gains or loses focus, so a newly spawned agent process inherits the id.
   */
  | { type: "window.set"; window: EditorWindow }
  | { type: "agents.detect" }
  | { type: "agent.setEnabled"; requestId: string; id: string; enabled: boolean }
  | { type: "skills.refresh" }
  | {
      type: "agent.connect";
      providerId: string;
      policy?: AgentPolicy;
      modeId?: string;
      /** Legacy flat remembered values (configId → value); sent by older panels. */
      optionValues?: Record<string, string>;
      /** Remembered config-option values per model (modelId → configId → value). */
      optionValuesByModel?: Record<string, Record<string, string>>;
    }
  | { type: "agent.cancelConnect" }
  | { type: "agent.setPolicy"; policy: AgentPolicy }
  | { type: "agent.setMode"; modeId: string; sessionId?: string; providerId?: string; localSessionId?: string }
  | {
      type: "agent.setOption";
      configId: string;
      value: string;
      sessionId?: string;
      modelId?: string;
      providerId?: string;
      localSessionId?: string;
    }
  | {
      type: "prompt";
      text: string;
      sessionId?: string;
      requestId?: string;
      /**
       * Leading `/skill-name` list the panel asks for. The host prepends it in front of
       * everything else: a slash invocation only counts when it is the very first thing
       * the CLI reads.
       */
      skillPrefix?: string;
      /** Editor selections shown as chips on the user's message. */
      attachments?: CodeAttachment[];
      /**
       * Steering: inject this message into the running turn instead of starting
       * a new one. The host only accepts it when the Agent advertises caps.steer.
       */
      steer?: boolean;
      /**
       * The file the user was looking at when they hit send. The host turns it into a
       * one-line `[Current file]` block, and drops it when `attachments` already pin
       * that exact range.
       */
      currentFile?: ActiveFile;
      /**
       * The VS Code window this chat is in, read at send time. The host turns it into a
       * `[Current window]` block so editor features are aimed at this window.
       */
      currentWindow?: EditorWindow;
      /** 「立即发送」：该会话正在跑就先取消它，等它收尾再开始这一轮。 */
      interrupt?: boolean;
      /** Extension-only metadata used to rebuild the active turn after a panel refresh/detach. */
      localSessionId?: string;
      messageId?: string;
      userText?: string;
      userAttachments?: AttachmentItem[];
      modelId?: string;
      providerId?: string;
      optionValues?: Record<string, string>;
      modeId?: string;
    }
  | { type: "cancel"; sessionId?: string }
  | { type: "session.new"; requestId?: string; localSessionId?: string; providerId?: string }
  | { type: "session.use"; sessionId: string; requestId?: string; localSessionId?: string; providerId?: string }
  | { type: "session.fork"; sessionId: string; requestId?: string; localSessionId?: string; providerId?: string }
  | {
      type: "session.config";
      localSessionId: string;
      providerId?: string;
      modelId?: string;
      optionValues?: Record<string, string>;
      modeId?: string;
      policy?: AgentPolicy;
      availableModes?: string[];
    }
  /** 恢复一条已归档的会话：Host 从 sessions/<id>.json 读回正文并分片返回。 */
  | { type: "session.restore"; requestId: string; id: string }
  /**
   * 归档一批会话。由 Host 落地：只有 `sessions/<id>.json` 真的存在时才会把正文从
   * 索引里摘掉，所以面板不必（也无法）自己判断正文有没有镜像过去。
   */
  | { type: "session.archive"; requestId: string; ids: string[] }
  | { type: "fs.pick"; requestId: string; mode?: FsPickMode }
  /** Attach existing workspace paths (explorer / editor URI drops) without copying bytes. */
  | { type: "fs.attachPaths"; requestId: string; paths: string[] }
  | { type: "fs.upload"; requestId: string; name: string; dir?: string; base64: string }
  | { type: "fs.save"; requestId: string; name?: string; imageBase64: string; mime: "image/jpeg" }
  | { type: "fs.preview"; requestId: string; path: string }
  /**
   * Ask the host to summarize a session title in an isolated one-shot ACP session.
   * Older hosts reply `host.unsupported`; the extension treats that as a silent failure.
   */
  | { type: "title.generate"; requestId: string; prompt: string }
  | { type: "permissions.status"; requestId: string; locale?: string }
  | {
      type: "permissions.open";
      requestId: string;
      locale?: string;
      capabilities?: SystemPermission[];
    }
  | { type: "models.refresh"; providerId?: string; force?: boolean }
  | { type: "model.set"; modelId: string; sessionId?: string; providerId?: string; localSessionId?: string }
  | {
      type: "permission.reply";
      id: number;
      outcome: { outcome: "selected"; optionId: string } | { outcome: "cancelled" };
    }
  | { type: "cursor.reply"; id: number; result: unknown }
  | { type: "automation.list"; requestId?: string }
  | { type: "automation.models"; requestId: string; providerId: string; refresh?: boolean }
  | { type: "automation.cron.save"; requestId?: string; job: AutomationCronJobInput }
  | { type: "automation.cron.delete"; requestId?: string; id: string }
  | { type: "automation.cron.setEnabled"; requestId?: string; id: string; enabled: boolean }
  | { type: "automation.crons.markViewed"; requestId?: string }
  | { type: "automation.cron.run"; requestId?: string; id: string }
  | { type: "automation.run.get"; requestId: string; jobId: string; runId: string }
  | { type: "automation.run.stop"; requestId?: string; jobId: string; runId: string }
  | { type: "automation.quick.save"; requestId?: string; item: AutomationQuickInput }
  | { type: "automation.quick.delete"; requestId?: string; id: string }
  | { type: "automation.quick.setEnabled"; requestId?: string; id: string; enabled: boolean }
  | { type: "automation.quick.used"; requestId?: string; name: string }
  | { type: "ui.state.set"; state: Record<string, unknown> }
  | { type: "ui.state.set"; index: number; total: number; data: string }
  | { type: "sessions.commandResult"; id: string; ok: boolean; data?: unknown; error?: string };

export type SystemPermission = "microphone" | "screen" | "accessibility" | "automation";
export type SystemPermissionStatus =
  | "granted"
  | "needs_action"
  | "not_required"
  | "unknown"
  | "unsupported";

export type SystemPermissionRow = {
  capability: SystemPermission;
  status: SystemPermissionStatus;
  detail?: string;
  action?: string;
};

export type SystemPermissionsReport = {
  platform: string;
  helperPath?: string;
  nativeHelper?: boolean;
  rows: SystemPermissionRow[];
  note?: string;
  opened?: boolean;
  error?: string;
};


export type AutomationScheduleKind = "cron" | "once";

export type AutomationRunSummary = {
  id: string;
  at: number;
  startedAt?: number;
  finishedAt?: number;
  trigger?: string;
  running?: boolean;
  ok?: boolean;
  skipped?: boolean;
  error?: string;
  durationMs?: number;
  finalText?: string;
};

export type AutomationNotifyConfig = {
  bot?: boolean;
  groups?: boolean;
  groupChatIds?: string[];
};

export type AutomationCronJob = {
  id: string;
  name: string;
  prompt: string;
  scheduleKind: AutomationScheduleKind;
  cron?: string;
  runAt?: number;
  enabled: boolean;
  providerId: string;
  modelId?: string;
  workspace?: string;
  createdAt?: number;
  updatedAt?: number;
  runCount?: number;
  lastRunAt?: number;
  lastRunStatus?: string;
  lastError?: string;
  nextRunAt?: number;
  notify?: AutomationNotifyConfig;
  runs?: AutomationRunSummary[];
};

export type AutomationCronJobInput = {
  id?: string;
  name: string;
  prompt: string;
  scheduleKind: AutomationScheduleKind;
  cron?: string;
  runAt?: number;
  enabled: boolean;
  providerId: string;
  modelId?: string;
  workspace?: string;
  notify?: AutomationNotifyConfig;
};

export type AutomationQuickCommand = {
  id: string;
  name: string;
  content: string;
  enabled: boolean;
  createdAt?: number;
  updatedAt?: number;
  lastUsedAt?: number;
};

export type AutomationQuickInput = {
  id?: string;
  name: string;
  content: string;
  enabled: boolean;
};

export type AutomationState = {
  crons: AutomationCronJob[];
  quicks: AutomationQuickCommand[];
  hasUnseenRuns?: boolean;
};

export type AutomationRunEvent = {
  kind: "text" | "tool" | "status" | "error" | string;
  at?: number;
  text?: string;
  title?: string;
  status?: string;
  toolCallId?: string;
  toolName?: string;
  detail?: string;
};

export type AutomationRunRecord = {
  id: string;
  jobId: string;
  jobName?: string;
  prompt?: string;
  trigger?: string;
  at: number;
  startedAt?: number;
  finishedAt?: number;
  running?: boolean;
  ok?: boolean;
  skipped?: boolean;
  error?: string;
  durationMs?: number;
  finalText?: string;
  events: AutomationRunEvent[];
};

export type HostStatusState = "starting" | "idle" | "connecting" | "ready" | "error" | "missing";

export type FsPickMode = "mixed" | "files" | "folders";

export type AcpUpdateMessage = { type: "update"; update: Record<string, unknown>; sessionId?: string };

export type TurnReplayPrompt = {
  messageId?: string;
  text?: string;
  attachments?: AttachmentItem[];
};

export type TurnReplaySnapshot = {
  localSessionId?: string;
  providerId?: string;
  running: boolean;
  startedAt?: number;
  durationMs?: number;
  modelId?: string;
  prompt?: TurnReplayPrompt;
};

export type FeishuReplayUpdate = {
  revision?: number;
  assistantId?: string;
  modelId?: string;
  update: Record<string, unknown>;
};

export type HostToExt =
  | { type: "hello"; workspace: string; agentPath: string; providerId?: string; version?: string; uiStatePatch?: boolean }
  | { type: "release"; version?: string; latest?: string; checkedAt?: string; announce?: boolean; requestId?: string }
  | { type: "ui.state"; state: Record<string, unknown> | null }
  | { type: "ui.state"; index: number; total: number; data: string }
  /** 镜像落盘回执：`savedAt` 原样带回面板写的那份状态的时间戳，用来配对归档请求。 */
  | { type: "ui.state.saved"; savedAt?: string; ok?: boolean; error?: string }
  | { type: "status"; state: HostStatusState; error?: string; providerId?: string; uiStatePatch?: boolean }
  | { type: "agents"; agents: AgentInfo[]; selectedId?: string }
  | { type: "agent.enableResult"; requestId: string; id: string; enabled: boolean; ok: boolean; error?: string }
  | { type: "agent.progress"; progress: AgentProgress }
  | { type: "session"; sessionId: string; replay?: boolean; created?: boolean; forked?: boolean; running?: boolean; requestId?: string }
  /** 归档正文分片；error 非空时没有 data。拼法同 ui.state 的 StateChunkSink。 */
  | {
      type: "session.restore";
      requestId: string;
      index?: number;
      total?: number;
      data?: string;
      error?: string;
    }
  /** 归档结果：`ids` 已落地；`skipped` 是 Host 没有正文文件、拒绝归档的会话。 */
  | {
      type: "session.archived";
      requestId: string;
      archivedAt?: string;
      ids?: string[];
      skipped?: string[];
      error?: string;
    }
  | AcpUpdateMessage
  | {
      type: "turn.replay";
      sessionId: string;
      updates: AcpUpdateMessage[];
      messages?: HostToExt[];
      snapshot?: TurnReplaySnapshot;
    }
  | { type: "turns.running"; sessionIds: string[] }
  | {
      type: "connectors.feishuReplay";
      revision?: number;
      sessionId: string;
      running: boolean;
      startedAt?: number;
      durationMs?: number;
      updates: FeishuReplayUpdate[];
      messages?: ConnectorJournalEvent[];
    }
  | { type: "replay.done" }
  | { type: "permission"; id: number; params: Record<string, unknown>; sessionId?: string }
  | { type: "cursor"; id?: number; method: string; params: Record<string, unknown>; sessionId?: string }
  | { type: "turn.end"; stopReason: string; sessionId?: string; error?: string; interrupted?: boolean }
  /** The host refused this prompt: the session is already running. The panel requeues it. */
  | { type: "prompt.busy"; requestId: string; sessionId?: string }
  /** Injecting into the running turn failed; the panel requeues the message. */
  | { type: "prompt.steerFailed"; requestId: string; sessionId?: string; reason?: string }
  /**
   * 注入成功：Agent 已经确认接手这条引导消息。面板据此把「还没被读到」的标记摘掉，
   * 之后到达的输出才开始渲染在那条用户消息之后。
   */
  | { type: "prompt.steerAccepted"; requestId: string; sessionId?: string }
  | { type: "models"; models: AgentModel[]; currentId: string; providerId?: string }
  | {
      type: "agentModes";
      source: AgentModeSource;
      configId?: string;
      currentId: string;
      options: AgentModeOption[];
      pinned?: string;
      /** False when there is nothing to switch (fewer than two modes advertised). */
      available: boolean;
      providerId?: string;
    }
  | { type: "agentOptions"; modelId?: string; options: AgentOption[]; providerId?: string }
  | { type: "skills"; items: SkillItem[] }
  | {
      type: "automation.state";
      requestId?: string;
      crons: AutomationCronJob[];
      quicks: AutomationQuickCommand[];
      hasUnseenRuns?: boolean;
      agents?: AgentInfo[];
      models?: AgentModel[];
      currentProviderId?: string;
      defaults?: { providerId?: string; modelId?: string };
      workspace?: string;
      error?: string;
      savedId?: string;
    }
  | {
      type: "automation.models";
      requestId: string;
      providerId: string;
      models: AgentModel[];
      error?: string;
    }
  | {
      type: "automation.run";
      requestId: string;
      jobId: string;
      runId: string;
      run?: AutomationRunRecord;
      error?: string;
    }
  | { type: "title.generated"; requestId: string; title?: string; error?: string }
  | {
      type: "connectors.state";
      views: ConnectorView[];
      secretBackend: string;
      feishu: { bindings: FeishuBinding[]; state: FeishuState | null; enabled: boolean };
      journals: Record<string, ConnectorJournalEvent[]>;
      queues?: Record<string, ConnectorQueuedMessage[]>;
      onboarding?: ConnectorOnboarding | null;
      daemon?: DaemonStatus;
    }
  | {
      type: "connectors.actionResult";
      requestId?: string;
      command?: string;
      ok: boolean;
      data?: unknown;
      error?: string;
    }
  | { type: "connectors.onboarding"; onboarding: ConnectorOnboarding }
  | { type: "connectors.daemonEvent"; event: string; payload?: unknown }
  | {
      type: "session.config";
      sessionId: string;
      providerId?: string;
      modelId?: string;
      optionValues?: Record<string, string>;
      modeId?: string;
      policy?: AgentPolicy;
      revision?: number;
      pending?: boolean;
    }
  | { type: "sessions.command"; id: string; action: string; args?: Record<string, unknown> }
  | { type: "permissions.report"; requestId?: string; report: SystemPermissionsReport }
  | { type: "fs.picked"; requestId: string; items: AttachmentItem[]; cancelled?: boolean; error?: string }
  | { type: "fs.saved"; requestId: string; items: AttachmentItem[]; error?: string }
  | { type: "fs.uploaded"; requestId: string; items: AttachmentItem[]; error?: string }
  | {
      type: "fs.previewed";
      requestId: string;
      mime?: string;
      size?: number;
      index?: number;
      total?: number;
      data?: string;
      error?: string;
    }
  // An older host replying to a command it does not implement.
  | { type: "host.unsupported"; requestId: string; command?: string; error?: string };
