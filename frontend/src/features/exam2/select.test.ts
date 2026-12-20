import { describe, expect, it } from "vitest";
import { CASE_NUMBERS, casesByNumber, parseCaseNumber } from "./select";
import type { CaseSummary } from "./types";

function summary(id: string, number: number, year: number): CaseSummary {
  return { id, number, year, yearLabel: `${year}`, name: `事例${number}`, title: "" };
}

describe("parseCaseNumber", () => {
  it("1〜4 を数値にする", () => {
    expect(CASE_NUMBERS.map((n) => parseCaseNumber(String(n)))).toEqual([1, 2, 3, 4]);
  });
  it("それ以外は null", () => {
    for (const v of ["0", "5", "01", "1a", "", "-1", "１"]) {
      expect(parseCaseNumber(v)).toBeNull();
    }
  });
});

describe("casesByNumber", () => {
  it("指定した事例だけを新しい年度から並べる", () => {
    const cases = [summary("a", 1, 2024), summary("b", 2, 2025), summary("c", 1, 2025)];
    expect(casesByNumber(cases, 1).map((c) => c.id)).toEqual(["c", "a"]);
    expect(casesByNumber(cases, 3)).toEqual([]);
  });
});
