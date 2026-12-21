// API のレスポンスを画面用の型に変換する（UI から独立した純粋関数）。
import type { Question, Subject, YearSummary } from "./types";

export type ApiSubject = { id: number; name: string; sort_order: number };
export type ApiYear = { year: number; question_count: number };
export type ApiQuestion = {
  id: string;
  number: number;
  sub_number: number | null;
  lead: string;
  body: string;
  points: number;
  choices: { label: string; body: string }[];
  answer_label: string;
  has_figure: boolean;
  all_correct?: boolean;
  figure_count?: number;
  explanation?: string | null;
};

/** 西暦を和暦の年度表記にする。例：2026 → 令和8年度 */
export function yearLabel(year: number): string {
  if (year >= 2019) {
    const n = year - 2018;
    return n === 1 ? "令和元年度" : `令和${n}年度`;
  }
  if (year >= 1989) {
    const n = year - 1988;
    return n === 1 ? "平成元年度" : `平成${n}年度`;
  }
  return `${year}年度`;
}

export function toSubject(s: ApiSubject): Subject {
  return { id: s.id, name: s.name, sortOrder: s.sort_order };
}

export function toYearSummary(y: ApiYear): YearSummary {
  return {
    year: y.year,
    yearLabel: yearLabel(y.year),
    questionCount: y.question_count,
  };
}

/** 問題の図表の画像の URL（同一オリジンの API）。枚数が 0 以下なら空。 */
export function figureUrls(questionId: string, count: number): string[] {
  return Array.from({ length: Math.max(0, count) }, (_, i) =>
    `/api/exam1/questions/${encodeURIComponent(questionId)}/figures/${i + 1}`,
  );
}

/**
 * 正解の記号が選択肢に無いデータは壊れているとみなし、エラーにする。
 * 全員正解の問題は正解の記号がない（all_correct が true）ので、記号の検査をしない。
 */
export function toQuestion(q: ApiQuestion): Question {
  const allCorrect = q.all_correct === true;
  const found = q.choices.findIndex((c) => c.label === q.answer_label);
  const correctIndex = allCorrect ? 0 : found;
  if (correctIndex < 0) {
    throw new Error("正解の記号が選択肢にありません");
  }
  return {
    id: q.id,
    number: q.number,
    subNumber: q.sub_number,
    lead: q.lead,
    body: q.body,
    points: q.points,
    choices: q.choices,
    correctIndex,
    allCorrect,
    hasFigure: q.has_figure,
    figureUrls: figureUrls(q.id, q.figure_count ?? 0),
    explanation: q.explanation ? q.explanation : null,
  };
}

/** 問題の見出し。例：第3問 設問2 */
export function questionTitle(q: Pick<Question, "number" | "subNumber">): string {
  return q.subNumber === null
    ? `第${q.number}問`
    : `第${q.number}問 設問${q.subNumber}`;
}
