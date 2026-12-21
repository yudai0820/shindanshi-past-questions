import { describe, expect, it } from "vitest";
import {
  ALL_CORRECT_NOTICE,
  correctAnswerText,
  accuracyPercent,
  canGoBack,
  dragOffset,
  isNearThreshold,
  limitedOffset,
  previousQuestion,
  swipeAction,
  swipeDirection,
  skipQuestion,
  skippedIndexes,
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

describe("previousQuestion / 戻る", () => {
  it("1問目では戻れない", () => {
    const s = initialState(3);
    expect(canGoBack(s)).toBe(false);
    expect(previousQuestion(s)).toBe(s);
  });
  it("解答済みの問題に戻ると解答が残り、選び直せない", () => {
    let s = selectChoice(initialState(3), 2, 4);
    s = nextQuestion(s);
    s = previousQuestion(s);
    expect(s.index).toBe(0);
    expect(currentAnswer(s)).toBe(2);
    expect(selectChoice(s, 1, 4)).toBe(s);
  });
  it("スキップした問題に戻ると未解答で、解くとスキップから外れる", () => {
    let s = skipQuestion(initialState(3));
    s = previousQuestion(s);
    expect(currentAnswer(s)).toBeNull();
    expect(skippedIndexes(s)).toEqual([0]);
    s = selectChoice(s, 0, 4);
    expect(skippedIndexes(s)).toEqual([]);
    expect(summarize(s, [0, 0, 0]).skipped).toBe(0);
  });
  it("終了後は戻れない", () => {
    const s = skipQuestion(initialState(1));
    expect(canGoBack(s)).toBe(false);
  });
});

describe("swipe", () => {
  it("しきい値以上の横移動で方向を返す", () => {
    expect(swipeDirection(-100, 10)).toBe("left");
    expect(swipeDirection(100, -10)).toBe("right");
  });
  it("しきい値未満・縦優勢は null", () => {
    expect(swipeDirection(-79, 0)).toBeNull();
    expect(swipeDirection(90, 120)).toBeNull();
  });
  it("左は未解答でスキップ、解答済みで次へ、右は戻る", () => {
    const s0 = initialState(3);
    expect(swipeAction(s0, "left")).toBe("skip");
    expect(swipeAction(s0, "right")).toBe("none");
    const s1 = selectChoice(s0, 0, 4);
    expect(swipeAction(s1, "left")).toBe("next");
    const s2 = nextQuestion(s1);
    expect(swipeAction(s2, "right")).toBe("back");
  });
  it("カードの動きは制限される", () => {
    expect(dragOffset(500)).toBe(48);
    expect(dragOffset(-500)).toBe(-48);
    expect(limitedOffset(500, false)).toBe(12);
    expect(isNearThreshold(40)).toBe(true);
    expect(isNearThreshold(10)).toBe(false);
  });
});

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

describe("全員正解の問題", () => {
  it("どの選択肢でも正解になる", () => {
    for (const c of [0, 1, 2, 3]) expect(isCorrect(c, 0, true)).toBe(true);
    expect(isCorrect(1, 0, false)).toBe(false);
  });

  it("正解の表示は「すべての選択肢」か記号", () => {
    const choices = [{ label: "ア" }, { label: "イ" }];
    expect(correctAnswerText({ choices, correctIndex: 1, allCorrect: true })).toBe(
      "すべての選択肢",
    );
    expect(correctAnswerText({ choices, correctIndex: 1, allCorrect: false })).toBe(
      "イ",
    );
  });

  it("集計では解答済みなら正解、スキップは含めない", () => {
    let s = initialState(3);
    s = selectChoice(s, 2, 4); // 全員正解の問題：どれを選んでも正解
    s = nextQuestion(s);
    s = selectChoice(s, 2, 4); // 通常の問題：不正解
    s = nextQuestion(s);
    s = skipQuestion(s); // 全員正解の問題でもスキップは正誤に含めない
    const sum = summarize(s, [0, 1, 0], [true, false, true]);
    expect(sum.correct).toBe(1);
    expect(sum.answered).toBe(2);
    expect(ALL_CORRECT_NOTICE).toContain("全員正解");
  });
});

describe("summarize", () => {
  it("3問中2問正解を集計する", () => {
    const correct = [1, 2, 1];
    let s = initialState(3);
    for (const choice of [1, 0, 1]) {
      s = nextQuestion(selectChoice(s, choice, 4));
    }
    expect(summarize(s, correct)).toEqual({
      total: 3,
      correct: 2,
      answered: 3,
      skipped: 0,
    });
    expect(answeredCount(s)).toBe(3);
  });

  it("スキップは正誤・解答数に含めず、別に数える", () => {
    let s = initialState(4);
    s = nextQuestion(selectChoice(s, 1, 4)); // 正解
    s = skipQuestion(s);
    s = nextQuestion(selectChoice(s, 0, 4)); // 不正解
    s = skipQuestion(s);
    const sum = summarize(s, [1, 2, 1, 0]);
    expect(sum).toEqual({ total: 4, correct: 1, answered: 2, skipped: 2 });
    expect(skippedIndexes(s)).toEqual([1, 3]);
    expect(accuracyPercent(sum)).toBe(50);
  });
});

describe("skipQuestion", () => {
  it("解答せずに次の問題へ進む", () => {
    const s = skipQuestion(initialState(3));
    expect(s.index).toBe(1);
    expect(currentAnswer(s)).toBeNull();
    expect(s.skipped).toEqual([true, false, false]);
  });

  it("最後の問題をスキップすると終了になる", () => {
    const s = skipQuestion(skipQuestion(initialState(2)));
    expect(isFinished(s)).toBe(true);
    expect(skipQuestion(s)).toBe(s);
  });

  it("解答済みの問題はスキップできない", () => {
    const s = selectChoice(initialState(2), 0, 4);
    expect(skipQuestion(s)).toBe(s);
  });
});

describe("accuracyPercent", () => {
  it("全問スキップなら null", () => {
    const s = skipQuestion(initialState(1));
    expect(accuracyPercent(summarize(s, [0]))).toBeNull();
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
