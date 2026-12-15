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

/** 本試験の形式（問題数の目安・試験時間）。科目名で引く。 */
const EXAM_FORMAT: Record<string, { questions: string; minutes: number }> = {
  "経済学・経済政策": { questions: "25問", minutes: 60 },
  "財務・会計": { questions: "25問", minutes: 60 },
  企業経営理論: { questions: "約40問", minutes: 90 },
  運営管理: { questions: "約40問", minutes: 90 },
  経営法務: { questions: "25問", minutes: 60 },
  経営情報システム: { questions: "25問", minutes: 60 },
  "中小企業経営・政策": { questions: "約40問", minutes: 90 },
};

/** 科目カードの補足（例：「25問・60分」）。不明な科目は null。 */
export function examFormatLabel(subjectName: string): string | null {
  const f = EXAM_FORMAT[subjectName];
  return f ? `${f.questions}・${f.minutes}分` : null;
}

/** 収録している問題数（全年度の合計）。取得に失敗した科目は null。 */
export function totalQuestions(
  years: YearSummary[] | null | undefined,
): number | null {
  if (!years) return null;
  return years.reduce((sum, y) => sum + y.questionCount, 0);
}
