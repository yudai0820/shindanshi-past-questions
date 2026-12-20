import { describe, expect, it } from "vitest";
import {
  SHEET_CLOSED,
  closeSheet,
  hashForTab,
  isSheetOpen,
  isTargetSelected,
  openSheet,
  sheetOnHide,
  tabFromHash,
} from "./yearSheet";

describe("トップが非表示になるときのシート", () => {
  it("開いていたら閉じる", () => {
    const s = openSheet({ kind: "exam1", subjectId: 2 });
    expect(sheetOnHide(s)).toBe(SHEET_CLOSED);
    expect(isSheetOpen(sheetOnHide(s))).toBe(false);
  });

  it("閉じていたら同じ状態を返す", () => {
    expect(sheetOnHide(SHEET_CLOSED)).toBe(SHEET_CLOSED);
  });
});

describe("年度選択シートの状態", () => {
  it("最初は閉じている", () => {
    expect(isSheetOpen(SHEET_CLOSED)).toBe(false);
  });

  it("開くと選んだ科目が入り、閉じると空になる", () => {
    const s = openSheet({ kind: "exam1", subjectId: 2 });
    expect(isSheetOpen(s)).toBe(true);
    expect(s.target).toEqual({ kind: "exam1", subjectId: 2 });
    expect(isSheetOpen(closeSheet())).toBe(false);
  });

  it("別の科目・事例を選び直すと選択が置き換わる", () => {
    const s = openSheet({ kind: "exam2", caseNumber: 4 });
    expect(openSheet({ kind: "exam1", subjectId: 1 }).target).toEqual({
      kind: "exam1",
      subjectId: 1,
    });
    expect(isTargetSelected(s, { kind: "exam2", caseNumber: 4 })).toBe(true);
    expect(isTargetSelected(s, { kind: "exam2", caseNumber: 3 })).toBe(false);
    expect(isTargetSelected(s, { kind: "exam1", subjectId: 4 })).toBe(false);
    expect(isTargetSelected(SHEET_CLOSED, { kind: "exam1", subjectId: 1 })).toBe(false);
  });
});

describe("タブとハッシュ", () => {
  it("2次だけハッシュになる", () => {
    expect(hashForTab("exam2")).toBe("#exam2");
    expect(hashForTab("exam1")).toBe("");
  });

  it("ハッシュから元のタブを戻す。不明なら1次", () => {
    expect(tabFromHash("#exam2")).toBe("exam2");
    expect(tabFromHash("#exam1")).toBe("exam1");
    expect(tabFromHash("")).toBe("exam1");
    expect(tabFromHash("#other")).toBe("exam1");
  });
});
