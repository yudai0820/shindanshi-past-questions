import { describe, expect, it } from "vitest";
import {
  MENU_CLOSED,
  closeMenu,
  isCurrent,
  menuButtonLabel,
  toggleMenu,
} from "./nav";

describe("isCurrent", () => {
  it("配下のパスも現在地として扱う", () => {
    expect(isCurrent("/exam1/3/2025", "/exam1")).toBe(true);
    expect(isCurrent("/exam1", "/exam1")).toBe(true);
  });
  it("前方一致だけでは現在地にしない", () => {
    expect(isCurrent("/exam10", "/exam1")).toBe(false);
    expect(isCurrent("/", "/exam1")).toBe(false);
  });
});

describe("メニューの開閉", () => {
  it("開閉を切り替える", () => {
    const opened = toggleMenu(MENU_CLOSED);
    expect(opened.open).toBe(true);
    expect(toggleMenu(opened).open).toBe(false);
  });
  it("項目を押すと閉じる", () => {
    expect(closeMenu().open).toBe(false);
  });
  it("ボタンのラベルが状態に合う", () => {
    expect(menuButtonLabel(MENU_CLOSED)).toBe("メニューを開く");
    expect(menuButtonLabel({ open: true })).toBe("メニューを閉じる");
  });
});
