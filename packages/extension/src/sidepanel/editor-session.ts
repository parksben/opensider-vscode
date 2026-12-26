import type { Locale } from "./i18n";

export type EditorTheme = "dark" | "light";

export type EditorTitleMode = "static" | "cron" | "quick";

export type EditorSession = {
  id: string;
  title: string;
  titleBaseline: string;
  titleMode: EditorTitleMode;
  locale: Locale;
  draft: string;
  baseline: string;
  savedAt: number;
  updatedAt: number;
};

export type EditorPayload = EditorSession & { theme: EditorTheme };

export function createEditorSession(input: {
  id: string;
  title: string;
  titleMode?: EditorTitleMode;
  locale: Locale;
  value: string;
  theme?: EditorTheme;
}): EditorSession {
  const now = Date.now();
  return {
    id: input.id,
    title: input.title,
    titleBaseline: input.title,
    titleMode: input.titleMode ?? "static",
    locale: input.locale,
    draft: input.value,
    baseline: input.value,
    savedAt: 0,
    updatedAt: now,
  };
}

export function isEditorDirty(session: Pick<EditorSession, "draft" | "baseline">): boolean {
  return session.draft !== session.baseline;
}

export function isEditorTitleDirty(
  session: Pick<EditorSession, "title" | "titleBaseline" | "titleMode">,
): boolean {
  return session.titleMode !== "static" && session.title !== session.titleBaseline;
}

export function isEditorSessionDirty(
  session: Pick<EditorSession, "draft" | "baseline" | "title" | "titleBaseline" | "titleMode">,
): boolean {
  return isEditorDirty(session) || isEditorTitleDirty(session);
}

export function formatSavedClock(ms: number): string {
  const date = new Date(ms);
  if (!Number.isFinite(date.getTime())) return "";
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}
