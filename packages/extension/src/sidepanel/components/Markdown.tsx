import { Children, isValidElement, memo, type MouseEvent, type ReactNode } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { openAgentLink } from "../open-link";
import { resolveWorkspaceArtifact, type ResolvedWorkspaceArtifact, type WorkspacePreviewImage } from "../artifact-link";
import { MermaidBlock } from "./MermaidBlock";
import { WorkspaceImage } from "./WorkspaceImage";

function fenceLanguage(className?: string): string | undefined {
  const match = /language-([a-z0-9+-]+)/i.exec(className ?? "");
  return match?.[1]?.toLowerCase();
}

function codeText(node: ReactNode): string {
  if (!isValidElement<{ children?: ReactNode; className?: string }>(node)) return "";
  return String(node.props.children ?? "").replace(/\n$/, "");
}

export const Markdown = memo(
  function Markdown({
    text,
    workspaceRoot,
    loadWorkspaceImage,
    onOpenWorkspaceArtifact,
    onPreviewWorkspaceImage,
  }: {
    text: string;
    workspaceRoot?: string;
    loadWorkspaceImage?: (path: string) => Promise<string>;
    onOpenWorkspaceArtifact?: (artifact: ResolvedWorkspaceArtifact) => void;
    onPreviewWorkspaceImage?: (image: WorkspacePreviewImage) => void;
  }) {
    const onLink = (event: MouseEvent<HTMLAnchorElement>, href?: string) => {
      const artifact = resolveWorkspaceArtifact(href ?? "", workspaceRoot);
      const target = artifact ? artifact.absolutePath || artifact.relativePath : (href ?? "").trim();
      if (!target) return;
      // The VS Code webview installs its own click listener on the content
      // window (handleInnerClick). When it also runs, it opens the target
      // through the workbench opener with `fromWorkspace: true`, which skips
      // the confirmation for trusted workspaces. The link then opened while the
      // extension host's confirmation dialog was still up, so "Cancel" could
      // not stop it. stopPropagation keeps only the host path, which shows
      // VS Code's dialog for external links.
      event.preventDefault();
      event.stopPropagation();
      openAgentLink(target);
    };

    // GFM 的删除线只认 `~~`，但 micromark 默认把单个 `~` 也当成删除线，会把
    // 「约 2~3 个工作日…再 2~3 个工作日」这类文案整段划掉。关掉单波浪号后这类内容
    // 原样输出，`~~删掉~~` 仍然生效。
    return (
      <div className="markdown min-w-0 max-w-full">
        <ReactMarkdown
          remarkPlugins={[[remarkGfm, { singleTilde: false }]]}
          components={{
            a({ href, children }) {
              return (
                <a href={href} onClick={(event) => onLink(event, href)}>
                  {children}
                </a>
              );
            },
            img({ src, alt }) {
              const artifact = resolveWorkspaceArtifact(src ?? "", workspaceRoot);
              if (artifact && artifact.isImage && artifact.absolutePath && loadWorkspaceImage) {
                return (
                  <WorkspaceImage
                    artifact={artifact}
                    alt={alt}
                    loadImage={loadWorkspaceImage}
                    onPreview={onPreviewWorkspaceImage}
                    onOpenArtifact={onOpenWorkspaceArtifact}
                  />
                );
              }
              return <img src={src} alt={alt} />;
            },
            table({ children }) {
              return (
                <div className="cs-md-table">
                  <table>{children}</table>
                </div>
              );
            },
            pre({ children }) {
              const code = Children.toArray(children).find((child) => isValidElement(child));
              if (
                isValidElement<{ className?: string }>(code) &&
                fenceLanguage(code.props.className) === "mermaid"
              ) {
                return <MermaidBlock source={codeText(code)} />;
              }
              return <pre>{children}</pre>;
            },
          }}
        >
          {text}
        </ReactMarkdown>
      </div>
    );
  },
  (prev, next) => prev.text === next.text && prev.workspaceRoot === next.workspaceRoot,
);
