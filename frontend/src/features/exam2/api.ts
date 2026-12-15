// 2次の事例・採点の API 呼び出しは、このファイルの関数にまとめる。
// ブラウザから同一オリジンの /api/* を呼ぶ。解答・与件文はログに出さない。
import { getJSON, ApiError } from "../exam1/api";
import {
  sortCases,
  toCaseData,
  toCaseSummary,
  type ApiCaseDetail,
  type ApiCaseSummary,
} from "./convert";
import { classifyScoreFailure, NETWORK_ERROR_MESSAGE, ScoreError } from "./scoreError";
import type { CaseData, CaseSummary, ScoringInput, ScoringResult, Usage } from "./types";

export async function getCases(): Promise<CaseSummary[]> {
  const data = await getJSON<{ cases: ApiCaseSummary[] }>("/api/cases");
  return sortCases((data?.cases ?? []).map(toCaseSummary));
}

/** 事例の与件文と設問。存在しない事例は null。 */
export async function getCase(caseId: string): Promise<CaseData | null> {
  const data = await getJSON<ApiCaseDetail>(`/api/cases/${caseId}`);
  if (!data) return null;
  try {
    return toCaseData(data);
  } catch {
    throw new ApiError("事例データが不正です");
  }
}

/** 本日の残り採点回数。取得できなければ null（採点の可否はサーバーが判定する）。 */
export async function getUsage(): Promise<Usage | null> {
  try {
    return await getJSON<Usage>("/api/me/usage");
  } catch {
    return null;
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
    const { kind, message } = classifyScoreFailure(res.status);
    throw new ScoreError(kind, message);
  }
  try {
    return (await res.json()) as ScoringResult;
  } catch {
    throw new ScoreError("failed", classifyScoreFailure(502).message);
  }
}
