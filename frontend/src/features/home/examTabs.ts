// トップの「1次試験／2次試験」切り替えのロジック（UI から切り出した関数）
export const EXAM_TABS = ["exam1", "exam2"] as const;
export type ExamTab = (typeof EXAM_TABS)[number];

export const EXAM_TAB_LABELS: Record<ExamTab, string> = {
  exam1: "1次試験",
  exam2: "2次試験",
};

/** スワイプとみなす横方向の最小移動量（px） */
export const SWIPE_MIN_DISTANCE = 50;

/** タブの並びで、現在から offset だけ動いたタブ。端では止まる */
export function moveTab(current: ExamTab, offset: number): ExamTab {
  const i = EXAM_TABS.indexOf(current) + offset;
  return EXAM_TABS[Math.min(Math.max(i, 0), EXAM_TABS.length - 1)];
}

/** キーボード操作（矢印・Home・End）で選ばれるタブ。対象外のキーは null */
export function tabFromKey(current: ExamTab, key: string): ExamTab | null {
  switch (key) {
    case "ArrowRight":
      return moveTab(current, 1);
    case "ArrowLeft":
      return moveTab(current, -1);
    case "Home":
      return EXAM_TABS[0];
    case "End":
      return EXAM_TABS[EXAM_TABS.length - 1];
    default:
      return null;
  }
}

/**
 * スワイプ後のタブ。左へスワイプ（dx < 0）で次、右へスワイプで前。
 * 横の移動量が足りない、または縦の移動の方が大きい（スクロール）場合は切り替えない
 */
export function tabAfterSwipe(current: ExamTab, dx: number, dy: number): ExamTab {
  if (Math.abs(dx) < SWIPE_MIN_DISTANCE || Math.abs(dx) <= Math.abs(dy)) return current;
  return moveTab(current, dx < 0 ? 1 : -1);
}
