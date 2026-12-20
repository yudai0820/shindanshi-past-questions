import { describe, expect, it } from "vitest";
import {
  examFormatLabel,
  findSubject,
  isPreparing,
  totalQuestions,
} from "./selection";
import type { YearSummary } from "./types";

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

const y = (year: number, questionCount: number) => ({
  year,
  yearLabel: `${year}年度`,
  questionCount,
});

describe("examFormatLabel", () => {
  it("試験時間だけを返す（問題数は出さない）", () => {
    expect(examFormatLabel("企業経営理論")).toBe("90分");
    expect(examFormatLabel("経済学・経済政策")).toBe("60分");
  });
  it("試験時間が不明な科目は null", () => {
    expect(examFormatLabel("知らない科目")).toBeNull();
  });
});

describe("isPreparing", () => {
  it("年度がない・取得失敗なら準備中", () => {
    expect(isPreparing(null)).toBe(true);
    expect(isPreparing(undefined)).toBe(true);
    expect(isPreparing([])).toBe(true);
    expect(isPreparing([y(2026, 25)])).toBe(false);
  });
});

describe("totalQuestions", () => {
  it("全年度の問題数を合計する", () => {
    expect(
      totalQuestions([
        { year: 2026, yearLabel: "令和8年度", questionCount: 25 },
        { year: 2025, yearLabel: "令和7年度", questionCount: 24 },
      ] satisfies YearSummary[]),
    ).toBe(49);
  });
  it("取得できないときは null", () => {
    expect(totalQuestions(null)).toBeNull();
    expect(totalQuestions(undefined)).toBeNull();
  });
});
