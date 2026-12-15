// トップページの科目カードの表示（押せる・押せない）を決めるロジック。
import type { Subject, YearSummary } from "../exam1/types";

export type SubjectCardState = "loading" | "available" | "empty";

export type SubjectCard = {
  id: number;
  name: string;
  state: SubjectCardState;
  /** 押せるときの遷移先（押せないときは null） */
  href: string | null;
};

/** 科目の年度一覧から、カードの状態を決める。undefined は取得中。 */
export function subjectCardState(
  years: YearSummary[] | null | undefined,
): SubjectCardState {
  if (years === undefined) return "loading";
  if (years === null || years.length === 0) return "empty";
  return "available";
}

/** 科目と年度一覧（科目 ID → 年度一覧）から、表示するカードを作る。 */
export function buildSubjectCards(
  subjects: Subject[],
  yearsBySubject: Record<number, YearSummary[] | null | undefined>,
): SubjectCard[] {
  return subjects.map((s) => {
    const state = subjectCardState(yearsBySubject[s.id]);
    return {
      id: s.id,
      name: s.name,
      state,
      href: state === "available" ? `/exam1?subject=${s.id}` : null,
    };
  });
}

/** クエリの subject を科目 ID に直す。不正な値は null。 */
export function parseSubjectParam(
  value: string | string[] | undefined,
): number | null {
  if (typeof value !== "string" || !/^[1-9][0-9]{0,8}$/.test(value)) return null;
  return Number(value);
}

export const EXAM2_CASES = ["事例Ⅰ", "事例Ⅱ", "事例Ⅲ", "事例Ⅳ"] as const;
