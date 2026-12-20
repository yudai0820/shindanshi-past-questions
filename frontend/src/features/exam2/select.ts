// 事例の選択画面のロジック。
import type { CaseSummary } from "./types";

/** 事例の番号（事例Ⅰ〜Ⅳ） */
export const CASE_NUMBERS = [1, 2, 3, 4] as const;

/** URL の事例番号（"1"〜"4"）を数値にする。それ以外は null（404 にする）。 */
export function parseCaseNumber(value: string): number | null {
  return /^[1-4]$/.test(value) ? Number(value) : null;
}

/** 指定した事例番号の事例を、新しい年度から並べて返す。 */
export function casesByNumber(cases: CaseSummary[], number: number): CaseSummary[] {
  return cases.filter((c) => c.number === number).sort((a, b) => b.year - a.year);
}
