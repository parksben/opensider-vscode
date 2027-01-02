import { copyFile, mkdir, readFile, readdir, stat, writeFile } from "node:fs/promises";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readFileSync, renameSync, statSync, unlinkSync } from "node:fs";
import { homedir } from "node:os";
import path from "node:path";
import * as vscode from "vscode";
import {
  sameActiveFile,
  Throttle,
  type ActiveFile,
  type ConnectorJournalEvent,
  type FeishuReplayUpdate,
  type TurnReplayPrompt,
} from "@shared";
import { readActiveFile } from "./active-file";
import { HostProcess, hostBinary, type HostMessage } from "./host";
import { readSelection, selectionKey, workspaceCwd, type CodeAttachment } from "./selection";
import { openEditorTabs, openWorkspaceFile, resolveWorkspaceFile, workspaceIdentity } from "./workspace-files";
import { DiffDocuments, DIFF_SCHEME } from "./diff-doc";
import { OutputDocuments, OUTPUT_SCHEME } from "./output-doc";
import { ensureExplorerDragHitTesting } from "./explorer-drag-style";
import { TerminalRegistry } from "./terminal";
import { browserExtensionInstalled } from "./browser-install";
import { workspaceStatePath } from "./state-path";
import { readEditorWindow } from "./window-info";

type WebviewMessage =
  | { type: "ready" }
  | { type: "host"; message: HostMessage }
  | { type: "open"; path: string; startLine?: number; endLine?: number }
  | {
      type: "openDiff";
      path: string;
      change: "created" | "modified" | "deleted";
      oldText?: string | null;
      newText?: string | null;
    }
  | { type: "openExternal"; url: string }
  | { type: "peer.probe"; requestId: string; target?: "browser" }
  | { type: "terminal.show"; terminalId: string }
  | { type: "output.open"; id: string; command: string; output: string }
  | { type: "selection.dismiss"; key: string }
  | {
      type: "editor.open";
      id: string;
      title: string;
      titleMode: "static" | "cron" | "quick";
      locale: "en" | "zh";
      value: string;
      theme: "dark" | "light";
    }
  | { type: "editor.close"; id: string; mode: "save" | "discard" }
  | { type: "detach.toggle" };

type EditorPayload = {
  id: string;
  title: string;
  titleBaseline: string;
  titleMode: "static" | "cron" | "quick";
  locale: "en" | "zh";
  draft: string;
  baseline: string;
  savedAt: number;
  updatedAt: number;
  theme: "dark" | "light";
};

type ActiveEditor = EditorPayload & {
  panel: vscode.WebviewPanel;
  explicitClose: boolean;
};

type EditorWebviewMessage = {
  type?: string;
  id?: string;
  draft?: string;
  title?: string;
  url?: string;
};

function editorWindowTitle(mode: "static" | "cron" | "quick", title: string): string {
  const trimmed = title.trim();
  if (!trimmed) return "OpenSider";
  return mode === "quick" ? `#${trimmed}` : trimmed;
}

const VIEW_ID = "opensider-vscode.chat";

function homeDir(): string {
  return path.join(homedir(), ".opensider-vscode");
}

/**
 * The dropped folder's name as one safe path segment, or "" when it cannot be used.
 * Mirrors the browser host (`internal/workspace`): reject separators and dot segments
 * outright — we only ever send a plain folder name, so anything else is not ours.
 */
