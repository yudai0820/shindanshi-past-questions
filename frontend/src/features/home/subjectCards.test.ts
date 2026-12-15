import { describe, expect, it } from "vitest";
import { EXAM2_CASES, exam2CaseHref } from "./subjectCards";

describe("EXAM2_CASES", () => {
  it("事例Ⅰ〜Ⅳの4つ", () => {
    expect(EXAM2_CASES.map((c) => c.name)).toEqual(["事例Ⅰ", "事例Ⅱ", "事例Ⅲ", "事例Ⅳ"]);
  });
});

describe("exam2CaseHref", () => {
  it("事例の番号は 1 から", () => {
    expect(exam2CaseHref(0)).toBe("/exam2?case=1");
    expect(exam2CaseHref(3)).toBe("/exam2?case=4");
  });
});
