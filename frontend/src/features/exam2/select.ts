// 事例の選択画面のロジック。
import type { CaseSummary } from "./types";

/** 指定した事例番号の事例を、新しい年度から並べて返す。 */
export function casesByNumber(cases: CaseSummary[], number: number): CaseSummary[] {
  return cases.filter((c) => c.number === number).sort((a, b) => b.year - a.year);
}
