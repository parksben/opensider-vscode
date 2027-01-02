import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { joinWorkspacePath, resolveWorkspaceArtifact } from "./artifact-link.ts";

describe("resolveWorkspaceArtifact", () => {
  it("accepts canonical outputs and browser screenshot relative paths", () => {
    assert.deepEqual(resolveWorkspaceArtifact("outputs/report.md", "/ws"), {
      relativePath: "outputs/report.md",
      absolutePath: "/ws/outputs/report.md",
      name: "report.md",
      isImage: false,
    });
    assert.equal(resolveWorkspaceArtifact("./outputs/chart.png", "/ws")?.isImage, true);
    assert.equal(resolveWorkspaceArtifact("browser/screenshots/shot_01.jpg", "/ws")?.absolutePath, "/ws/browser/screenshots/shot_01.jpg");
  });

  it("decodes URL-encoded Chinese and spaces, normalizes ./ and backslashes", () => {
    assert.equal(
      resolveWorkspaceArtifact("./outputs/%E6%8A%A5%E5%91%8A%20final.md", "/ws")?.relativePath,
      "outputs/报告 final.md",
    );
    assert.equal(resolveWorkspaceArtifact("outputs\\nested\\chart.png", "/ws")?.relativePath, "outputs/nested/chart.png");
  });

  it("rejects traversal, absolute paths, external URLs and non-artifact paths", () => {
    assert.equal(resolveWorkspaceArtifact("outputs/../secret.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("outputs/%2e%2e/secret.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("/ws/outputs/report.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("C:\\ws\\outputs\\report.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("file:///ws/outputs/report.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("https://example.com/outputs/report.md", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("outputs/", "/ws"), undefined);
    assert.equal(resolveWorkspaceArtifact("notes/report.md", "/ws"), undefined);
  });

  it("joins roots using their existing separator style", () => {
    assert.equal(joinWorkspacePath("/Users/me/ws/", "outputs/a b.md"), "/Users/me/ws/outputs/a b.md");
    assert.equal(joinWorkspacePath("C:\\ws\\", "outputs/a.md"), "C:\\ws\\outputs\\a.md");
  });
});
