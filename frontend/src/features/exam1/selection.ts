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

/** 最新年度の問題数。年度がない・問題数が 0 以下・取得失敗なら null。 */
export function latestQuestionCount(
  years: YearSummary[] | null | undefined,
): number | null {
  if (!years || years.length === 0) return null;
  const latest = years.reduce((a, b) => (b.year > a.year ? b : a));
  return latest.questionCount > 0 ? latest.questionCount : null;
}

/**
 * 科目カードの補足（例：「41問・90分」）。問題数は最新年度の収録数。
 * 取得できなければ試験時間だけ。試験時間が不明な科目は問題数だけ。両方不明なら null。
 */
export function examFormatLabel(
  subjectName: string,
  years?: YearSummary[] | null,
): string | null {
  const count = latestQuestionCount(years);
  const minutes = EXAM_MINUTES[subjectName];
  const parts: string[] = [];
  if (count !== null) parts.push(`${count}問`);
  if (minutes !== undefined) parts.push(`${minutes}分`);
  return parts.length > 0 ? parts.join("・") : null;
}

/** 収録している問題数（全年度の合計）。取得に失敗した科目は null。 */
export function totalQuestions(
  years: YearSummary[] | null | undefined,
): number | null {
  if (!years) return null;
  return years.reduce((sum, y) => sum + y.questionCount, 0);
}
