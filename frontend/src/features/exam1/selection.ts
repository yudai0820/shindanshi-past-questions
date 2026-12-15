// 1次の科目・年度の選択画面の状態を決めるロジック。
import type { Subject } from "./types";

export type SelectView = "subjects" | "years";

/** スマホで見せる画面。科目が選ばれていれば年度一覧、なければ科目一覧。 */
export function mobileView(subjectId: number | null): SelectView {
  return subjectId === null ? "subjects" : "years";
}

/** 選択中の科目。一覧にない ID は null。 */
export function findSubject(
  subjects: Subject[],
  subjectId: number | null,
): Subject | null {
  if (subjectId === null) return null;
  return subjects.find((s) => s.id === subjectId) ?? null;
}

/** PC 幅の判定（Tailwind の md = 768px）。 */
export const DESKTOP_QUERY = "(min-width: 768px)";
