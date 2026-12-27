import { Maximize2 } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { automationText, validateEditorTitle } from "../automation-copy";
import { postExtension } from "../bridge";
import {
  createEditorSession,
  isEditorSessionDirty,
  type EditorSession,
  type EditorTitleMode,
} from "../editor-session";
import type { Locale } from "../i18n";
import { RippleButton } from "./RippleButton";

const textareaCls =
  "relative w-full resize-y rounded-md border border-[var(--line)] bg-[var(--panel-2)] px-2.5 py-2 pr-28 text-[12px] leading-relaxed text-[var(--text)] outline-none transition-colors focus:border-[var(--brass)] disabled:opacity-50";
const primaryBtn =
  "inline-flex h-8 items-center justify-center gap-1.5 rounded-md bg-[var(--brass)] px-3 text-[12px] font-medium text-[var(--on-brass)] disabled:opacity-50";
const secondaryBtn =
  "inline-flex h-8 items-center justify-center gap-1.5 rounded-md border border-[var(--line)] bg-[var(--panel-2)] px-2.5 text-[12px] text-[var(--text)] transition-colors hover:border-[color-mix(in_oklab,var(--brass)_45%,var(--line))] hover:bg-[color-mix(in_oklab,var(--brass)_10%,var(--panel))] disabled:opacity-50";
const dangerBtn =
  "inline-flex h-8 items-center justify-center gap-1.5 rounded-md border border-[color-mix(in_oklab,var(--bad)_45%,var(--line))] bg-[color-mix(in_oklab,var(--bad)_10%,var(--panel))] px-2.5 text-[12px] text-[var(--bad)] transition-colors hover:border-[color-mix(in_oklab,var(--bad)_65%,var(--line))] hover:bg-[color-mix(in_oklab,var(--bad)_18%,var(--panel))] disabled:opacity-50";

function UnsavedExitDialog({
  locale,
  onCancel,
  onDiscard,
  onSave,
}: {
  locale: Locale;
  onCancel: () => void;
  onDiscard: () => void;
  onSave: () => void;
}) {
  const text = automationText(locale);
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.stopImmediatePropagation();
      onCancel();
    };
    document.addEventListener("keydown", onKey, true);
    return () => document.removeEventListener("keydown", onKey, true);
  }, [onCancel]);
  return createPortal(
    <div
      className="fixed inset-0 z-[130] flex items-center justify-center bg-[var(--overlay)] p-4 backdrop-blur-[2px]"
      onClick={onCancel}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={text.unsavedChangesTitle}
        onClick={(event) => event.stopPropagation()}
        className="flex w-full max-w-[22rem] flex-col overflow-hidden rounded-xl border border-[var(--line)] bg-[var(--panel)] shadow-xl"
      >
        <div className="flex shrink-0 items-center border-b border-[var(--line)] px-3 py-2.5">
          <span className="min-w-0 truncate text-[12.5px] font-medium text-[var(--text)]">
            {text.unsavedChangesTitle}
          </span>
        </div>
        <div className="flex flex-col gap-3 px-3 py-3">
          <p className="m-0 text-[12px] leading-relaxed text-[var(--text)]">{text.unsavedChangesMessage}</p>
          <div className="flex items-center justify-between gap-1.5">
            <RippleButton hoverBg={false} onClick={onDiscard} className={dangerBtn}>
              {text.discard}
            </RippleButton>
            <div className="flex items-center gap-1.5">
              <RippleButton hoverBg={false} autoFocus onClick={onCancel} className={secondaryBtn}>
                {text.cancel}
              </RippleButton>
              <RippleButton variant="primary" hoverBg={false} onClick={onSave} className={primaryBtn}>
                {text.save}
              </RippleButton>
            </div>
          </div>
        </div>
      </div>
    </div>,
    document.body,
  );
}

type EditorMessage = {
  type?: string;
  id?: string;
  title?: string;
  titleBaseline?: string;
  titleMode?: string;
  draft?: string;
  baseline?: string;
  savedAt?: number;
  updatedAt?: number;
};

