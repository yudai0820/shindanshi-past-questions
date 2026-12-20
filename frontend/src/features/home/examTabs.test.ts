import { describe, expect, it } from "vitest";
import { moveTab, tabAfterSwipe, tabFromKey } from "./examTabs";

describe("moveTab", () => {
  it("端では止まる", () => {
    expect(moveTab("exam1", 1)).toBe("exam2");
    expect(moveTab("exam2", 1)).toBe("exam2");
    expect(moveTab("exam1", -1)).toBe("exam1");
    expect(moveTab("exam2", -1)).toBe("exam1");
  });
});

describe("tabFromKey", () => {
  it("矢印・Home・End で切り替える", () => {
    expect(tabFromKey("exam1", "ArrowRight")).toBe("exam2");
    expect(tabFromKey("exam2", "ArrowLeft")).toBe("exam1");
    expect(tabFromKey("exam2", "Home")).toBe("exam1");
    expect(tabFromKey("exam1", "End")).toBe("exam2");
  });
  it("対象外のキーは null", () => {
    expect(tabFromKey("exam1", "Enter")).toBeNull();
  });
});

describe("tabAfterSwipe", () => {
  it("左スワイプで2次、右スワイプで1次", () => {
    expect(tabAfterSwipe("exam1", -80, 5)).toBe("exam2");
    expect(tabAfterSwipe("exam2", 80, -5)).toBe("exam1");
  });
  it("移動量が足りないと切り替えない", () => {
    expect(tabAfterSwipe("exam1", -30, 0)).toBe("exam1");
  });
  it("縦スクロールのときは切り替えない", () => {
    expect(tabAfterSwipe("exam1", -60, 80)).toBe("exam1");
  });
  it("端では動かない", () => {
    expect(tabAfterSwipe("exam1", 80, 0)).toBe("exam1");
    expect(tabAfterSwipe("exam2", -80, 0)).toBe("exam2");
  });
});
