// ブラウザから同一オリジンの /api/* を呼ぶ関数（解答の保存・利用者ごとのデータ用）。
// 変わらないデータ（科目・年度・問題）のサーバー側の取得は server.ts にある。
import { toSubject, type ApiSubject } from "./convert";
import type { Subject } from "./types";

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

/** 学習履歴の解き直しで科目名を引くために使う（ブラウザから取得）。 */
export async function getSubjects(): Promise<Subject[]> {
  const data = await getJSON<{ subjects: ApiSubject[] }>("/api/subjects");
  return (data?.subjects ?? []).map(toSubject);
}
