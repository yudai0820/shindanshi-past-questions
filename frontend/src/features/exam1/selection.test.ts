import { describe, expect, it } from "vitest";
import { findSubject, mobileView } from "./selection";

const subjects = [
  { id: 1, name: "経済学・経済政策", sortOrder: 1 },
  { id: 2, name: "財務・会計", sortOrder: 2 },
];

describe("mobileView", () => {
  it("科目が未選択なら科目一覧、選択済みなら年度一覧", () => {
    expect(mobileView(null)).toBe("subjects");
    expect(mobileView(1)).toBe("years");
  });
});

describe("findSubject", () => {
  it("選択中の科目を返す。なければ null", () => {
    expect(findSubject(subjects, 2)?.name).toBe("財務・会計");
    expect(findSubject(subjects, 9)).toBeNull();
    expect(findSubject(subjects, null)).toBeNull();
  });
});
