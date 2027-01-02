import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, readFileSync, statSync, utimesSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { prepareStableHost } from "./host.ts";

function fixture() {
  const root = mkdtempSync(path.join(tmpdir(), "opensider-host-"));
  const extension = path.join(root, "extension");
  const home = path.join(root, "home");
  mkdirSync(path.join(extension, "bin"), { recursive: true });
  const bundled = path.join(extension, "bin", "opensider-vscode-host");
  const stable = path.join(home, "runtime", "bin", "opensider-vscode-host");
  return { root, extension, home, bundled, stable };
}

describe("prepareStableHost", () => {
  it("replaces a same-size stable copy even when the bundled mtime is older", () => {
    const { extension, home, bundled, stable } = fixture();
    writeFileSync(bundled, "new-host");
    const old = new Date("2020-01-01T00:00:00Z");
    utimesSync(bundled, old, old);
    mkdirSync(path.dirname(stable), { recursive: true });
    writeFileSync(stable, "old-host");

    const result = prepareStableHost(extension, { home, platform: "linux" });
    assert.equal(result, stable);
    assert.equal(readFileSync(stable, "utf8"), "new-host");
  });

  it("reuses an identical stable copy without rewriting it", () => {
    const { extension, home, bundled, stable } = fixture();
    writeFileSync(bundled, "same-host");
    mkdirSync(path.dirname(stable), { recursive: true });
    writeFileSync(stable, "same-host");
    const before = statSync(stable).mtimeMs;

    const result = prepareStableHost(extension, { home, platform: "linux" });
    assert.equal(result, stable);
    assert.equal(statSync(stable).mtimeMs, before);
  });

  it("falls back to the bundled host when the stable target cannot be replaced", () => {
    const { extension, home, bundled } = fixture();
    writeFileSync(bundled, "new-host");
    const stable = path.join(home, "runtime", "bin", "opensider-vscode-host");
    mkdirSync(stable, { recursive: true });
    const originalWarn = console.warn;
    console.warn = () => {};

    try {
      const result = prepareStableHost(extension, { home, platform: "linux" });
      assert.equal(result, bundled);
    } finally {
      console.warn = originalWarn;
    }
  });

  it("honors OPENSIDER_VSCODE_HOST overrides", () => {
    const { root, extension, home } = fixture();
    const override = path.join(root, "custom-host");
    writeFileSync(override, "override-host");
    const result = prepareStableHost(extension, {
      home,
      platform: "linux",
      env: { ...process.env, OPENSIDER_VSCODE_HOST: override },
    });
    assert.equal(result, override);
  });
});
