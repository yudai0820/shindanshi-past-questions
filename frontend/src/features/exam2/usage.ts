// 採点回数と、採点ボタンの押せる・押せないを決めるロジック。
import { canScore } from "./answer";
import { isScoringReleased } from "./release";
import type { Usage } from "./types";

export const LIMIT_REACHED_MESSAGE =
  "本日の採点回数の上限に達しました。明日またお試しください。";

export type ScoreAvailability =
  | { canScore: true }
  | { canScore: false; reason: string | null };

/**
 * 「AI で採点する」を押せるか。
 * usage が null のとき（取得前・取得失敗）は回数で止めず、サーバーの判定に任せる。
 */
export function scoreAvailability(
  usage: Usage | null,
  text: string,
  limit: number,
  release: string | undefined,
): ScoreAvailability {
  // 未リリースの間は、案内を別に出すので理由は返さない
  if (!isScoringReleased(release)) return { canScore: false, reason: null };
  if (usage !== null && usage.remainingToday <= 0) {
    return { canScore: false, reason: LIMIT_REACHED_MESSAGE };
  }
  if (!canScore(text, limit)) return { canScore: false, reason: null };
  return { canScore: true };
}

/** 残り回数の表示。取得できていないときは null。 */
export function remainingText(usage: Usage | null): string | null {
  if (usage === null) return null;
  return `本日の残り採点回数：${Math.max(0, usage.remainingToday)}回（1日${usage.limitPerDay}回まで）`;
}

/** 採点を1回使ったあとの表示用の回数（再取得できなかったとき用）。 */
export function consumeOne(usage: Usage | null): Usage | null {
  if (usage === null) return null;
  return { ...usage, remainingToday: Math.max(0, usage.remainingToday - 1) };
}

/** 429（上限到達）を受け取ったときの回数。 */
export function exhausted(usage: Usage | null): Usage {
  return { remainingToday: 0, limitPerDay: usage?.limitPerDay ?? 0 };
}
