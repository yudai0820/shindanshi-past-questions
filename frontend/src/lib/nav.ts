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

/** メニューの項目。release があれば未提供（押せない）として、その予定を表示する */
export type MenuItem = { label: string; href: string; release?: string };

// メニューにはアカウント関連だけを出す（試験の選択はトップのタブから）。どちらも 1/5 リリース予定（#48・#87）
export const MENU_ITEMS: readonly MenuItem[] = [
  { label: "ログイン", href: "/login", release: "1/5 リリース予定" },
  { label: "学習履歴", href: "/me", release: "1/5 リリース予定" },
];

/** 押せる（提供中の）項目か */
export function isAvailable(item: MenuItem): boolean {
  return item.release === undefined;
}

/** ヘッダー右上のログイン（ユーザーアイコン）の項目 */
export const LOGIN_ITEM: MenuItem =
  MENU_ITEMS.find((item) => item.href === "/login") ?? { label: "ログイン", href: "/login" };

/** 未提供の項目を押したときに出す案内。提供中なら null（そのままリンクとして動く） */
export function comingSoonNotice(item: MenuItem): string | null {
  return isAvailable(item) ? null : `${item.label}は ${item.release}です`;
}
