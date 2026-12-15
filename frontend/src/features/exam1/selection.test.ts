import { describe, expect, it } from "vitest";
import { examFormatLabel, findSubject, totalQuestions } from "./selection";

const subjects = [
  { id: 1, name: "経済学・経済政策", sortOrder: 1 },
  { id: 2, name: "財務・会計", sortOrder: 2 },
];

describe("findSubject", () => {
  it("科目を返す。なければ null", () => {
    expect(findSubject(subjects, 2)?.name).toBe("財務・会計");
    expect(findSubject(subjects, 9)).toBeNull();
    expect(findSubject(subjects, null)).toBeNull();
  });
});

describe("examFormatLabel", () => {
  it("科目の問題数の目安と試験時間を返す", () => {
    expect(examFormatLabel("経済学・経済政策")).toBe("25問・60分");
    expect(examFormatLabel("企業経営理論")).toBe("約40問・90分");
    expect(examFormatLabel("知らない科目")).toBeNull();
  });
});

describe("totalQuestions", () => {
  it("全年度の問題数を合計する。取得失敗は null", () => {
    expect(
      totalQuestions([
        { year: 2026, yearLabel: "令和8年度", questionCount: 25 },
        { year: 2025, yearLabel: "令和7年度", questionCount: 24 },
      ]),
    ).toBe(49);
    expect(totalQuestions([])).toBe(0);
    expect(totalQuestions(null)).toBeNull();
  });
});
