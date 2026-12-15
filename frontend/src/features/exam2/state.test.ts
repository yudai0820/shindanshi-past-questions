import { describe, expect, it } from "vitest";
import {
  editAnswer,
  failScoring,
  finishScoring,
  initialQuestionState,
  rewrite,
  startScoring,
} from "./state";
import type { ScoringResult } from "./types";

const DUMMY_RESULT: ScoringResult = {
  score: 14,
  maxScore: 20,
  criteria: [{ label: "題意への対応", rating: "fair" }],
  comment: "講評",
  hints: ["ヒント"],
};

describe("採点の状態遷移", () => {
  it("採点前→採点中→結果→書き直しで解答が残る", () => {
    let s = editAnswer(initialQuestionState, "解答です");
    s = startScoring(s, 100);
    expect(s.phase).toBe("scoring");
    s = finishScoring(s, DUMMY_RESULT);
    expect(s.phase).toBe("result");
    s = rewrite(s);
    expect(s).toEqual({ phase: "before", text: "解答です" });
  });
  it("空・制限超過では採点を始めない", () => {
    expect(startScoring(initialQuestionState, 100).phase).toBe("before");
    const over = editAnswer(initialQuestionState, "あ".repeat(101));
    expect(startScoring(over, 100).phase).toBe("before");
  });
  it("採点中は編集できない", () => {
    const s = startScoring(editAnswer(initialQuestionState, "あ"), 100);
    expect(editAnswer(s, "い")).toBe(s);
  });
  it("採点に失敗すると解答を残して採点前に戻り、編集するとエラーが消える", () => {
    const s = startScoring(editAnswer(initialQuestionState, "解答"), 100);
    const failed = failScoring(s, "採点に失敗しました");
    expect(failed).toEqual({ phase: "before", text: "解答", error: "採点に失敗しました" });
    expect(editAnswer(failed, "解答2")).toEqual({ phase: "before", text: "解答2" });
    expect(failScoring(initialQuestionState, "x")).toBe(initialQuestionState);
  });
  it("不正な順序の遷移は無視する", () => {
    expect(finishScoring(initialQuestionState, DUMMY_RESULT)).toBe(
      initialQuestionState,
    );
    expect(rewrite(initialQuestionState)).toBe(initialQuestionState);
  });
});
