// 学習履歴（科目別正答率・解き直し）の取得は、このファイルの関数にまとめる。
// ゲストID は Cookie（HttpOnly）でサーバーが扱う。
import { ApiError, getJSON, getSubjects } from "../exam1/api";
import { toQuestion, type ApiQuestion } from "../exam1/convert";
import type { Exam1Session } from "../exam1/types";
import {
  toEssayHistoryDetail,
  toEssayHistoryItem,
  type ApiEssayAnswerDetail,
  type ApiEssayAnswerSummary,
  type EssayHistoryDetail,
  type EssayHistoryItem,
} from "./essayHistory";
import { toSubjectStats, type ApiSubjectStats, type SubjectStats } from "./stats";

export async function getMyStats(): Promise<SubjectStats[]> {
  const data = await getJSON<{ subjects: ApiSubjectStats[] }>("/api/me/stats");
  return (data?.subjects ?? []).map(toSubjectStats);
}

/** 2次の採点履歴（新しい順）。 */
export async function getEssayHistory(): Promise<EssayHistoryItem[]> {
  const data = await getJSON<{ answers: ApiEssayAnswerSummary[] }>(
    "/api/me/essay-answers",
  );
  return (data?.answers ?? []).map(toEssayHistoryItem);
}

/** 採点履歴の1件。自分のものでなければ null。 */
export async function getEssayHistoryDetail(
  id: string,
): Promise<EssayHistoryDetail | null> {
  const data = await getJSON<ApiEssayAnswerDetail>(
    `/api/me/essay-answers/${encodeURIComponent(id)}`,
  );
  return data ? toEssayHistoryDetail(data) : null;
}

/** 解き直しの問題セット。科目が存在しなければ null。問題が 0 件のこともある。 */
export async function getReviewSession(
  subjectId: number,
): Promise<Exam1Session | null> {
  const [subjects, data] = await Promise.all([
    getSubjects(),
    getJSON<{ questions: ApiQuestion[] }>(
      `/api/me/review?subjectId=${subjectId}`,
    ),
  ]);
  const subject = subjects.find((s) => s.id === subjectId);
  if (!data || !subject) return null;
  try {
    return {
      subjectId,
      subjectName: subject.name,
      year: 0,
      yearLabel: "間違えた問題の解き直し",
      questions: data.questions.map(toQuestion),
    };
  } catch {
    throw new ApiError("問題データが不正です");
  }
}
