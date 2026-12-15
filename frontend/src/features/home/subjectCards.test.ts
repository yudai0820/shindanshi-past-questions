import { describe, expect, it } from "vitest";
import {
  buildSubjectCards,
  parseSubjectParam,
  subjectCardState,
} from "./subjectCards";

const year = { year: 2024, yearLabel: "令和6年度", questionCount: 25 };

describe("subjectCardState", () => {
  it("取得中は loading", () => {
    expect(subjectCardState(undefined)).toBe("loading");
  });
  it("年度があれば available", () => {
    expect(subjectCardState([year])).toBe("available");
  });
  it("年度が空・科目なしは empty", () => {
    expect(subjectCardState([])).toBe("empty");
    expect(subjectCardState(null)).toBe("empty");
  });
});

describe("buildSubjectCards", () => {
  const subjects = [
    { id: 1, name: "経済学・経済政策", sortOrder: 1 },
    { id: 2, name: "財務・会計", sortOrder: 2 },
    { id: 3, name: "企業経営理論", sortOrder: 3 },
  ];
  it("問題がある科目だけ押せる", () => {
    const cards = buildSubjectCards(subjects, { 1: [year], 2: [] });
    expect(cards[0]).toMatchObject({
      state: "available",
      href: "/exam1?subject=1",
    });
    expect(cards[1]).toMatchObject({ state: "empty", href: null });
    expect(cards[2]).toMatchObject({ state: "loading", href: null });
  });
});

describe("parseSubjectParam", () => {
  it("正の整数だけ受け付ける", () => {
    expect(parseSubjectParam("3")).toBe(3);
    expect(parseSubjectParam("0")).toBeNull();
    expect(parseSubjectParam("abc")).toBeNull();
    expect(parseSubjectParam(undefined)).toBeNull();
    expect(parseSubjectParam(["1", "2"])).toBeNull();
  });
});
