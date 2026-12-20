export type Rating = "good" | "fair" | "poor";

export type CriterionResult = {
  label: string;
  rating: Rating;
};

export type ScoringResult = {
  score: number;
  maxScore: number;
  criteria: CriterionResult[];
  comment: string;
  hints: string[];
};

export type ScoringInput = {
  questionId: string;
  answer: string;
};

export type Question = {
  id: string;
  number: number;
  subNumber: number | null;
  /** 表示名。例：第1問（設問2） */
  label: string;
  points: number;
  limit: number;
  text: string;
};

export type CaseData = {
  id: string;
  /** 事例の番号（1〜4）。年度一覧へ戻るリンクに使う */
  number: number;
  title: string;
  year: string;
  paragraphs: string[];
  questions: Question[];
};

/** 事例の選択画面用 */
export type CaseSummary = {
  id: string;
  year: number;
  yearLabel: string;
  number: number;
  /** 例：事例Ⅰ */
  name: string;
  title: string;
};

/** 本日の残り採点回数 */
export type Usage = {
  remainingToday: number;
  limitPerDay: number;
};
