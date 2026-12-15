// 採点の失敗を、画面に出す文言と種類に直す。

export type ScoreErrorKind = "rate_limited" | "failed" | "unavailable" | "invalid" | "network";

export class ScoreError extends Error {
  constructor(
    public kind: ScoreErrorKind,
    message: string,
  ) {
    super(message);
  }
}

/** HTTP ステータスから、失敗の種類と利用者向けの文言を決める。 */
export function classifyScoreFailure(status: number): { kind: ScoreErrorKind; message: string } {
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
