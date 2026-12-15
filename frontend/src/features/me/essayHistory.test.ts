import { describe, expect, it } from "vitest";
import {
  formatSubmittedAt,
  toEssayHistoryDetail,
  toEssayHistoryItem,
  type ApiEssayAnswerSummary,
} from "./essayHistory";

const summary: ApiEssayAnswerSummary = {
  id: "a1",
  year: 2025,
  caseNumber: 1,
  caseTitle: "架空の事例",
  questionNumber: 2,
  questionSubNumber: 1,
  score: 12,
  maxScore: 20,
  submittedAt: "2026-12-15T01:05:00Z",
};

describe("formatSubmittedAt", () => {
  it("日本時間に直す", () => {
    expect(formatSubmittedAt("2026-12-15T01:05:00Z")).toBe("2026/12/15 10:05");
  });
  it("日付をまたぐ", () => {
    expect(formatSubmittedAt("2026-12-15T15:00:00Z")).toBe("2026/12/16 00:00");
  });
  it("不正な値は空文字", () => {
    expect(formatSubmittedAt("x")).toBe("");
  });
});

describe("toEssayHistoryItem", () => {
  it("事例・設問・点数・日時を表示用にする", () => {
    expect(toEssayHistoryItem(summary)).toEqual({
      id: "a1",
      caseLabel: "令和7年度 事例Ⅰ",
      questionLabel: "第2問（設問1）",
      score: 12,
      maxScore: 20,
      submittedAt: "2026/12/15 10:05",
    });
  });
  it("小問なしは「第N問」", () => {
    expect(toEssayHistoryItem({ ...summary, questionSubNumber: null }).questionLabel).toBe("第2問");
  });
});

describe("toEssayHistoryDetail", () => {
  it("解答と採点結果を引き継ぐ", () => {
    const result = { score: 12, maxScore: 20, criteria: [], comment: "c", hints: [] };
    const d = toEssayHistoryDetail({
      ...summary,
      questionBody: "設問",
      charLimit: 100,
      body: "解答",
      result,
    });
    expect(d).toMatchObject({ answer: "解答", questionText: "設問", limit: 100, caseTitle: "架空の事例", result });
  });
});
