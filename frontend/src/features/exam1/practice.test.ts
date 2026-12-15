import { describe, expect, it } from "vitest";
import {
  answeredCount,
  choiceFromKey,
  currentAnswer,
  initialState,
  isCorrect,
  isFinished,
  nextQuestion,
  selectChoice,
  summarize,
} from "./practice";

describe("selectChoice", () => {
  it("選ぶと解答が記録される", () => {
    const s = selectChoice(initialState(3), 1, 4);
    expect(currentAnswer(s)).toBe(1);
  });

  it("解答後は選び直せない", () => {
    const s = selectChoice(selectChoice(initialState(3), 1, 4), 2, 4);
    expect(currentAnswer(s)).toBe(1);
  });

  it("5択の問題では 4（オ）を選べる", () => {
    expect(currentAnswer(selectChoice(initialState(3), 4, 5))).toBe(4);
  });

  it("範囲外の選択は無視する", () => {
    expect(currentAnswer(selectChoice(initialState(3), 4, 4))).toBeNull();
    expect(currentAnswer(selectChoice(initialState(3), -1, 4))).toBeNull();
  });
});

describe("isCorrect", () => {
  it("正誤を判定する", () => {
    expect(isCorrect(1, 1)).toBe(true);
    expect(isCorrect(0, 1)).toBe(false);
  });
});

describe("nextQuestion", () => {
  it("未解答では進めない", () => {
    expect(nextQuestion(initialState(3)).index).toBe(0);
  });

  it("解答後に進める", () => {
    const s = nextQuestion(selectChoice(initialState(3), 0, 4));
    expect(s.index).toBe(1);
    expect(currentAnswer(s)).toBeNull();
  });

  it("最後の問題のあとは終了になる", () => {
    let s = initialState(2);
    s = nextQuestion(selectChoice(s, 0, 4));
    expect(isFinished(s)).toBe(false);
    s = nextQuestion(selectChoice(s, 0, 4));
    expect(isFinished(s)).toBe(true);
    expect(nextQuestion(s)).toBe(s);
  });
});

describe("summarize", () => {
  it("3問中2問正解を集計する", () => {
    const correct = [1, 2, 1];
    let s = initialState(3);
    for (const choice of [1, 0, 1]) {
      s = nextQuestion(selectChoice(s, choice, 4));
    }
    expect(summarize(s, correct)).toEqual({ total: 3, correct: 2 });
    expect(answeredCount(s)).toBe(3);
  });
});

describe("choiceFromKey", () => {
  it("1〜4 を 0〜3 に変換する", () => {
    expect(choiceFromKey("1", 4)).toBe(0);
    expect(choiceFromKey("4", 4)).toBe(3);
  });

  it("5択の問題では 5 が使える", () => {
    expect(choiceFromKey("5", 5)).toBe(4);
    expect(choiceFromKey("6", 5)).toBeNull();
  });

  it("それ以外は null", () => {
    expect(choiceFromKey("5", 4)).toBeNull();
    expect(choiceFromKey("0", 4)).toBeNull();
    expect(choiceFromKey("a", 4)).toBeNull();
  });
});
