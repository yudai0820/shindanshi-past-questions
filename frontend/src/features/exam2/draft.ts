import { isOverLimit } from "./answer";

// 解答の下書きをブラウザの localStorage に保存する（サーバーには送らない）
// localStorage が使えない・壊れているときは何もせず、画面を壊さない
export type DraftStorage = Pick<Storage, "getItem" | "setItem" | "removeItem">;

export function draftKey(caseId: string, questionId: string): string {
  return `exam2-draft:${caseId}:${questionId}`;
}

// プライベートモードなどで localStorage に触れないときは null
export function getDraftStorage(): DraftStorage | null {
  try {
    return typeof window === "undefined" ? null : window.localStorage;
  } catch {
    return null;
  }
}

// 保存した下書きを返す。無い・字数の上限を超える・壊れた値は null
export function loadDraft(
  storage: DraftStorage | null,
  caseId: string,
  questionId: string,
  limit: number,
): string | null {
  if (!storage) return null;
  try {
    const value = storage.getItem(draftKey(caseId, questionId));
    if (typeof value !== "string" || value === "") return null;
    if (isOverLimit(value, limit)) return null;
    return value;
  } catch {
    return null;
  }
}

// 空文字なら下書きを消す
export function saveDraft(
  storage: DraftStorage | null,
  caseId: string,
  questionId: string,
  text: string,
): void {
  if (text === "") {
    clearDraft(storage, caseId, questionId);
    return;
  }
  if (!storage) return;
  try {
    storage.setItem(draftKey(caseId, questionId), text);
  } catch {
    // 容量超過・保存禁止でも解答の入力は続けられる
  }
}

export function clearDraft(
  storage: DraftStorage | null,
  caseId: string,
  questionId: string,
): void {
  if (!storage) return;
  try {
    storage.removeItem(draftKey(caseId, questionId));
  } catch {
    // 何もしない
  }
}
