// 採点の失敗を、画面に出す文言と種類に直す。

import { SCORING_NOT_RELEASED_MESSAGE } from "./release";

export type ScoreErrorKind =
  | "rate_limited"
  | "failed"
  | "unavailable"
  | "not_released"
  | "invalid"
  | "network";

export class ScoreError extends Error {
  constructor(
    public kind: ScoreErrorKind,
    message: string,
  ) {
    super(message);
  }
}

/**
 * HTTP ステータス（と API のエラーコード）から、失敗の種類と利用者向けの文言を決める。
 * 503 は、コードが scoring_not_released なら未リリースの案内にする。
 */
export function classifyScoreFailure(
  status: number,
  code?: string,
): { kind: ScoreErrorKind; message: string } {
  if (status === 503 && code === "scoring_not_released") {
    return { kind: "not_released", message: SCORING_NOT_RELEASED_MESSAGE };
  }
  switch (status) {
    case 429:
      return {
        kind: "rate_limited",
        message: "本日の採点回数の上限に達しました。明日またお試しください。",
      };
    case 502:
      return {
        kind: "failed",
        message: "採点に失敗しました。解答は残っています。しばらくしてからもう一度お試しください。",
      };
    case 503:
      return { kind: "unavailable", message: "現在、採点を利用できません。しばらくしてからお試しください。" };
    case 400:
    case 413:
      return { kind: "invalid", message: "解答の内容を確認してください。" };
    default:
      return {
        kind: "failed",
        message: "採点できませんでした。しばらくしてからもう一度お試しください。",
      };
  }
}

export const NETWORK_ERROR_MESSAGE = "通信に失敗しました。接続を確認して、もう一度お試しください。";
