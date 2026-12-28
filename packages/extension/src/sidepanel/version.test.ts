import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  canAutoPopupRelease,
  compareVersions,
  displayVersion,
  isNewer,
  parseReleasePopupAt,
  RELEASE_POPUP_THROTTLE_MS,
} from "./version.ts";

describe("version helpers", () => {
  it("compares version tags", () => {
    assert.equal(compareVersions("v0.5.0", "0.4.9"), 1);
    assert.equal(isNewer("v0.5.0", "0.5.0"), false);
    assert.equal(displayVersion("v0.5.0"), "0.5.0");
  });
});

describe("update popup throttle", () => {
  it("allows the first prompt and blocks repeated prompts for one hour", () => {
    const now = 1_700_000_000_000;
    assert.equal(canAutoPopupRelease(0, now), true);
    assert.equal(canAutoPopupRelease(now - RELEASE_POPUP_THROTTLE_MS + 1, now), false);
    assert.equal(canAutoPopupRelease(now - RELEASE_POPUP_THROTTLE_MS, now), true);
  });

  it("parses persisted timestamps safely", () => {
    assert.equal(parseReleasePopupAt(123), 123);
    assert.equal(parseReleasePopupAt("456"), 456);
    assert.equal(parseReleasePopupAt(undefined), 0);
    assert.equal(parseReleasePopupAt("nope"), 0);
    assert.equal(parseReleasePopupAt(-5), 0);
  });
});
