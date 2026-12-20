// 2次の利用者ごとのデータ・採点の API 呼び出しは、このファイルの関数にまとめる（事例の取得は server.ts）。
// ブラウザから同一オリジンの /api/* を呼ぶ。解答はログに出さない。
import { getJSON } from "../exam1/api";
import { classifyScoreFailure, NETWORK_ERROR_MESSAGE, ScoreError } from "./scoreError";
import type { ScoringInput, ScoringResult, Usage } from "./types";

/** 本日の残り採点回数。取得できなければ null（採点の可否はサーバーが判定する）。 */
export async function getUsage(): Promise<Usage | null> {
  try {
    return await getJSON<Usage>("/api/me/usage");
  } catch {
    return null;
  }
}

/** エラーレスポンス（{"error":{"code"}}）のコード。読めなければ undefined。 */
async function errorCode(res: Response): Promise<string | undefined> {
  try {
    const body = (await res.json()) as { error?: { code?: unknown } };
    return typeof body.error?.code === "string" ? body.error.code : undefined;
  } catch {
    return undefined;
  }
}

/** AI で採点する。失敗したら ScoreError を投げる。 */
export async function scoreAnswer(input: ScoringInput): Promise<ScoringResult> {
  let res: Response;
  try {
    res = await fetch("/api/essay-answers", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ caseQuestionId: input.questionId, body: input.answer }),
    });
  } catch {
    throw new ScoreError("network", NETWORK_ERROR_MESSAGE);
  }
  if (!res.ok) {
    const code = await errorCode(res);
    const { kind, message } = classifyScoreFailure(res.status, code);
    throw new ScoreError(kind, message);
  }
  try {
    return (await res.json()) as ScoringResult;
  } catch {
    throw new ScoreError("failed", classifyScoreFailure(502).message);
  }
}
