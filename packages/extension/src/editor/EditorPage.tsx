import { redo, undo } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";
import { EditorView } from "@codemirror/view";
import CodeMirror from "@uiw/react-codemirror";
import { Redo2, Save, Undo2 } from "lucide-react";
import { useCallback, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { automationText } from "../sidepanel/automation-copy";
import { Markdown } from "../sidepanel/components/Markdown";
import { RippleButton } from "../sidepanel/components/RippleButton";
import { postExtension } from "../sidepanel/bridge";
import { formatSavedClock, type EditorSession } from "../sidepanel/editor-session";

const isMac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform ?? "");

function EditorActionButton({
  label,
  shortcut,
  disabled = false,
  className = "",
  onClick,
  children,
}: {
  label: string;
  shortcut: string;
  disabled?: boolean;
  className?: string;
  onClick: () => void;
  children: ReactNode;
}) {
  const anchorRef = useRef<HTMLSpanElement>(null);
  const tipRef = useRef<HTMLSpanElement>(null);
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState({ top: 0, left: 0, ready: false });

  useLayoutEffect(() => {
    if (!open) {
      setPos((current) => (current.ready ? { ...current, ready: false } : current));
      return;
    }
    const anchor = anchorRef.current;
    const tip = tipRef.current;
    if (!anchor || !tip) return;
    const rect = anchor.getBoundingClientRect();
    const tipRect = tip.getBoundingClientRect();
    const safe = 8;
    const gap = 6;
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    let top = rect.bottom + gap;
    if (top + tipRect.height > vh - safe && rect.top - tipRect.height - gap >= safe) {
      top = rect.top - tipRect.height - gap;
    }
    top = Math.min(Math.max(top, safe), Math.max(safe, vh - safe - tipRect.height));
    let left = rect.left + rect.width / 2 - tipRect.width / 2;
    left = Math.min(Math.max(left, safe), Math.max(safe, vw - safe - tipRect.width));
    setPos({ top, left, ready: true });
  }, [open]);

  return (
    <span
      ref={anchorRef}
      className="editor-action-wrap"
      onPointerEnter={() => setOpen(true)}
      onPointerLeave={() => setOpen(false)}
      onFocusCapture={() => setOpen(true)}
      onBlurCapture={() => setOpen(false)}
    >
      <RippleButton
        hoverBg={false}
        className={`editor-action ${className}`}
        onClick={onClick}
        disabled={disabled}
        aria-label={label}
      >
        {children}
      </RippleButton>
      {open
        ? createPortal(
            <span
              ref={tipRef}
              role="tooltip"
              className="editor-tooltip"
              style={{
                top: pos.ready ? pos.top : 0,
                left: pos.ready ? pos.left : 0,
                opacity: pos.ready ? 1 : 0,
              }}
            >
              {`${label} (${shortcut})`}
            </span>,
            document.body,
          )
        : null}
    </span>
  );
}

