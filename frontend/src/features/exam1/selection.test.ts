import { describe, expect, it } from "vitest";
import {
  examFormatLabel,
  findSubject,
  latestQuestionCount,
  totalQuestions,
} from "./selection";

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

describe("latestQuestionCount", () => {
  it("最新年度の問題数を返す（並び順に依存しない）", () => {
    expect(latestQuestionCount([y(2024, 40), y(2026, 41), y(2025, 39)])).toBe(
      41,
    );
  });
  it("取得できない場合は null", () => {
    expect(latestQuestionCount(null)).toBeNull();
    expect(latestQuestionCount(undefined)).toBeNull();
    expect(latestQuestionCount([])).toBeNull();
    expect(latestQuestionCount([y(2026, 0)])).toBeNull();
  });
});

describe("examFormatLabel", () => {
  it("最新年度の問題数と試験時間を返す（「約」を付けない）", () => {
    expect(examFormatLabel("企業経営理論", [y(2025, 40), y(2026, 41)])).toBe(
      "41問・90分",
    );
    expect(examFormatLabel("経済学・経済政策", [y(2026, 25)])).toBe(
      "25問・60分",
    );
  });
  it("問題数を取得できなければ試験時間だけ", () => {
    expect(examFormatLabel("運営管理", null)).toBe("90分");
    expect(examFormatLabel("運営管理")).toBe("90分");
    expect(examFormatLabel("運営管理", [])).toBe("90分");
  });
  it("試験時間が不明な科目は問題数だけ。両方不明なら null", () => {
    expect(examFormatLabel("知らない科目", [y(2026, 10)])).toBe("10問");
    expect(examFormatLabel("知らない科目", null)).toBeNull();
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
