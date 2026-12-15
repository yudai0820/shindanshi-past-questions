// 2次の採点履歴の型と変換（UI から独立した純粋関数）。
import { caseName, questionLabel } from "../exam2/convert";
import type { ScoringResult } from "../exam2/types";
import { yearLabel } from "../exam1/convert";

export type ApiEssayAnswerSummary = {
  id: string;
  year: number;
  caseNumber: number;
  caseTitle: string;
  questionNumber: number;
  questionSubNumber: number | null;
  score: number;
  maxScore: number;
  submittedAt: string;
};

export type ApiEssayAnswerDetail = ApiEssayAnswerSummary & {
  questionBody: string;
  charLimit: number;
  body: string;
  result: ScoringResult;
};

export type EssayHistoryItem = {
  id: string;
  /** 例：令和7年度 事例Ⅰ */
  caseLabel: string;
  /** 例：第1問（設問2） */
  questionLabel: string;
  score: number;
  maxScore: number;
  /** 日本時間の日時。例：2026/12/15 10:05 */
  submittedAt: string;
};

export type EssayHistoryDetail = EssayHistoryItem & {
  caseTitle: string;
  questionText: string;
  limit: number;
  answer: string;
  result: ScoringResult;
};

/** ISO 8601 の日時を日本時間の「YYYY/MM/DD HH:mm」にする。不正な値は空文字。 */
export function formatSubmittedAt(iso: string): string {
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "";
  const d = new Date(t + 9 * 60 * 60 * 1000);
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getUTCFullYear()}/${p(d.getUTCMonth() + 1)}/${p(d.getUTCDate())} ${p(d.getUTCHours())}:${p(d.getUTCMinutes())}`;
}

export function toEssayHistoryItem(a: ApiEssayAnswerSummary): EssayHistoryItem {
  return {
    id: a.id,
    caseLabel: `${yearLabel(a.year)} ${caseName(a.caseNumber)}`,
    questionLabel: questionLabel(a.questionNumber, a.questionSubNumber),
    score: a.score,
    maxScore: a.maxScore,
    submittedAt: formatSubmittedAt(a.submittedAt),
  };
}

export function toEssayHistoryDetail(a: ApiEssayAnswerDetail): EssayHistoryDetail {
  return {
    ...toEssayHistoryItem(a),
    caseTitle: a.caseTitle,
    questionText: a.questionBody,
    limit: a.charLimit,
    answer: a.body,
    result: a.result,
  };
}
