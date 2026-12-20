import { describe, expect, it } from "vitest";
import { clearDraft, draftKey, loadDraft, saveDraft, type DraftStorage } from "./draft";

function fakeStorage(
  init: Record<string, string> = {},
): DraftStorage & { data: Record<string, string> } {
  const data = { ...init };
  return {
    data,
    getItem: (k) => (k in data ? data[k] : null),
    setItem: (k, v) => {
      data[k] = v;
    },
    removeItem: (k) => {
      delete data[k];
    },
  };
}

const broken: DraftStorage = {
  getItem: () => {
    throw new Error("denied");
  },
  setItem: () => {
    throw new Error("denied");
  },
  removeItem: () => {
    throw new Error("denied");
  },
};

describe("draft", () => {
  it("キーは事例IDと設問ID", () => {
    expect(draftKey("c1", "q1")).toBe("exam2-draft:c1:q1");
  });

  it("保存した下書きを読み込める", () => {
    const s = fakeStorage();
    saveDraft(s, "c1", "q1", "解答です");
    expect(s.data["exam2-draft:c1:q1"]).toBe("解答です");
    expect(loadDraft(s, "c1", "q1", 80)).toBe("解答です");
  });

  it("無い下書きは null", () => {
    expect(loadDraft(fakeStorage(), "c1", "q1", 80)).toBeNull();
  });

  it("字数の上限を超える値は読み込まない", () => {
    const s = fakeStorage({ [draftKey("c1", "q1")]: "あいうえお" });
    expect(loadDraft(s, "c1", "q1", 4)).toBeNull();
    expect(loadDraft(s, "c1", "q1", 5)).toBe("あいうえお");
  });

  it("壊れた値（空文字）は読み込まない", () => {
    const s = fakeStorage({ [draftKey("c1", "q1")]: "" });
    expect(loadDraft(s, "c1", "q1", 80)).toBeNull();
  });

  it("空文字を保存すると下書きを消す", () => {
    const s = fakeStorage();
    saveDraft(s, "c1", "q1", "あ");
    saveDraft(s, "c1", "q1", "");
    expect(s.data).toEqual({});
  });

  it("削除できる", () => {
    const s = fakeStorage();
    saveDraft(s, "c1", "q1", "あ");
    clearDraft(s, "c1", "q1");
    expect(loadDraft(s, "c1", "q1", 80)).toBeNull();
  });

  it("設問・事例ごとに別々に保存する", () => {
    const s = fakeStorage();
    saveDraft(s, "c1", "q1", "A");
    saveDraft(s, "c1", "q2", "B");
    saveDraft(s, "c2", "q1", "C");
    expect(loadDraft(s, "c1", "q2", 80)).toBe("B");
    expect(loadDraft(s, "c2", "q1", 80)).toBe("C");
  });

  it("localStorage が使えなくても例外を出さない", () => {
    expect(() => saveDraft(broken, "c1", "q1", "あ")).not.toThrow();
    expect(() => clearDraft(broken, "c1", "q1")).not.toThrow();
    expect(loadDraft(broken, "c1", "q1", 80)).toBeNull();
    expect(() => saveDraft(null, "c1", "q1", "あ")).not.toThrow();
    expect(loadDraft(null, "c1", "q1", 80)).toBeNull();
  });
});
