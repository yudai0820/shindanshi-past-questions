// ナビの href が現在のパスに該当するか（配下のパスも現在地として扱う）
export function isCurrent(pathname: string, href: string): boolean {
  return pathname === href || pathname.startsWith(`${href}/`);
}

// ハンバーガーメニューの開閉の状態
export type MenuState = { open: boolean };

export const MENU_CLOSED: MenuState = { open: false };

export function toggleMenu(state: MenuState): MenuState {
  return { open: !state.open };
}

/** メニューの項目を押したら閉じる。 */
export function closeMenu(): MenuState {
  return MENU_CLOSED;
}

/** ボタンの aria-label（開いているときは閉じる操作を表す）。 */
export function menuButtonLabel(state: MenuState): string {
  return state.open ? "メニューを閉じる" : "メニューを開く";
}
