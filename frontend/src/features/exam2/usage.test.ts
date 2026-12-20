import { describe, expect, it } from "vitest";
import { classifyScoreFailure } from "./scoreError";
import {
  consumeOne,
  exhausted,
  LIMIT_REACHED_MESSAGE,
  remainingText,
  scoreAvailability,
} from "./usage";

const usage = (remainingToday: number) => ({ remainingToday, limitPerDay: 5 });

describe("scoreAvailability", () => {
  it("回数が残っていて入力が正しければ採点できる", () => {
    expect(scoreAvailability(usage(3), "解答", 100, undefined)).toEqual({ canScore: true });
  });
  it("上限に達したら理由つきで採点できない", () => {
    expect(scoreAvailability(usage(0), "解答", 100, undefined)).toEqual({
      canScore: false,
      reason: LIMIT_REACHED_MESSAGE,
    });
  });
  it("空・字数超過は理由なしで採点できない", () => {
    expect(scoreAvailability(usage(3), "", 100, undefined)).toEqual({
      canScore: false,
      reason: null,
    });
    expect(scoreAvailability(usage(3), "あ".repeat(101), 100, undefined)).toEqual({
      canScore: false,
      reason: null,
    });
  });
  it("回数を取得できないときはサーバーの判定に任せる", () => {
    expect(scoreAvailability(null, "解答", 100, undefined)).toEqual({ canScore: true });
  });
  it("未リリースの間は、入力が正しくても採点できない", () => {
    expect(scoreAvailability(usage(3), "解答", 100, "1/5 リリース予定")).toEqual({
      canScore: false,
      reason: null,
    });
  });
});

describe("回数の表示と更新", () => {
  it("残り回数の文言", () => {
    expect(remainingText(usage(2))).toBe("本日の残り採点回数：2回（1日5回まで）");
    expect(remainingText(null)).toBeNull();
  });
  it("1回使うと減り、0 より下がらない", () => {
    expect(consumeOne(usage(2))?.remainingToday).toBe(1);
    expect(consumeOne(usage(0))?.remainingToday).toBe(0);
    expect(consumeOne(null)).toBeNull();
  });
  it("上限到達の表示", () => {
    expect(exhausted(usage(3))).toEqual({ remainingToday: 0, limitPerDay: 5 });
  });
});

describe("classifyScoreFailure", () => {
  it("ステータスごとの種類", () => {
    expect(classifyScoreFailure(429).kind).toBe("rate_limited");
    expect(classifyScoreFailure(502).kind).toBe("failed");
    expect(classifyScoreFailure(503).kind).toBe("unavailable");
    expect(classifyScoreFailure(400).kind).toBe("invalid");
    expect(classifyScoreFailure(500).kind).toBe("failed");
  });
  it("503 でも scoring_not_released なら未リリースの案内にする", () => {
    expect(classifyScoreFailure(503, "scoring_unavailable").kind).toBe("unavailable");
    expect(classifyScoreFailure(503, "scoring_not_released")).toEqual({
      kind: "not_released",
      message: "AI 採点は 1/5 リリース予定です",
    });
  });
});
