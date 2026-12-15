import { canScore } from "./answer";
import type { ScoringResult } from "./types";

// 設問ごとの状態。採点前→採点中→結果→（書き直し）採点前
// error は直前の採点が失敗したときのメッセージ（解答は残る）
export type QuestionState =
  | { phase: "before"; text: string; error?: string }
  | { phase: "scoring"; text: string }
  | { phase: "result"; text: string; result: ScoringResult };

export const initialQuestionState: QuestionState = { phase: "before", text: "" };

// 解答の編集は採点前だけ可能
export function editAnswer(state: QuestionState, text: string): QuestionState {
  if (state.phase !== "before") return state;
  return { phase: "before", text };
}

// 採点開始。押せない条件（空・制限超過・採点前以外）なら何もしない
export function startScoring(state: QuestionState, limit: number): QuestionState {
  if (state.phase !== "before" || !canScore(state.text, limit)) return state;
  return { phase: "scoring", text: state.text };
}

export function finishScoring(
  state: QuestionState,
  result: ScoringResult,
): QuestionState {
  if (state.phase !== "scoring") return state;
  return { phase: "result", text: state.text, result };
}

// 採点の失敗：解答を残したまま採点前に戻り、メッセージを出す
export function failScoring(state: QuestionState, message: string): QuestionState {
  if (state.phase !== "scoring") return state;
  return { phase: "before", text: state.text, error: message };
}

// 書き直し：解答を残したまま採点前に戻る
export function rewrite(state: QuestionState): QuestionState {
  if (state.phase !== "result") return state;
  return { phase: "before", text: state.text };
}
