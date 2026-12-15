// 問題演習の問題セットを、API の応答から組み立てる。
import { toQuestion, yearLabel, type ApiQuestion } from "./convert";
import type { Exam1Session, Subject } from "./types";

/** 科目または問題が無ければ null。問題データが不正なら例外。 */
export function buildExam1Session(
  subjects: Subject[],
  data: { questions: ApiQuestion[] } | null,
  subjectId: number,
  year: number,
): Exam1Session | null {
  const subject = subjects.find((s) => s.id === subjectId);
  if (!data || !subject) return null;
  return {
    subjectId,
    subjectName: subject.name,
    year,
    yearLabel: yearLabel(year),
    questions: data.questions.map(toQuestion),
  };
}