export function FullscreenTextarea({
  locale,
  title,
  titleMode = "static",
  value,
  onChange,
  onTitleChange,
  placeholder,
  minHeightClass = "min-h-[96px]",
  fullscreenHint = "editor",
}: {
  locale: Locale;
  title: string;
  titleMode?: EditorTitleMode;
  value: string;
  onChange: (value: string) => void;
  onTitleChange?: (title: string) => void;
  placeholder?: string;
  minHeightClass?: string;
  fullscreenHint?: "page" | "editor";
}) {
  const text = automationText(locale);
  const [editor, setEditor] = useState<EditorSession | null>(null);
  const [confirmOpen, setConfirmOpen] = useState(false);
  const activeIdRef = useRef<string | null>(null);
  const editorRef = useRef<EditorSession | null>(null);
  const onChangeRef = useRef(onChange);
  const onTitleChangeRef = useRef(onTitleChange);
  onChangeRef.current = onChange;
  onTitleChangeRef.current = onTitleChange;

  useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      const data = event.data as EditorMessage | undefined;
      if (!data || typeof data.id !== "string" || data.id !== activeIdRef.current) return;
      if (data.type !== "editor.state" && data.type !== "editor.disposed") return;
      const previous = editorRef.current;
      if (!previous) return;
      const next: EditorSession = {
        ...previous,
        title: typeof data.title === "string" ? data.title : previous.title,
        titleBaseline:
          typeof data.titleBaseline === "string" ? data.titleBaseline : previous.titleBaseline,
        titleMode:
          data.titleMode === "cron" || data.titleMode === "quick"
            ? data.titleMode
            : previous.titleMode,
        draft: typeof data.draft === "string" ? data.draft : previous.draft,
        baseline: typeof data.baseline === "string" ? data.baseline : previous.baseline,
        savedAt: typeof data.savedAt === "number" ? data.savedAt : previous.savedAt,
        updatedAt: typeof data.updatedAt === "number" ? data.updatedAt : previous.updatedAt,
      };
      editorRef.current = next;
      setEditor(next);
      if (next.baseline !== previous.baseline) onChangeRef.current(next.baseline);
      if (next.titleMode !== "static" && next.titleBaseline !== previous.titleBaseline) {
        onTitleChangeRef.current?.(next.titleBaseline);
      }
      if (data.type === "editor.disposed") {
        if (isEditorSessionDirty(next)) {
          setConfirmOpen(true);
        } else {
          activeIdRef.current = null;
          editorRef.current = null;
          setEditor(null);
        }
      }
    };
    window.addEventListener("message", onMessage);
    return () => window.removeEventListener("message", onMessage);
  }, []);

  useEffect(() => {
    return () => {
      const id = activeIdRef.current;
      if (!id) return;
      activeIdRef.current = null;
      editorRef.current = null;
      postExtension({ type: "editor.close", id, mode: "discard" });
    };
  }, []);

  const openEditor = useCallback(() => {
    if (activeIdRef.current) return;
    const id = crypto.randomUUID();
    const theme = document.documentElement.dataset.theme === "light" ? "light" : "dark";
    const next = createEditorSession({ id, title, titleMode, locale, value, theme });
    activeIdRef.current = id;
    editorRef.current = next;
    setEditor(next);
    postExtension({ type: "editor.open", id, title, titleMode, locale, value, theme });
  }, [locale, title, titleMode, value]);

  const closeEditor = useCallback((commit: boolean) => {
    const current = editorRef.current;
    const id = activeIdRef.current;
    if (commit && current && validateEditorTitle(current.titleMode, current.title, locale)) {
      setConfirmOpen(false);
      return;
    }
    if (commit && current) {
      onChangeRef.current(current.draft);
      if (current.titleMode !== "static") onTitleChangeRef.current?.(current.title.trim());
    }
    activeIdRef.current = null;
    editorRef.current = null;
    setEditor(null);
    setConfirmOpen(false);
    if (id) postExtension({ type: "editor.close", id, mode: commit ? "save" : "discard" });
  }, [locale]);

  const onExit = useCallback(() => {
    const current = editorRef.current;
    if (!current) return;
    if (isEditorSessionDirty(current)) {
      setConfirmOpen(true);
      return;
    }
    closeEditor(false);
  }, [closeEditor]);

  const hint = fullscreenHint === "page" ? text.fullscreenHintPage : text.fullscreenHintEditor;

  return (
    <div className="relative min-w-0">
      <textarea
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        className={`${textareaCls} ${minHeightClass}`}
      />
      <div className="absolute right-1.5 top-1.5 z-10">
        <RippleButton
          hoverBg={false}
          className="inline-flex h-6 items-center gap-1 rounded border border-[var(--line)] bg-[color-mix(in_oklab,var(--panel)_88%,transparent)] px-1.5 text-[10.5px] text-[var(--muted)] transition-colors hover:border-[color-mix(in_oklab,var(--brass)_45%,var(--line))] hover:text-[var(--text)]"
          onPointerDown={(event) => event.stopPropagation()}
          onClick={(event) => {
            event.preventDefault();
            event.stopPropagation();
            openEditor();
          }}
        >
          <Maximize2 size={11} aria-hidden />
          {text.fullscreenEdit}
        </RippleButton>
      </div>
      {editor
        ? createPortal(
            <>
              <div
                data-fullscreen-editor-active=""
                className="fixed inset-0 z-[120] flex items-center justify-center bg-[var(--overlay)] p-6 backdrop-blur-[8px]"
                role="dialog"
                aria-modal="true"
                aria-label={hint}
              >
                <div className="flex flex-col items-center gap-4 px-4 text-center">
                  <p className="m-0 max-w-[18rem] text-[12px] leading-relaxed text-[var(--text)]">{hint}</p>
                  <RippleButton
                    hoverBg={false}
                    className="inline-flex h-8 items-center justify-center rounded-md border border-[var(--line)] bg-[var(--panel)] px-3 text-[12px] text-[var(--text)] shadow-sm transition-colors hover:border-[color-mix(in_oklab,var(--brass)_45%,var(--line))] hover:bg-[color-mix(in_oklab,var(--brass)_10%,var(--panel))]"
                    onClick={onExit}
                  >
                    {text.exitFullscreen}
                  </RippleButton>
                </div>
              </div>
              {confirmOpen ? (
                <UnsavedExitDialog
                  locale={locale}
                  onCancel={() => setConfirmOpen(false)}
                  onDiscard={() => closeEditor(false)}
                  onSave={() => closeEditor(true)}
                />
              ) : null}
            </>,
            document.body,
          )
        : null}
    </div>
  );
}
