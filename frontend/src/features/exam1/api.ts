// 1次の過去問の取得は、このファイルの関数にまとめる。
// ブラウザから同一オリジンの /api/* を呼ぶ。問題文はログに出さない。
import {
  toQuestion,
  toSubject,
  toYearSummary,
  yearLabel,
  type ApiQuestion,
  type ApiSubject,
  type ApiYear,
} from "./convert";
import type { Exam1Session, Subject, YearSummary } from "./types";

/**
 * 解答を履歴として保存する。保存に失敗しても正誤表示は止めないため、例外は投げず、
 * 成功したかどうかだけを返す。ゲストID は Cookie（HttpOnly）でサーバーが扱う。
 */
export async function saveAnswer(
  questionId: string,
  choiceLabel: string,
): Promise<boolean> {
  try {
    const res = await fetch("/api/answers", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify({ questionId, choiceLabel }),
    });
    return res.ok;
  } catch {
    return false;
  }
}

/** 取得に失敗した（通信エラー・サーバーエラー） */
export class ApiError extends Error {}

/** 404 のとき null を返す。それ以外の失敗は ApiError。 */
export async function getJSON<T>(path: string): Promise<T | null> {
  let res: Response;
  try {
    res = await fetch(path, { headers: { Accept: "application/json" } });
  } catch {
    throw new ApiError("通信に失敗しました");
  }
  if (res.status === 404) return null;
  if (!res.ok) throw new ApiError(`取得に失敗しました（${res.status}）`);
  try {
    return (await res.json()) as T;
  } catch {
    throw new ApiError("応答を読み取れませんでした");
  }
}

export async function getSubjects(): Promise<Subject[]> {
  const data = await getJSON<{ subjects: ApiSubject[] }>("/api/subjects");
  return (data?.subjects ?? []).map(toSubject);
}

/** 科目の年度一覧。科目が存在しなければ null。 */
export async function getYears(
  subjectId: number,
): Promise<YearSummary[] | null> {
  const data = await getJSON<{ years: ApiYear[] }>(
    `/api/subjects/${subjectId}/years`,
  );
  return data ? data.years.map(toYearSummary) : null;
}

/** 問題演習の問題セットを取得する。存在しない科目・年度は null。 */
export async function getExam1Session(
  subjectId: number,
  year: number,
): Promise<Exam1Session | null> {
  const [subjects, data] = await Promise.all([
    getSubjects(),
    getJSON<{ questions: ApiQuestion[] }>(
      `/api/subjects/${subjectId}/years/${year}/questions`,
    ),
  ]);
  const subject = subjects.find((s) => s.id === subjectId);
  if (!data || !subject) return null;
  try {
    return {
      subjectId,
      subjectName: subject.name,
      year,
      yearLabel: yearLabel(year),
      questions: data.questions.map(toQuestion),
    };
  } catch {
    throw new ApiError("問題データが不正です");
  }
}
