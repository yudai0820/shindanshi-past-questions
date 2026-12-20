// 1次の科目・年度の選択画面の表示内容を決めるロジック。
import type { Subject, YearSummary } from "./types";

/** 科目が一覧にあるか。一覧にない ID は null。 */
export function findSubject(
  subjects: Subject[],
  subjectId: number | null,
): Subject | null {
  if (subjectId === null) return null;
  return subjects.find((s) => s.id === subjectId) ?? null;
}

/** 本試験の試験時間（分）。科目名で引く。問題数は年度で変わるので持たない。 */
const EXAM_MINUTES: Record<string, number> = {
  "経済学・経済政策": 60,
  "財務・会計": 60,
  企業経営理論: 90,
  運営管理: 90,
  経営法務: 60,
  経営情報システム: 60,
  "中小企業経営・政策": 90,
};

/** 科目カードの補足（例：「90分」）。試験時間が不明な科目は null。 */
export function examFormatLabel(subjectName: string): string | null {
  const minutes = EXAM_MINUTES[subjectName];
  return minutes === undefined ? null : `${minutes}分`;
}

/** 科目に収録された問題がまだない（取得失敗・年度なし）か。カードに「準備中」を出す判定。 */
export function isPreparing(years: YearSummary[] | null | undefined): boolean {
  return !years || years.length === 0;
}

/** 収録している問題数（全年度の合計）。取得に失敗した科目は null。 */
export function totalQuestions(
  years: YearSummary[] | null | undefined,
): number | null {
  if (!years) return null;
  return years.reduce((sum, y) => sum + y.questionCount, 0);
}
