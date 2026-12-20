// AI 採点のリリース予定。メニュー（lib/nav.ts の MENU_ITEMS）と同じく、ここ1か所で採点を戻せる。
// undefined にすると、採点ボタン・残り回数の表示が今までどおりになる（バックエンドの SCORING_DISABLED も外す）

/** 未リリースの間の予定。undefined なら提供中 */
export const SCORING_RELEASE: string | undefined = "1/5 リリース予定";

/** 採点が提供中か */
export function isScoringReleased(release: string | undefined): boolean {
  return release === undefined;
}

/** 未リリースの案内文。提供中なら null */
export function scoringNotice(release: string | undefined): string | null {
  return release === undefined ? null : `AI 採点は ${release}です`;
}

/** バックエンドが scoring_not_released を返したときの案内（予定の定数に関わらず出す） */
export const SCORING_NOT_RELEASED_MESSAGE = "AI 採点は 1/5 リリース予定です";