function safeUploadSegment(value: string): string {
  const part = value.trim();
  if (!part || part === "." || part === "..") return "";
  if (/[\\/:*?"<>|\0]/.test(part) || path.isAbsolute(part)) return "";
  return part;
}

/**
 * The file's path inside a dropped folder (`src/a.ts` stays `src/a.ts`), or "" when any
 * segment is empty / dot / escaping / absolute — those never come from our own walk.
 */
function safeUploadRel(value: string): string {
  const parts = value.replace(/\\/g, "/").split("/").filter((part) => part && part !== ".");
  if (parts.length === 0) return "";
  if (parts.some((part) => part === ".." || part.includes("\0") || /[:*?"<>|]/.test(part))) return "";
  return path.join(...parts);
}

function panelHtml(webview: vscode.Webview, extensionPath: string, version: string, detached = false): string {
  const dist = path.join(extensionPath, "dist", "panel");
  let html = readFileSync(path.join(dist, "index.html"), "utf8");
  const nonce = Math.random().toString(36).slice(2);
  // The panel's localStorage cache is shared by every window of this extension, so it
  // has to be scoped to the workspace before the first read. Posting the identity would
  // arrive a frame or two late and the panel would briefly read another project's
  // chats, so it is baked into the document instead.
  const boot = JSON.stringify(workspaceIdentity()).replace(/</g, "\\u003c");
  const extensionVersion = JSON.stringify(version).replace(/</g, "\\u003c");
  // VS Code's display language (defaults to the OS language). The panel uses it as the
  // first-run default, so a Chinese VS Code opens in 简体中文 instead of always English.
  const language = JSON.stringify(vscode.env.language).replace(/</g, "\\u003c");
  html = html.replace(/(src|href)="([^"]+)"/g, (full, attr: string, url: string) => {
    if (/^(https?:|data:)/.test(url)) return full;
    const file = path.join(dist, url.replace(/^\.\//, ""));
    return `${attr}="${webview.asWebviewUri(vscode.Uri.file(file))}"`;
  });
  const csp = [
    "default-src 'none'",
    `img-src ${webview.cspSource} data: blob: https:`,
    `style-src ${webview.cspSource} 'unsafe-inline' https://fonts.googleapis.com`,
    `font-src ${webview.cspSource} https://fonts.gstatic.com`,
    `script-src 'nonce-${nonce}'`,
  ].join("; ");
  html = html.replace(/<script\b/g, `<script nonce="${nonce}"`);
  return html.replace(
    "</head>",
    `<meta http-equiv="Content-Security-Policy" content="${csp}">\n` +
      `<script nonce="${nonce}">window.__opensiderWorkspace=${boot};window.__opensiderExtensionVersion=${extensionVersion};window.__opensiderLanguage=${language};window.__opensiderDetached=${detached ? "true" : "false"};</script>\n</head>`,
  );
}

function editorHtml(webview: vscode.Webview, extensionPath: string, payload: EditorPayload): string {
  const dist = path.join(extensionPath, "dist", "editor");
  let html = readFileSync(path.join(dist, "index.html"), "utf8");
  const nonce = Math.random().toString(36).slice(2);
  html = html.replace(/(src|href)="([^"]+)"/g, (full, attr: string, url: string) => {
    if (/^(https?:|data:)/.test(url)) return full;
    const file = path.join(dist, url.replace(/^\.\//, ""));
    return `${attr}="${webview.asWebviewUri(vscode.Uri.file(file))}"`;
  });
  const csp = [
    "default-src 'none'",
    `img-src ${webview.cspSource} data: blob: https:`,
    `style-src ${webview.cspSource} 'unsafe-inline' https://fonts.googleapis.com`,
    `font-src ${webview.cspSource} https://fonts.gstatic.com`,
    `script-src 'nonce-${nonce}'`,
  ].join("; ");
  html = html.replace(/<script\b/g, `<script nonce="${nonce}"`);
  const state = JSON.stringify(payload).replace(/</g, "\\u003c");
  const language = JSON.stringify(vscode.env.language).replace(/</g, "\\u003c");
  return html.replace(
    "</head>",
    `<meta http-equiv="Content-Security-Policy" content="${csp}">\n` +
      `<script nonce="${nonce}">window.__opensiderEditor=${state};window.__opensiderLanguage=${language};</script>\n</head>`,
  );
}

function prepareStableHost(extensionPath: string): string {
  const bundled = hostBinary(extensionPath);
  const override = process.env.OPENSIDER_VSCODE_HOST;
  if (override && existsSync(override)) return override;
  const name = process.platform === "win32" ? "opensider-vscode-host.exe" : "opensider-vscode-host";
  const targetDir = path.join(homeDir(), "runtime", "bin");
  const target = path.join(targetDir, name);
  try {
    mkdirSync(targetDir, { recursive: true });
    let needsCopy = true;
    try {
      const source = statSync(bundled);
      const current = statSync(target);
      needsCopy = source.size !== current.size || source.mtimeMs > current.mtimeMs;
    } catch {
      needsCopy = true;
    }
    if (needsCopy) {
      const temp = `${target}.tmp-${process.pid}`;
      copyFileSync(bundled, temp);
      try {
        chmodSync(temp, 0o755);
      } catch {
        // Windows does not use POSIX mode bits.
      }
      try {
        renameSync(temp, target);
      } catch (error) {
        try {
          unlinkSync(temp);
        } catch {
          // ignore cleanup failure
        }
        throw error;
      }
    }
  } catch (error) {
    console.warn("opensider-vscode: could not prepare stable host binary", error);
  }
  return existsSync(target) ? target : bundled;
}

type TurnReplayBuffer = {
  sessionId: string;
  localSessionId?: string;
  providerId?: string;
  prompt?: TurnReplayPrompt;
  modelId?: string;
  updates: Array<{ type: "update"; update: Record<string, unknown>; sessionId?: string }>;
  messages: HostMessage[];
  bytes: number;
  running: boolean;
  startedAt: number;
  durationMs?: number;
  cleanupTimer?: ReturnType<typeof setTimeout>;
};

type FeishuReplayBuffer = {
  revision?: number;
  sessionId: string;
  running: boolean;
  startedAt: number;
  durationMs?: number;
  updates: FeishuReplayUpdate[];
  messages: ConnectorJournalEvent[];
  bytes: number;
  cleanupTimer?: ReturnType<typeof setTimeout>;
};

const REPLAY_MAX_BYTES = 4 * 1024 * 1024;
const REPLAY_GRACE_MS = 10_000;

class ChatViewProvider implements vscode.WebviewViewProvider {
  private view: vscode.WebviewView | undefined;
  private panel: vscode.WebviewPanel | undefined;
  private viewReady = false;
  private panelReady = false;
  private hydrated = false;
  private disposing = false;
  private host = new HostProcess({
    onMessage: (message) => this.onHostMessage(message),
    onExit: (error) => {
      const lostTurns = [...this.turnReplays.values()].filter((buffer) => buffer.running).map((buffer) => buffer.sessionId);
      this.clearReplays();
      for (const sessionId of lostTurns) {
        this.post({
          type: "host",
          message: { type: "turn.end", sessionId, stopReason: "error", error },
        });
      }
      this.post({ type: "host", message: { type: "status", state: "error", error } });
    },
  });
  private turnReplays = new Map<string, TurnReplayBuffer>();
  private feishuReplays = new Map<string, FeishuReplayBuffer>();
  private dismissedKey = "";
  /**
   * Last active-file report actually sent. Cursor movement fires constantly, and most
   * of those events resolve to a report the panel already has.
   */
  private lastActiveFile: ActiveFile | null = null;
  /**
   * 250ms is short enough that the indicator tracks a tab switch without feeling laggy,
   * and long enough that holding an arrow key costs four pushes a second rather than
   * one per repeat.
   */
  private readonly activeFilePush = new Throttle(250, () => this.pushActiveFile());
  private pendingPin: CodeAttachment | undefined;
  private started = false;
  private readonly outputs = new OutputDocuments();
  private readonly diffs = new DiffDocuments();
  private readonly terminals = new TerminalRegistry((state) =>
    this.post({ type: "terminal.state", state }),
  );
  private queue: unknown[] = [];
  private activeEditor: ActiveEditor | undefined;

  constructor(
    private readonly context: vscode.ExtensionContext,
    private readonly hostPath: string,
  ) {}

  private hasReadyWebview(): boolean {
    return (Boolean(this.view) && this.viewReady) || (Boolean(this.panel) && this.panelReady);
  }

  private scheduleTurnCleanup(buffer: TurnReplayBuffer): void {
    if (buffer.cleanupTimer) clearTimeout(buffer.cleanupTimer);
    buffer.cleanupTimer = setTimeout(() => {
      buffer.cleanupTimer = undefined;
      this.turnReplays.delete(buffer.sessionId);
    }, REPLAY_GRACE_MS);
  }

  private scheduleFeishuCleanup(buffer: FeishuReplayBuffer): void {
    if (buffer.cleanupTimer) clearTimeout(buffer.cleanupTimer);
    buffer.cleanupTimer = setTimeout(() => {
      buffer.cleanupTimer = undefined;
      this.feishuReplays.delete(buffer.sessionId);
    }, REPLAY_GRACE_MS);
  }

  private clearReplays(): void {
    for (const buffer of this.turnReplays.values()) {
      if (buffer.cleanupTimer) clearTimeout(buffer.cleanupTimer);
    }
    for (const buffer of this.feishuReplays.values()) {
      if (buffer.cleanupTimer) clearTimeout(buffer.cleanupTimer);
    }
    this.turnReplays.clear();
    this.feishuReplays.clear();
  }

  private recordOutboundPrompt(message: HostMessage): void {
    const sessionId = typeof message.sessionId === "string" ? message.sessionId : "";
    if (!sessionId || message.steer === true) return;
    const previous = this.turnReplays.get(sessionId);
    if (previous?.cleanupTimer) clearTimeout(previous.cleanupTimer);
    const prompt: TurnReplayPrompt | undefined =
      typeof message.messageId === "string" || message.userText !== undefined
        ? {
            messageId: typeof message.messageId === "string" ? message.messageId : undefined,
            text: typeof message.userText === "string" ? message.userText : undefined,
            attachments: Array.isArray(message.userAttachments)
              ? (message.userAttachments as TurnReplayPrompt["attachments"])
              : undefined,
          }
        : undefined;
    this.turnReplays.set(sessionId, {
      sessionId,
      localSessionId: typeof message.localSessionId === "string" ? message.localSessionId : undefined,
      providerId: typeof message.providerId === "string" ? message.providerId : undefined,
      prompt,
      modelId: typeof message.modelId === "string" ? message.modelId : undefined,
      updates: [],
      messages: [],
      bytes: 0,
      running: true,
      startedAt: Date.now(),
    });
  }

  private onHostMessage(message: HostMessage): void {
    this.recordHostMessage(message);
    this.post({ type: "host", message });
  }

  private recordHostMessage(message: HostMessage): void {
    const sessionId = typeof message.sessionId === "string" ? message.sessionId : "";
    if (message.type === "update" && sessionId) {
      const buffer = this.turnReplays.get(sessionId);
      if (!buffer || buffer.bytes >= REPLAY_MAX_BYTES) return;
      const update = (message.update && typeof message.update === "object"
        ? message.update
        : {}) as Record<string, unknown>;
      buffer.updates.push({ type: "update", update, sessionId });
      buffer.bytes += JSON.stringify(update).length;
      return;
    }
    if (message.type === "turn.end" && sessionId) {
      const buffer = this.turnReplays.get(sessionId);
      if (buffer?.running && message.interrupted !== true) {
        buffer.running = false;
        buffer.durationMs = Math.max(0, Date.now() - buffer.startedAt);
        if (this.hasReadyWebview()) this.scheduleTurnCleanup(buffer);
      }
      return;
    }
    if (message.type === "connectors.daemonEvent") {
      this.recordFeishuEvent(message.event, message.payload);
    }
  }

  private recordFeishuEvent(event: unknown, payload: unknown): void {
    if (typeof event !== "string") return;
    const data = payload && typeof payload === "object" ? (payload as Record<string, unknown>) : {};
    const sessionId = typeof data.sessionId === "string" ? data.sessionId : "";
    if (!sessionId) return;
  if (event === "feishu.historyReset") {
    const previous=this.feishuReplays.get(sessionId);
    if (previous?.cleanupTimer) clearTimeout(previous.cleanupTimer);
    this.feishuReplays.delete(sessionId);
    return;
  }
    if (event === "feishu.busy") {
      if (data.busy === true) {
        const previous = this.feishuReplays.get(sessionId);
        if (previous?.cleanupTimer) clearTimeout(previous.cleanupTimer);
        this.feishuReplays.set(sessionId, {
          sessionId,
          running: true,
          startedAt: Date.now(),
          revision: typeof data.revision === "number" ? data.revision : 0,
          updates: [],
          messages: [],
          bytes: 0,
        });
        return;
      }
      const buffer = this.feishuReplays.get(sessionId);
      if (buffer?.running) {
        buffer.running = false;
        buffer.durationMs = Math.max(0, Date.now() - buffer.startedAt);
        if (this.hasReadyWebview()) this.scheduleFeishuCleanup(buffer);
      }
      return;
    }
    const buffer = this.feishuReplays.get(sessionId);
    if (!buffer || buffer.bytes >= REPLAY_MAX_BYTES) return;
    if (event === "feishu.update") {
      const update = data.update;
      if (!update || typeof update !== "object") return;
      const item: FeishuReplayUpdate = {
        assistantId: typeof data.assistantMessageId === "string" ? data.assistantMessageId : undefined,
        modelId: typeof data.modelId === "string" ? data.modelId : undefined,
        update: update as Record<string, unknown>,
      };
      buffer.updates.push(item);
      buffer.bytes += JSON.stringify(update).length;
      return;
    }
    if (event === "feishu.message") {
      const raw = data.message && typeof data.message === "object" ? (data.message as Record<string, unknown>) : undefined;
      if (!raw) return;
      const journal: ConnectorJournalEvent = {
        type: "message",
        id: typeof raw.id === "string" ? raw.id : undefined,
        role: raw.role === "assistant" ? "assistant" : "user",
        text: typeof raw.text === "string" ? raw.text : undefined,
        attachments: Array.isArray(raw.attachments)
          ? (raw.attachments as ConnectorJournalEvent["attachments"])
          : undefined,
        sender: typeof raw.sender === "string" ? raw.sender : undefined,
        source: typeof raw.source === "string" ? raw.source : undefined,
        createdAt: typeof raw.createdAt === "string" ? raw.createdAt : undefined,
      };
      buffer.messages.push(journal);
      buffer.bytes += JSON.stringify(journal).length;
    }
  }

  private sendToSource(source: "view" | "panel", message: unknown): void {
    const webview = source === "panel" ? this.panel?.webview : this.view?.webview;
    if (!webview) return;
    void webview.postMessage(message).then(undefined, (error: unknown) => {
      console.warn("opensider: webview postMessage failed", error);
    });
  }

  private replayActive(source: "view" | "panel"): void {
    for (const [sessionId, buffer] of this.turnReplays) {
      this.sendToSource(source, {
        type: "host",
        message: {
          type: "turn.replay",
          sessionId,
          updates: buffer.updates,
          ...(buffer.messages.length > 0 ? { messages: buffer.messages } : {}),
          snapshot: {
            localSessionId: buffer.localSessionId,
            providerId: buffer.providerId,
            running: buffer.running,
            startedAt: buffer.startedAt,
            durationMs: buffer.durationMs,
            modelId: buffer.modelId,
            prompt: buffer.prompt,
          },
        },
      });
      if (!buffer.running) this.scheduleTurnCleanup(buffer);
    }
    for (const [sessionId, buffer] of this.feishuReplays) {
      this.sendToSource(source, {
        type: "host",
        message: {
          type: "connectors.feishuReplay",
      revision: buffer.revision,
          sessionId,
          running: buffer.running,
          startedAt: buffer.startedAt,
          durationMs: buffer.durationMs,
          updates: buffer.updates,
          ...(buffer.messages.length > 0 ? { messages: buffer.messages } : {}),
        },
      });
      if (!buffer.running) this.scheduleFeishuCleanup(buffer);
    }
    this.sendToSource(source, { type: "host", message: { type: "replay.done" } });
  }

  resolveWebviewView(view: vscode.WebviewView): void {
    this.view = view;
    this.viewReady = false;
    view.webview.options = {
      enableScripts: true,
      localResourceRoots: [vscode.Uri.joinPath(this.context.extensionUri, "dist")],
    };
    view.webview.html = panelHtml(
      view.webview,
      this.context.extensionPath,
      String(this.context.extension.packageJSON.version ?? ""),
      Boolean(this.panel),
    );
    view.webview.onDidReceiveMessage((message: WebviewMessage) => this.onWebview(message, "view"));
    view.onDidChangeVisibility(() => {
      if (view.visible) this.refreshAgents();
    });
    view.onDidDispose(() => {
      if (this.view === view) {
        this.view = undefined;
        this.viewReady = false;
      }
    });
    this.ensureHost();
  }

  focus(): void {
    if (this.panel) {
      this.panel.reveal(vscode.ViewColumn.Active);
      return;
    }
    // 视图挂在辅助侧栏（右侧）。它默认是收起的，所以先展开再聚焦，
    // 否则命令打在一个隐藏容器上，用户点了看不到任何反应。
    void vscode.commands.executeCommand("workbench.action.focusAuxiliaryBar").then(
      () => vscode.commands.executeCommand(`${VIEW_ID}.focus`),
      () => vscode.commands.executeCommand(`${VIEW_ID}.focus`),
    );
  }

  pinSelection(): void {
    const attachment = readSelection();
    if (!attachment) return;
    attachment.pinned = true;
    attachment.id = `${selectionKey(attachment)}:${Date.now()}`;
    if (!this.view && !this.panel) {
      this.pendingPin = attachment;
      this.focus();
      return;
    }
    this.post({ type: "pin", attachment });
    this.focus();
  }

  private toggleDetached(): void {
    if (this.panel) {
      this.panel.dispose();
      return;
    }
    const panel = vscode.window.createWebviewPanel(
      "opensider.chatDetached",
      "OpenSider",
      vscode.ViewColumn.Active,
      {
        enableScripts: true,
        retainContextWhenHidden: true,
        localResourceRoots: [vscode.Uri.joinPath(this.context.extensionUri, "dist")],
      },
    );
    this.panel = panel;
    this.panelReady = false;
    panel.webview.html = panelHtml(
      panel.webview,
      this.context.extensionPath,
      String(this.context.extension.packageJSON.version ?? ""),
      true,
    );
    panel.webview.onDidReceiveMessage((message: WebviewMessage) => this.onWebview(message, "panel"));
    panel.onDidChangeViewState((event) => {
      if (event.webviewPanel.visible) this.refreshAgents();
    });
    panel.onDidDispose(() => this.onDetachedPanelDisposed(panel));
    this.postDetachState();
  }

  private postDetachState(): void {
    this.post({ type: "detach.state", detached: Boolean(this.panel) });
  }

  private onDetachedPanelDisposed(panel: vscode.WebviewPanel): void {
    if (this.panel !== panel) return;
    this.panel = undefined;
    this.panelReady = false;
    this.postDetachState();
    if (!this.disposing) this.focus();
  }

  private refreshAgents(): void {
    if (!this.started) return;
    this.host.send({ type: "agents.detect" });
  }

  private ensureHost(): void {
    if (this.started) {
      this.pushWorkspace();
      this.pushWindow();
      this.pushSelection();
      return;
    }
    this.started = true;
    this.host.start(this.hostPath);
    this.pushWorkspace();
    this.pushWindow();
    this.host.send({ type: "hello" });
    this.host.send({ type: "agents.detect" });
  }

  private onWebview(message: WebviewMessage, source: "view" | "panel"): void {
    if (message.type === "detach.toggle") {
      this.toggleDetached();
      return;
    }
    if (message.type === "ready") {
      if (source === "view") this.viewReady = true;
      else this.panelReady = true;
      const firstReady = !this.hydrated;
      this.hydrated = true;
      const queued = this.queue;
      this.queue = [];
      for (const item of queued) this.postToWebview(item);
      this.postDetachState();
      this.pushWorkspace();
      this.pushWindow();
      this.pushSelection();
      this.pushTabs();
      this.lastActiveFile = null;
      this.pushActiveFile();
      if (this.pendingPin) {
        this.post({ type: "pin", attachment: this.pendingPin });
        this.pendingPin = undefined;
      }
      if (!firstReady) {
        this.host.send({ type: "hello" });
        this.refreshAgents();
      }
      this.replayActive(source);
      return;
    }
    if (message.type === "editor.open") {
      this.openEditor(message);
      return;
    }
    if (message.type === "editor.close") {
      this.closeEditor(message.id);
      return;
    }
    if (message.type === "host") {
      if (this.handleTerminal(message.message)) return;
      if (this.handleLocal(message.message)) return;
      // The panel cannot see the window id. Stamp it here, at send time, so the
      // prompt names the window that is actually hosting this chat.
      if (message.message.type === "prompt") {
        message.message = { ...message.message, currentWindow: readEditorWindow(this.context.logUri) };
        this.recordOutboundPrompt(message.message);
      }
      this.host.send(message.message);
      return;
    }
    if (message.type === "terminal.show") {
      // No VS Code terminal for this command (the agent ran it itself): the card falls
      // back to the read-only document, so say so rather than silently doing nothing.
      if (!this.terminals.show(message.terminalId)) {
        this.post({ type: "terminal.missing", terminalId: message.terminalId });
      }
      return;
    }
    if (message.type === "output.open") {
      void this.outputs.open(message.id, message.command, message.output);
      return;
    }
    if (message.type === "peer.probe") {
      const requestId = message.requestId;
      void Promise.resolve()
        .then(() => browserExtensionInstalled())
        .then(
          (installed) => this.post({ type: "peer.probed", requestId, installed }),
          () => this.post({ type: "peer.probed", requestId, installed: false }),
        );
      return;
    }
    if (message.type === "openExternal") {
      // A link that looks like a workspace file opens in the editor; anything else is external.
      const target = resolveWorkspaceFile(message.url);
      if (target) {
        void openWorkspaceFile(target);
        return;
      }
      void vscode.env.openExternal(vscode.Uri.parse(message.url));
      return;
    }
    if (message.type === "selection.dismiss") {
      this.dismissedKey = message.key;
      return;
    }
    if (message.type === "openDiff") {
      void this.diffs.open({
        path: message.path,
        change: message.change,
        oldText: message.oldText,
        newText: message.newText,
      });
      return;
    }
    if (message.type === "open") {
      const target = resolveWorkspaceFile(message.path);
      void openWorkspaceFile(
        target ?? {
          uri: vscode.Uri.file(message.path),
          startLine: message.startLine,
          endLine: message.endLine,
        },
      );
    }
  }

  private openEditor(message: Extract<WebviewMessage, { type: "editor.open" }>): void {
    if (this.activeEditor) {
      const previous = this.activeEditor;
      this.activeEditor = undefined;
      previous.explicitClose = true;
      previous.panel.dispose();
    }
    const now = Date.now();
    const payload: EditorPayload = {
      id: message.id,
      title: message.title,
      titleBaseline: message.title,
      titleMode: message.titleMode,
      locale: message.locale,
      draft: message.value,
      baseline: message.value,
      savedAt: 0,
      updatedAt: now,
      theme: message.theme,
    };
    const panel = vscode.window.createWebviewPanel(
      "opensider.markdownEditor",
      editorWindowTitle(message.titleMode, message.title),
      vscode.ViewColumn.Beside,
      {
        enableScripts: true,
        localResourceRoots: [vscode.Uri.joinPath(this.context.extensionUri, "dist")],
      },
    );
    panel.webview.html = editorHtml(panel.webview, this.context.extensionPath, payload);
    this.activeEditor = { ...payload, panel, explicitClose: false };
    panel.webview.onDidReceiveMessage((editorMessage: EditorWebviewMessage) =>
      this.onEditorWebview(editorMessage, panel),
    );
    panel.onDidDispose(() => this.onEditorDisposed(panel));
  }

  private editorPayload(active: ActiveEditor): EditorPayload {
    return {
      id: active.id,
      title: active.title,
      titleBaseline: active.titleBaseline,
      titleMode: active.titleMode,
      locale: active.locale,
      draft: active.draft,
      baseline: active.baseline,
      savedAt: active.savedAt,
      updatedAt: active.updatedAt,
      theme: active.theme,
    };
  }

  private onEditorWebview(message: EditorWebviewMessage, panel: vscode.WebviewPanel): void {
    const active = this.activeEditor;
    if (!active || active.panel !== panel) return;
    if (!message) return;
    if (message.type === "openExternal" && typeof message.url === "string") {
      const target = resolveWorkspaceFile(message.url);
      if (target) void openWorkspaceFile(target);
      else void vscode.env.openExternal(vscode.Uri.parse(message.url));
      return;
    }
    if (message.id !== active.id) return;
    if (message.type === "editor.update") {
      let changed = false;
      if (typeof message.draft === "string") {
        active.draft = message.draft;
        changed = true;
      }
      if (typeof message.title === "string") {
        active.title = message.title;
        panel.title = editorWindowTitle(active.titleMode, active.title);
        changed = true;
      }
      if (!changed) return;
      active.updatedAt = Date.now();
      this.post({ type: "editor.state", ...this.editorPayload(active) });
      return;
    }
    if (message.type === "editor.save" && typeof message.draft === "string") {
      const now = Date.now();
      active.draft = message.draft;
      active.baseline = message.draft;
      if (typeof message.title === "string") {
        active.title = message.title;
        active.titleBaseline = message.title;
        panel.title = editorWindowTitle(active.titleMode, active.title);
      }
      active.savedAt = now;
      active.updatedAt = now;
      void panel.webview
        .postMessage({
          type: "editor.saved",
          id: active.id,
          baseline: active.baseline,
          title: active.title,
          titleBaseline: active.titleBaseline,
          savedAt: active.savedAt,
        })
        .then(undefined, () => undefined);
      this.post({ type: "editor.state", ...this.editorPayload(active) });
    }
  }

  private onEditorDisposed(panel: vscode.WebviewPanel): void {
    const active = this.activeEditor;
    if (!active || active.panel !== panel) return;
    this.activeEditor = undefined;
    if (active.explicitClose) return;
    this.post({ type: "editor.disposed", ...this.editorPayload(active) });
  }

  private closeEditor(id: string): void {
    const active = this.activeEditor;
    if (!active || active.id !== id) return;
    active.explicitClose = true;
    this.activeEditor = undefined;
    active.panel.dispose();
  }

  /**
   * `terminal/*` forwarded by the Go host. The reply carries the same id back so the host
   * can answer the agent.
   */
  private handleTerminal(message: HostMessage): boolean {
    if (String(message.type ?? "") !== "terminal") return false;
    const id = message.id;
    const method = String(message.method ?? "");
    const params = (message.params as Record<string, unknown>) ?? {};
    void this.terminals
      .handle(method, params)
      .then((result) => this.host.send({ type: "terminal.reply", id, result }))
      .catch((error: unknown) =>
        this.host.send({
          type: "terminal.reply",
          id,
          error: error instanceof Error ? error.message : String(error),
        }),
      );
    return true;
  }

  private handleLocal(message: HostMessage): boolean {
    const type = String(message.type ?? "");
    const requestId = typeof message.requestId === "string" ? message.requestId : "";
    if (type === "fs.pick") {
      void this.pickFiles(requestId, typeof message.mode === "string" ? message.mode : "mixed");
      return true;
    }
    if (type === "fs.attachPaths") {
      const paths = Array.isArray(message.paths)
        ? message.paths.filter((entry): entry is string => typeof entry === "string" && entry.length > 0)
        : [];
      void this.attachPaths(requestId, paths);
      return true;
    }
    if (type === "fs.preview") {
      void this.previewFile(requestId, typeof message.path === "string" ? message.path : "");
      return true;
    }
    if (type === "fs.save" || type === "fs.upload") {
      void this.saveUpload(type, message);
      return true;
    }
    return false;
  }

  private async pickFiles(requestId: string, mode: string): Promise<void> {
    const uris = await vscode.window.showOpenDialog({
      canSelectFiles: mode !== "folders",
      canSelectFolders: mode !== "files",
      canSelectMany: true,
      openLabel: "Attach",
    });
    if (!uris) {
      this.post({ type: "host", message: { type: "fs.picked", requestId, items: [], cancelled: true } });
      return;
    }
    const items = await Promise.all(uris.map(async (uri) => this.attachmentForPath(uri.fsPath)));
    this.post({
      type: "host",
      message: { type: "fs.picked", requestId, items: items.filter((item) => item !== null) },
    });
  }

  /**
   * Explorer / editor URI drops: the webview already has real paths, so just classify them
   * (file / folder / image) and hand chips back. No copy, no focus change.
   */
  private async attachPaths(requestId: string, paths: string[]): Promise<void> {
    const items = await Promise.all(paths.map((file) => this.attachmentForPath(file)));
    this.post({
      type: "host",
      message: { type: "fs.picked", requestId, items: items.filter((item) => item !== null) },
    });
  }

  private async attachmentForPath(
    file: string,
  ): Promise<{ path: string; name: string; kind: "image" | "file" | "folder"; relativePath: string } | null> {
    try {
      const info = await stat(file);
      const name = path.basename(file);
      // Same as editor tabs / active file: absolute when the path is outside the workspace.
      const relativePath = vscode.workspace.asRelativePath(file, false);
      if (info.isDirectory()) return { path: file, name, kind: "folder", relativePath };
      const kind = /\.(png|jpe?g|gif|webp|bmp|svg)$/i.test(name) ? "image" : "file";
      return { path: file, name, kind, relativePath };
    } catch {
      return null;
    }
  }

  private async previewFile(requestId: string, file: string): Promise<void> {
    try {
      const bytes = await readFile(file);
      const lower = file.toLowerCase();
      const mime = lower.endsWith(".png")
        ? "image/png"
        : lower.endsWith(".gif")
          ? "image/gif"
          : lower.endsWith(".webp")
            ? "image/webp"
            : lower.endsWith(".svg")
              ? "image/svg+xml"
              : lower.endsWith(".bmp")
                ? "image/bmp"
                : lower.endsWith(".avif")
                  ? "image/avif"
                  : lower.endsWith(".ico")
                    ? "image/x-icon"
                    : "image/jpeg";
      this.post({
        type: "host",
        message: {
          type: "fs.previewed",
          requestId,
          mime,
          size: bytes.length,
          index: 0,
          total: 1,
          data: bytes.toString("base64"),
        },
      });
    } catch (error) {
      this.post({
        type: "host",
        message: { type: "fs.previewed", requestId, error: error instanceof Error ? error.message : String(error) },
      });
    }
  }

  private async saveUpload(type: "fs.save" | "fs.upload", message: HostMessage): Promise<void> {
    const requestId = typeof message.requestId === "string" ? message.requestId : "";
    const reply = type === "fs.save" ? "fs.saved" : "fs.uploaded";
    try {
      const uploadsDir = path.join(homeDir(), "uploads");
      await mkdir(uploadsDir, { recursive: true });
      const payload = typeof message.imageBase64 === "string" ? message.imageBase64 : String(message.base64 ?? "");
      const raw = typeof message.name === "string" && message.name ? message.name : `paste-${Date.now()}.png`;
      // A dropped folder keeps its shape (`uploads/<folder>/<relative>`): the Agent reads
      // the copy, and the side panel attaches the folder itself — not every file inside
      // (see App.tsx onUploadFiles). Pasted images / single files keep the flat name.
      const folder = type === "fs.upload" && typeof message.dir === "string" ? safeUploadSegment(message.dir) : "";
      const relative = folder ? safeUploadRel(raw) : "";
      let target: string;
      if (folder && relative) {
        target = path.join(uploadsDir, folder, relative);
        await mkdir(path.dirname(target), { recursive: true });
        if (existsSync(target)) {
          const ext = path.extname(target);
          target = `${target.slice(0, target.length - ext.length)}-${Date.now()}${ext}`;
        }
      } else {
        target = path.join(uploadsDir, `${Date.now()}-${path.basename(raw)}`);
      }
      await writeFile(target, Buffer.from(payload, "base64"));
      const name = path.basename(target);
      const kind = /\.(png|jpe?g|gif|webp|bmp|svg)$/i.test(name) ? "image" : "file";
      const items: { path: string; name: string; kind: string }[] = [];
      // 文件夹项每次都带：目录已存在时（再次拖同一个文件夹）侧栏仍要靠它挂上文件夹本身。
      if (folder && relative) {
        items.push({ path: path.join(uploadsDir, folder), name: folder, kind: "folder" });
      }
      items.push({ path: target, name, kind });
      this.post({ type: "host", message: { type: reply, requestId, items } });
    } catch (error) {
      this.post({
        type: "host",
        message: { type: reply, requestId, items: [], error: error instanceof Error ? error.message : String(error) },
      });
    }
  }

  private pushWindow(): void {
    this.host.send({ type: "window.set", window: readEditorWindow(this.context.logUri) });
  }

  private pushWorkspace(): void {
    const cwd = workspaceCwd();
    const identity = workspaceIdentity();
    // `cwd` is where the agent runs; `key` is what state is filed under. They differ in
    // a multi-root workspace, where cwd follows the active editor.
    if (cwd) this.host.send({ type: "workspace.set", cwd, key: identity.key, name: identity.name });
    const name = identity.name || (cwd ? (cwd.split(/[\\/]/).filter(Boolean).pop() ?? cwd) : "");
    this.post({
      type: "workspace",
      cwd: cwd ?? "",
      name,
      key: identity.key,
      statePath: workspaceStatePath(identity.key, identity.name || name),
    });
  }

  private pushSelection(): void {
    const attachment = readSelection();
    if (!attachment) {
      this.post({ type: "selection", attachment: null });
      return;
    }
    if (selectionKey(attachment) === this.dismissedKey) return;
    this.dismissedKey = "";
    this.post({ type: "selection", attachment });
  }

  private pushTabs(): void {
    this.post({ type: "tabs", tabs: openEditorTabs() });
  }

  private pushActiveFile(): void {
    const file = readActiveFile() ?? null;
    if (sameActiveFile(file, this.lastActiveFile)) return;
    this.lastActiveFile = file;
    this.post({ type: "editor.active", file });
  }

  noteActiveFile(): void {
    if (!this.view && !this.panel) return;
    this.activeFilePush.schedule();
  }

  noteSelection(): void {
    if (!this.view && !this.panel) return;
    this.pushSelection();
  }

  noteWorkspace(): void {
    if (!this.view && !this.panel) return;
    this.pushWorkspace();
  }

  noteWindow(): void {
    this.pushWindow();
  }

  noteTabs(): void {
    if (!this.view && !this.panel) return;
    this.pushTabs();
  }

  private post(message: unknown): void {
    const hasReadyWebview =
      (Boolean(this.view) && this.viewReady) || (Boolean(this.panel) && this.panelReady);
    if (!hasReadyWebview) {
      if (this.failUnhandledSessionCommand(message)) return;
      this.queue.push(message);
      return;
    }
    this.postToWebview(message);
  }

  /** Refuse panel-dependent session commands immediately when no webview can run them. */
  private failUnhandledSessionCommand(message: unknown): boolean {
    const hostMessage =
      message && typeof message === "object"
        ? (message as { type?: string; message?: { type?: string; id?: string } })
        : undefined;
    if (hostMessage?.type !== "host" || hostMessage.message?.type !== "sessions.command") return false;
    this.host.send({
      type: "sessions.commandResult",
      id: hostMessage.message.id ?? "",
      ok: false,
      error: "OpenSider panel is not open; open the OpenSider panel to use session management commands. config/switch work without the panel.",
    });
    return true;
  }

  /** A disposed/reloading webview rejects the send; that must not become an unhandled rejection. */
  private postToWebview(message: unknown): void {
    const targets: vscode.Webview[] = [];
    const hostMessage =
      message && typeof message === "object"
        ? (message as { type?: string; message?: { type?: string } })
        : undefined;
    if (hostMessage?.type === "host" && hostMessage.message?.type === "sessions.command") {
      // Session commands must run exactly once even when both view and detached panel exist.
      if (this.panel && this.panelReady) targets.push(this.panel.webview);
      else if (this.view && this.viewReady) targets.push(this.view.webview);
      else {
        this.failUnhandledSessionCommand(message);
        return;
      }
    } else {
      if (this.view && this.viewReady) targets.push(this.view.webview);
      if (this.panel && this.panelReady) targets.push(this.panel.webview);
    }
    for (const webview of targets) {
      void webview.postMessage(message).then(undefined, (error: unknown) => {
        console.warn("opensider: webview postMessage failed", error);
      });
    }
  }

  dispose(): void {
    this.disposing = true;
    if (this.panel) {
      const panel = this.panel;
      this.panel = undefined;
      this.panelReady = false;
      panel.dispose();
    }
    if (this.activeEditor) {
      const active = this.activeEditor;
      this.activeEditor = undefined;
      active.explicitClose = true;
      active.panel.dispose();
    }
    this.activeFilePush.dispose();
    this.clearReplays();
    this.host.stop();
    this.terminals.dispose();
    this.outputs.dispose();
  }

  outputProvider(): OutputDocuments {
    return this.outputs;
  }

  diffProvider(): DiffDocuments {
    return this.diffs;
  }
}

/**
 * Copies the bundled setup skill to a stable path under the user's home, so the
 * "no agent found" prompt can point a local agent at a real file instead of a URL.
 */
async function installSkill(context: vscode.ExtensionContext): Promise<void> {
  try {
    const source = path.join(context.extensionPath, "skills", "opensider-vscode");
    const target = path.join(homeDir(), "skills", "opensider-vscode");
    await mkdir(target, { recursive: true });
    for (const name of await readdir(source)) {
      if (!name.endsWith(".md")) continue;
      await copyFile(path.join(source, name), path.join(target, name));
    }
  } catch {
    // The sidebar still shows the prompt; a missing copy only costs the agent one read.
  }
}

export function activate(context: vscode.ExtensionContext): void {
  ensureExplorerDragHitTesting();
  const hostPath = prepareStableHost(context.extensionPath);
  const provider = new ChatViewProvider(context, hostPath);
  void installSkill(context);
  context.subscriptions.push(
    vscode.workspace.registerTextDocumentContentProvider(OUTPUT_SCHEME, provider.outputProvider()),
    vscode.workspace.registerTextDocumentContentProvider(DIFF_SCHEME, provider.diffProvider()),
    provider.diffProvider(),
    vscode.window.registerWebviewViewProvider(VIEW_ID, provider, {
      webviewOptions: { retainContextWhenHidden: true },
    }),
    vscode.commands.registerCommand("opensider-vscode.focus", () => provider.focus()),
    vscode.commands.registerCommand("opensider-vscode.addSelection", () => provider.pinSelection()),
    vscode.window.onDidChangeTextEditorSelection(() => {
      provider.noteSelection();
      provider.noteActiveFile();
    }),
    vscode.window.onDidChangeActiveTextEditor(() => {
      provider.noteSelection();
      provider.noteWorkspace();
      provider.noteTabs();
      provider.noteActiveFile();
    }),
    vscode.window.tabGroups.onDidChangeTabs(() => {
      provider.noteTabs();
      provider.noteActiveFile();
    }),
    // Saving or editing flips the dirty flag, which the indicator shows.
    vscode.workspace.onDidSaveTextDocument(() => provider.noteActiveFile()),
    vscode.workspace.onDidChangeTextDocument(() => provider.noteActiveFile()),
    vscode.workspace.onDidChangeWorkspaceFolders(() => provider.noteWorkspace()),
    vscode.window.onDidChangeWindowState(() => provider.noteWindow()),
    { dispose: () => provider.dispose() },
  );
}

export function deactivate(): void {}
