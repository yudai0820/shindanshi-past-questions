// 科目別正答率の計算（UI から独立した純粋関数）。

/** 足切りの基準（正答率がこれ未満の科目は要注意） */
export const CUTOFF_RATE = 40;

export type ApiSubjectStats = {
  subject_id: number;
  name: string;
  answered: number;
  correct: number;
};

export type SubjectStats = {
  subjectId: number;
  name: string;
  answered: number;
  correct: number;
};

export function toSubjectStats(s: ApiSubjectStats): SubjectStats {
  return {
    subjectId: s.subject_id,
    name: s.name,
    answered: s.answered,
    correct: s.correct,
  };
}

/** 正答率（%、小数点以下切り捨て）。解答がなければ null。 */
export function accuracyRate(answered: number, correct: number): number | null {
  if (answered <= 0) return null;
  return Math.floor((correct * 100) / answered);
}

/** 足切りの基準（40%）を下回っているか。解答がない科目は判定しない。 */
export function isBelowCutoff(answered: number, correct: number): boolean {
  if (answered <= 0) return false;
  // 切り捨て前の値で比べる（39.9% を 40% として扱わない）
  return correct * 100 < CUTOFF_RATE * answered;
}

/** どの科目にも解答がない */
export function hasNoAnswers(stats: SubjectStats[]): boolean {
  return stats.every((s) => s.answered === 0);
}
