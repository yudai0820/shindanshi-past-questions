// トップの年度選択シートのロジック（UI から切り出した関数）。
// シートは画面を移さず開く。開いているか・どの科目／事例を選んでいるかを1つの状態で持つ。
import { EXAM_TABS, type ExamTab } from "./examTabs";

export type SheetTarget =
  | { kind: "exam1"; subjectId: number }
  | { kind: "exam2"; caseNumber: number };

/** シートの状態。target が null なら閉じている */
export type YearSheetState = { target: SheetTarget | null };

export const SHEET_CLOSED: YearSheetState = { target: null };

export function openSheet(target: SheetTarget): YearSheetState {
  return { target };
}

export function closeSheet(): YearSheetState {
  return SHEET_CLOSED;
}

/**
 * トップが非表示になる（年度を選んで別の画面へ進む）ときのシートの状態。
 * cacheComponents で状態が残るため、戻ったときにシートが開いたままにならないよう閉じる。
 * すでに閉じているときは同じ状態を返す（無駄な再描画をしない）
 */
export function sheetOnHide(state: YearSheetState): YearSheetState {
  return isSheetOpen(state) ? SHEET_CLOSED : state;
}

export function isSheetOpen(state: YearSheetState): boolean {
  return state.target !== null;
}

/** カードが選択中（シートに表示中）か */
export function isTargetSelected(state: YearSheetState, target: SheetTarget): boolean {
  const t = state.target;
  if (!t) return false;
  if (t.kind === "exam1" && target.kind === "exam1") return t.subjectId === target.subjectId;
  if (t.kind === "exam2" && target.kind === "exam2") return t.caseNumber === target.caseNumber;
  return false;
}

/** タブをハッシュにしたもの。1次はハッシュなし */
export function hashForTab(tab: ExamTab): string {
  return tab === "exam2" ? "#exam2" : "";
}

/** ハッシュ（例：「#exam2」）から開くタブ。該当なしは 1次 */
export function tabFromHash(hash: string): ExamTab {
  const name = hash.replace(/^#/, "");
  return (EXAM_TABS as readonly string[]).includes(name) ? (name as ExamTab) : "exam1";
}
