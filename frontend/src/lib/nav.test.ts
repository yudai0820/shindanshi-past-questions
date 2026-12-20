import { describe, expect, it } from "vitest";
import {
  MENU_CLOSED,
  closeMenu,
  isCurrent,
  menuButtonLabel,
  toggleMenu,
  MENU_ITEMS,
  LOGIN_ITEM,
  comingSoonNotice,
  isAvailable,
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

describe("メニューの項目", () => {
  it("ログインと学習履歴だけ", () => {
    expect(MENU_ITEMS.map((i) => i.label)).toEqual(["ログイン", "学習履歴"]);
  });
  it("どちらも 1/5 リリース予定で、まだ押せない", () => {
    for (const item of MENU_ITEMS) {
      expect(item.release).toBe("1/5 リリース予定");
      expect(isAvailable(item)).toBe(false);
    }
  });
  it("release がなければ押せる", () => {
    expect(isAvailable({ label: "x", href: "/x" })).toBe(true);
  });
});

describe("ヘッダーのログイン", () => {
  it("ログインの項目を使う", () => {
    expect(LOGIN_ITEM.label).toBe("ログイン");
  });
  it("未提供なら案内を出す", () => {
    expect(comingSoonNotice(LOGIN_ITEM)).toBe("ログインは 1/5 リリース予定です");
  });
  it("提供中なら案内はない", () => {
    expect(comingSoonNotice({ label: "ログイン", href: "/login" })).toBeNull();
  });
});
