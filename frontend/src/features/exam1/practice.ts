// 問題演習の進行ロジック（UI から独立した純粋関数）。

export const CHOICE_LABELS = ["ア", "イ", "ウ", "エ"] as const;

export type PracticeState = {
  /** 現在の問題の番号（0 始まり）。問題数と等しければ終了 */
  index: number;
  /** 問題ごとの解答（未解答は null） */
  answers: (number | null)[];
};

export type Summary = { total: number; correct: number };

export function initialState(total: number): PracticeState {
  return { index: 0, answers: Array<number | null>(total).fill(null) };
}

export function isFinished(state: PracticeState): boolean {
  return state.index >= state.answers.length;
}

export function currentAnswer(state: PracticeState): number | null {
  return state.answers[state.index] ?? null;
}

export function isCorrect(choice: number, correctIndex: number): boolean {
  return choice === correctIndex;
}

/** 選択肢を選ぶ。解答済み・終了後・範囲外の選択は無視する。 */
export function selectChoice(
  state: PracticeState,
  choice: number,
  choiceCount: number,
): PracticeState {
  if (isFinished(state) || currentAnswer(state) !== null) return state;
  if (!Number.isInteger(choice) || choice < 0 || choice >= choiceCount) {
    return state;
  }
  const answers = state.answers.slice();
  answers[state.index] = choice;
  return { ...state, answers };
}

/** 次の問題へ進む。未解答・終了後は無視する。 */
export function nextQuestion(state: PracticeState): PracticeState {
  if (isFinished(state) || currentAnswer(state) === null) return state;
  return { ...state, index: state.index + 1 };
}

/** 正解数の集計。correctIndexes は問題ごとの正解番号。 */
export function summarize(
  state: PracticeState,
  correctIndexes: number[],
): Summary {
  const correct = correctIndexes.filter(
    (c, i) => state.answers[i] === c,
  ).length;
  return { total: correctIndexes.length, correct };
}

/** 解答済みの問題数（進捗バー用） */
export function answeredCount(state: PracticeState): number {
  return state.answers.filter((a) => a !== null).length;
}

/** キーボード入力を選択肢の番号に変換する。1〜4 以外は null。 */
export function choiceFromKey(key: string, choiceCount: number): number | null {
  if (!/^[1-9]$/.test(key)) return null;
  const n = Number(key) - 1;
  return n < choiceCount ? n : null;
}
