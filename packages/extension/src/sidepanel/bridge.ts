import type { ActiveFile, EditorTab, ExtToHost, HostToExt, TerminalState } from "@shared";
import { StateChunkSink, splitStateText } from "../state-transfer";

type Listener = (msg: HostToExt) => void;

type VsCodeApi = {
  postMessage(message: unknown): void;
};

const vscodeApi: VsCodeApi = acquireVsCodeApi();
const listeners = new Set<Listener>();
/** 宿主把超过单帧上限的 ui.state 分片发过来；这里拼回整条再交给面板。 */
const uiStateSink = new StateChunkSink();

export function postExtension(message: unknown): void {
  try {
    vscodeApi.postMessage(message);
  } catch (error) {
    // 一条消息发不出去（例如超大状态）不能把异常抛回 React 事件处理链；侧栏要继续可用，
    // 下一条消息仍然能走。浏览器端端口版曾因为发送失败留下重复通道，这里至少不雪崩。
    console.warn("opensider: webview postMessage failed", error);
  }
}

(globalThis as { __opensiderPost?: (message: unknown) => void }).__opensiderPost = postExtension;

export type EditorSelection = {
  id: string;
  path: string;
  relativePath: string;
  languageId: string;
  startLine: number;
  endLine: number;
  text: string;
  pinned?: boolean;
};

/** Editor-side pushes the sidebar listens to as DOM events, so no prop drilling is needed. */
export const SELECTION_EVENT = "opensider-selection";
export const PIN_EVENT = "opensider-pin";
export const TABS_EVENT = "opensider-tabs";
export const WORKSPACE_EVENT = "opensider-workspace";
export const TERMINAL_EVENT = "opensider-terminal";
export const ACTIVE_FILE_EVENT = "opensider-active-file";
export const DETACH_EVENT = "opensider-detach";

let latestTabs: EditorTab[] = [];
export function currentEditorTabs(): EditorTab[] {
  return latestTabs;
}

function emit(msg: HostToExt): void {
  for (const listener of listeners) listener(msg);
}

window.addEventListener("message", (event: MessageEvent) => {
  const data = event.data as
    | {
        type?: string;
        message?: HostToExt;
        attachment?: EditorSelection | null;
        tabs?: EditorTab[];
        file?: ActiveFile | null;
        state?: TerminalState;
        cwd?: string;
        name?: string;
        statePath?: string;
        detached?: boolean;
      }
    | undefined;
  if (!data) return;
  if (data.type === "host" && data.message) {
    const message = data.message;
    if (message.type === "ui.state" && "total" in message) {
      if (typeof message.index !== "number" || typeof message.total !== "number" || typeof message.data !== "string") return;
      const joined = uiStateSink.push(message.index, message.total, message.data);
      if (joined === undefined) return;
      try {
        emit({ type: "ui.state", state: JSON.parse(joined) as Record<string, unknown> });
      } catch (error) {
        console.warn("opensider-vscode: chunked ui.state is not json", error);
      }
      return;
    }
    emit(message);
    return;
  }
  if (data.type === "selection") {
    window.dispatchEvent(new CustomEvent(SELECTION_EVENT, { detail: data.attachment ?? null }));
    return;
  }
  if (data.type === "pin" && data.attachment) {
    window.dispatchEvent(new CustomEvent(PIN_EVENT, { detail: data.attachment }));
    return;
  }
  if (data.type === "tabs") {
    latestTabs = data.tabs ?? [];
    window.dispatchEvent(new CustomEvent(TABS_EVENT, { detail: latestTabs }));
    return;
  }
  if (data.type === "editor.active") {
    window.dispatchEvent(new CustomEvent(ACTIVE_FILE_EVENT, { detail: data.file ?? null }));
    return;
  }
  if (data.type === "terminal.state" && data.state) {
    window.dispatchEvent(new CustomEvent(TERMINAL_EVENT, { detail: data.state }));
    return;
  }
  if (data.type === "workspace") {
    window.dispatchEvent(
      new CustomEvent(WORKSPACE_EVENT, {
        detail: { cwd: data.cwd ?? "", name: data.name ?? "", statePath: data.statePath ?? "" },
      }),
    );
  }
  if (data.type === "detach.state") {
    window.dispatchEvent(new CustomEvent(DETACH_EVENT, { detail: Boolean(data.detached) }));
  }
});

/** Opens a path in the editor. Line numbers are optional and 1-based. */
export function toggleDetached(): void {
  postExtension({ type: "detach.toggle" });
}

export function openInEditor(path: string, startLine?: number, endLine?: number): void {
  postExtension({ type: "open", path, startLine, endLine });
}

/**
 * Opens a per-turn file change in the VS Code diff editor (before → after for
 * that tool call). Ordinary `openInEditor` / http links are unchanged.
 */
export function openChangeDiff(file: {
  path: string;
  change: "created" | "modified" | "deleted";
  oldText?: string | null;
  newText?: string | null;
}): void {
  postExtension({
    type: "openDiff",
    path: file.path,
    change: file.change,
    oldText: file.oldText,
    newText: file.newText,
  });
}

export function connectSidebar(onMessage: Listener): {
  send: (msg: ExtToHost) => void;
  reconnect: () => void;
  disconnect: () => void;
} {
  listeners.add(onMessage);
  postExtension({ type: "ready" });
  return {
    send: (msg) => {
      // 整份状态可能几十 MB：在面板侧就切片，别让一条超大的 webview 消息 + 宿主帧去撞上限。
      if (msg.type === "ui.state.set" && "state" in msg) {
        const parts = splitStateText(JSON.stringify(msg.state));
        if (parts.length > 1) {
          parts.forEach((data, index) =>
            postExtension({
              type: "host",
              message: { type: "ui.state.set", index, total: parts.length, data },
            }),
          );
          return;
        }
      }
      postExtension({ type: "host", message: msg });
    },
    reconnect: () => postExtension({ type: "ready" }),
    disconnect: () => listeners.delete(onMessage),
  };
}
