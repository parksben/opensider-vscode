import { useEffect, useState } from "react";
import type { ResolvedWorkspaceArtifact, WorkspacePreviewImage } from "../artifact-link";

export function WorkspaceImage({
  artifact,
  alt,
  loadImage,
  onPreview,
  onOpenArtifact,
}: {
  artifact: ResolvedWorkspaceArtifact;
  alt?: string;
  loadImage?: (path: string) => Promise<string>;
  onPreview?: (image: WorkspacePreviewImage) => void;
  onOpenArtifact?: (artifact: ResolvedWorkspaceArtifact) => void;
}) {
  const [src, setSrc] = useState("");
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let cancelled = false;
    let objectUrl = "";
    setSrc("");
    setFailed(false);
    if (!artifact.absolutePath || !loadImage) {
      setFailed(true);
      return;
    }
    loadImage(artifact.absolutePath)
      .then((url) => {
        objectUrl = url;
        if (cancelled) {
          URL.revokeObjectURL(url);
          return;
        }
        setSrc(url);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [artifact.absolutePath, loadImage]);

  if (failed) {
    return (
      <button
        type="button"
        title={artifact.name}
        onClick={() => onOpenArtifact?.(artifact)}
        className="my-1 inline-flex max-w-full items-center rounded-lg cs-edge bg-[var(--panel-2)] px-2 py-1 text-[12px] text-[var(--muted)] hover:text-[var(--text)]"
      >
        {alt || artifact.name}
      </button>
    );
  }
  if (!src) {
    return <span aria-hidden className="my-1 inline-block h-24 w-40 max-w-full animate-pulse rounded-lg bg-[var(--panel-2)]" />;
  }
  return (
    <button
      type="button"
      title={artifact.name}
      onClick={() =>
        artifact.absolutePath &&
        onPreview?.({ name: artifact.name, path: artifact.absolutePath, relativePath: artifact.relativePath })
      }
      className="my-1 block max-w-full cursor-zoom-in overflow-hidden rounded-lg cs-edge bg-[var(--panel-2)] p-0.5"
    >
      <img src={src} alt={alt || artifact.name} className="block max-h-64 max-w-full rounded-[6px] object-contain" />
    </button>
  );
}
