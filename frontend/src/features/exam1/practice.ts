// 問題演習の進行ロジック（UI から独立した純粋関数）。

export type PracticeState = {
  /** 現在の問題の番号（0 始まり）。問題数と等しければ終了 */
  index: number;
  /** 問題ごとの解答（未解答は null） */
  answers: (number | null)[];
  /** 問題ごとのスキップ済みフラグ（スキップは未解答として扱う） */
  skipped: boolean[];
};

export type Summary = {
  total: number;
  correct: number;
  /** 解答した問題数（スキップを含まない） */
  answered: number;
  skipped: number;
};

export function initialState(total: number): PracticeState {
  return {
    index: 0,
    answers: Array<number | null>(total).fill(null),
    skipped: Array<boolean>(total).fill(false),
  };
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
  // スキップから戻って解いた問題は、スキップの扱いから外す
  const skipped = state.skipped.slice();
  skipped[state.index] = false;
  return { ...state, answers, skipped };
}

/** 前の問題へ戻れるか（1問目では戻れない。終了後は戻れない） */
export function canGoBack(state: PracticeState): boolean {
  return !isFinished(state) && state.index > 0;
}

/** 前の問題へ戻る。解答済みなら解答・正誤を保ったまま、スキップ済みなら未解答のまま表示する。 */
export function previousQuestion(state: PracticeState): PracticeState {
  if (!canGoBack(state)) return state;
  return { ...state, index: state.index - 1 };
}

/** 次の問題へ進む。未解答・終了後は無視する。 */
export function nextQuestion(state: PracticeState): PracticeState {
  if (isFinished(state) || currentAnswer(state) === null) return state;
  return { ...state, index: state.index + 1 };
}

/** 現在の問題をスキップして次へ進む。解答済み・終了後は無視する。 */
export function skipQuestion(state: PracticeState): PracticeState {
  if (isFinished(state) || currentAnswer(state) !== null) return state;
  const skipped = state.skipped.slice();
  skipped[state.index] = true;
  return { ...state, skipped, index: state.index + 1 };
}

/** スキップした問題の番号（0 始まり）の一覧 */
export function skippedIndexes(state: PracticeState): number[] {
  return state.skipped.flatMap((s, i) => (s ? [i] : []));
}

/** 集計。correctIndexes は問題ごとの正解番号。スキップは正誤に含めない。 */
export function summarize(
  state: PracticeState,
  correctIndexes: number[],
): Summary {
  const correct = correctIndexes.filter(
    (c, i) => state.answers[i] === c,
  ).length;
  return {
    total: correctIndexes.length,
    correct,
    answered: answeredCount(state),
    skipped: skippedIndexes(state).length,
  };
}

/** 正答率（%）。解答した問題だけが分母。解答が 0 問なら null。 */
export function accuracyPercent(summary: Summary): number | null {
  if (summary.answered === 0) return null;
  return Math.round((summary.correct / summary.answered) * 100);
}

/** 解答済みの問題数（進捗バー用） */
export function answeredCount(state: PracticeState): number {
  return state.answers.filter((a) => a !== null).length;
}

/** キーボード入力を選択肢の番号に変換する。選択肢の数（4 または 5）を超える数字・数字以外は null。 */
export function choiceFromKey(key: string, choiceCount: number): number | null {
  if (!/^[1-9]$/.test(key)) return null;
  const n = Number(key) - 1;
  return n < choiceCount ? n : null;
}
