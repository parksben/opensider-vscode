import assert from "node:assert/strict";
import test from "node:test";

import { autoApproveForProvider, isOpenCodeProvider, normalizeAutoApprovePermissions, shouldShowFallbackPermission } from "./permission-memory.ts";
import { t } from "./i18n.ts";

test("auto-approve memory is per provider, defensive and default-off", () => {
  assert.deepEqual(normalizeAutoApprovePermissions({ opencode: true, cursor: false, bad: "yes", empty: 1 }), {
    opencode: true,
    cursor: false,
  });
  assert.deepEqual(normalizeAutoApprovePermissions(undefined), {});
  assert.equal(autoApproveForProvider({ opencode: true }, "opencode"), true);
  assert.equal(autoApproveForProvider({ opencode: false }, "opencode"), false);
  assert.equal(autoApproveForProvider({ opencode: true }, "cursor"), false);
  assert.equal(autoApproveForProvider({ opencode: true }, undefined), false);
  assert.equal(autoApproveForProvider({ OpenCode: true }, "opencode"), true);
  assert.equal(isOpenCodeProvider("OpenCode"), true);
  assert.equal(isOpenCodeProvider("cursor"), false);
});

test("fallback permission control is OpenCode-only and yields to native ACP permissions", () => {
  assert.equal(shouldShowFallbackPermission("opencode", false), true);
  assert.equal(shouldShowFallbackPermission("OpenCode", false), true);
  assert.equal(shouldShowFallbackPermission("opencode", true), false);
  assert.equal(shouldShowFallbackPermission("copilot", false), false);
  assert.equal(shouldShowFallbackPermission(undefined, false), false);
});

test("fallback permission labels exist in both UI locales", () => {
  assert.equal(t("en", "permissionMode"), "Permission");
  assert.equal(t("en", "permissionAskEveryTime"), "Ask every time");
  assert.equal(t("en", "permissionAutoApprove"), "Auto-approve");
  assert.equal(t("zh", "permissionMode"), "权限");
  assert.equal(t("zh", "permissionAskEveryTime"), "每次询问");
  assert.equal(t("zh", "permissionAutoApprove"), "自动允许");
});
