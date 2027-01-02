const IMAGE_EXTS = new Set([
  "png", "jpg", "jpeg", "gif", "webp", "bmp", "ico", "svg", "avif", "tif", "tiff", "heic", "heif", "jxl",
]);

export type ResolvedWorkspaceArtifact = {
  relativePath: string;
  absolutePath?: string;
  name: string;
  isImage: boolean;
};

export type WorkspacePreviewImage = {
  name: string;
  path: string;
  relativePath: string;
};

function extensionOf(path: string): string {
  const base = path.split("/").pop() ?? "";
  const dot = base.lastIndexOf(".");
  return dot >= 0 ? base.slice(dot + 1).toLowerCase() : "";
}

export function joinWorkspacePath(workspaceRoot: string, relativePath: string): string {
  const root = workspaceRoot.trim().replace(/[\\/]+$/, "");
  if (!root) return relativePath;
  const sep = root.includes("\\") && !root.includes("/") ? "\\" : "/";
  return `${root}${sep}${relativePath.replace(/\//g, sep)}`;
}

/**
 * Resolves the canonical workspace-relative artifact shapes emitted by the Agent:
 * `outputs/...` and `browser/screenshots/...`. Old plain-text or absolute/file URLs are
 * intentionally not accepted; external links return undefined so callers keep normal
 * link handling.
 */
export function resolveWorkspaceArtifact(href: string, workspaceRoot?: string): ResolvedWorkspaceArtifact | undefined {
  let raw = (href ?? "").trim();
  if (!raw) return undefined;
  if (raw.startsWith("//") || /^[a-z][a-z0-9+.-]*:/i.test(raw)) return undefined;
  const cut = raw.search(/[?#]/);
  if (cut >= 0) raw = raw.slice(0, cut);
  let decoded: string;
  try {
    decoded = decodeURIComponent(raw);
  } catch {
    return undefined;
  }
  decoded = decoded.replace(/\\/g, "/");
  while (decoded.startsWith("./")) decoded = decoded.slice(2);
  if (!decoded || decoded.startsWith("/") || /^[A-Za-z]:/.test(decoded)) return undefined;
  const rawParts = decoded.split("/");
  if (rawParts.some((part) => part === "..")) return undefined;
  const parts = rawParts.filter((part) => part !== "" && part !== ".");
  const relativePath = parts.join("/");
  const lower = relativePath.toLowerCase();
  const inOutputs = lower.startsWith("outputs/") && parts.length >= 2;
  const inScreenshots = lower.startsWith("browser/screenshots/") && parts.length >= 3;
  if (!inOutputs && !inScreenshots) return undefined;
  const name = parts[parts.length - 1];
  if (!name) return undefined;
  return {
    relativePath,
    absolutePath: workspaceRoot ? joinWorkspacePath(workspaceRoot, relativePath) : undefined,
    name,
    isImage: IMAGE_EXTS.has(extensionOf(relativePath)),
  };
}
