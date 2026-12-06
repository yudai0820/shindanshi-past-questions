import { SAMPLE_SESSION } from "./sample-data";
import type { Exam1Session } from "./types";

/**
 * 問題演習の問題セットを取得する。見つからなければ null。
 * 今はサンプルデータだけ。後続で API 呼び出しに置き換える。
 */
export function getExam1Session(
  subjectId: number,
  year: number,
): Exam1Session | null {
  if (subjectId === SAMPLE_SESSION.subjectId && year === SAMPLE_SESSION.year) {
    return SAMPLE_SESSION;
  }
  return null;
}