export function EditorPage() {
  const boot = window.__opensiderEditor;
  const [session] = useState<EditorSession | null>(() =>
    boot
      ? {
          id: boot.id,
          title: boot.title,
          locale: boot.locale,
          draft: boot.draft,
          baseline: boot.baseline,
          savedAt: boot.savedAt,
          updatedAt: boot.updatedAt,
        }
      : null,
  );
  const [doc, setDoc] = useState(boot?.draft ?? "");
  const [baseline, setBaseline] = useState(boot?.baseline ?? "");
  const [savedAt, setSavedAt] = useState(boot?.savedAt ?? 0);

  const sessionRef = useRef<EditorSession | null>(session);
  const docRef = useRef(boot?.draft ?? "");
  const baselineRef = useRef(boot?.baseline ?? "");
  const savedAtRef = useRef(boot?.savedAt ?? 0);
  const viewRef = useRef<EditorView | null>(null);

  useEffect(() => {
    if (session) document.title = `${session.title} · OpenSider`;
  }, [session]);

  const handleChange = useCallback((value: string) => {
    docRef.current = value;
    setDoc(value);
    const id = sessionRef.current?.id;
    if (id) postExtension({ type: "editor.update", id, draft: value });
  }, []);

  const save = useCallback(() => {
    const id = sessionRef.current?.id;
    if (!id || docRef.current === baselineRef.current) return;
    postExtension({ type: "editor.save", id, draft: docRef.current });
  }, []);

  const doUndo = useCallback(() => {
    const view = viewRef.current;
    if (!view) return;
    undo(view);
    view.focus();
  }, []);

  const doRedo = useCallback(() => {
    const view = viewRef.current;
    if (!view) return;
    redo(view);
    view.focus();
  }, []);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      const mod = event.metaKey || event.ctrlKey;
      if (!mod) return;
      const key = event.key.toLowerCase();
      if (key === "s") {
        event.preventDefault();
        event.stopPropagation();
        save();
        return;
      }
      if (key === "z") {
        event.preventDefault();
        event.stopPropagation();
        if (event.shiftKey) doRedo();
        else doUndo();
        return;
      }
      if (key === "y") {
        event.preventDefault();
        event.stopPropagation();
        doRedo();
      }
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [doRedo, doUndo, save]);

  useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      const data = event.data as
        | { type?: string; id?: string; baseline?: string; savedAt?: number }
        | undefined;
      if (!data || data.type !== "editor.saved" || data.id !== sessionRef.current?.id) return;
      if (typeof data.baseline === "string") {
        baselineRef.current = data.baseline;
        setBaseline(data.baseline);
      }
      if (typeof data.savedAt === "number") {
        savedAtRef.current = data.savedAt;
        setSavedAt(data.savedAt);
      }
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, []);

  useEffect(() => {
    const onBeforeUnload = (event: BeforeUnloadEvent) => {
      if (docRef.current === baselineRef.current) return;
      event.preventDefault();
      event.returnValue = "";
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, []);

  if (!session) return null;

  const text = automationText(session.locale);
  const dirty = doc !== baseline;
  const statusLabel = dirty ? text.editorUnsaved : savedAt ? text.editorSaved : text.editorNoChanges;
  const statusColor = dirty ? "var(--warn)" : savedAt ? "var(--ok)" : "var(--muted)";
  const lastSavedLabel = savedAt
    ? text.editorLastSaved.replace("{time}", formatSavedClock(savedAt))
    : text.editorNotSavedYet;
  const undoShortcut = isMac ? "⌘Z" : "Ctrl+Z";
  const redoShortcut = isMac ? "⇧⌘Z" : "Ctrl+Shift+Z";
  const saveShortcut = isMac ? "⌘S" : "Ctrl+S";

  return (
    <div className="editor-shell">
      <header className="editor-topbar">
        <div className="editor-summary">
          <span className="editor-title" title={session.title}>
            {session.title}
          </span>
          <div className="editor-meta">
            <span className="editor-status" style={{ color: statusColor }}>
              <span className="editor-status-dot" style={{ background: statusColor }} aria-hidden />
              {statusLabel}
            </span>
            <span className="editor-last-saved">{lastSavedLabel}</span>
          </div>
        </div>
        <div className="editor-actions">
          <EditorActionButton label={text.undo} shortcut={undoShortcut} onClick={doUndo}>
            <Undo2 size={12} aria-hidden />
            {text.undo}
          </EditorActionButton>
          <EditorActionButton label={text.redo} shortcut={redoShortcut} onClick={doRedo}>
            <Redo2 size={12} aria-hidden />
            {text.redo}
          </EditorActionButton>
          <EditorActionButton
            label={text.save}
            shortcut={saveShortcut}
            onClick={save}
            disabled={!dirty}
            className="editor-action--save"
          >
            <Save size={12} aria-hidden />
            {text.save}
          </EditorActionButton>
        </div>
      </header>
      <main className="editor-panes">
        <section className="editor-pane editor-pane--source">
          <CodeMirror
            value={doc}
            onChange={handleChange}
            onCreateEditor={(view) => {
              viewRef.current = view;
            }}
            extensions={[markdown(), EditorView.lineWrapping]}
            theme="none"
            height="100%"
            className="cs-editor-cm"
            basicSetup={{ foldGutter: false }}
          />
        </section>
        <section className="editor-pane editor-pane--preview">
          <div className="editor-preview">
            <Markdown text={doc} />
          </div>
        </section>
      </main>
    </div>
  );
}
