import { describe, expect, it } from "vitest";
import {
  accuracyRate,
  hasNoAnswers,
  isBelowCutoff,
  toSubjectStats,
} from "./stats";

describe("accuracyRate", () => {
  it("解答がなければ null", () => {
    expect(accuracyRate(0, 0)).toBeNull();
  });
  it("正答率を整数％で返す（切り捨て）", () => {
    expect(accuracyRate(10, 7)).toBe(70);
    expect(accuracyRate(3, 1)).toBe(33);
    expect(accuracyRate(3, 2)).toBe(66);
    expect(accuracyRate(5, 5)).toBe(100);
    expect(accuracyRate(5, 0)).toBe(0);
  });
});

describe("isBelowCutoff", () => {
  it("40% 未満は要注意", () => {
    expect(isBelowCutoff(10, 3)).toBe(true);
    expect(isBelowCutoff(5, 0)).toBe(true);
  });
  it("ちょうど 40% は要注意にしない", () => {
    expect(isBelowCutoff(10, 4)).toBe(false);
    expect(isBelowCutoff(5, 2)).toBe(false);
  });
  it("39.9% は要注意（切り捨てで 39 になる境界）", () => {
    expect(isBelowCutoff(1000, 399)).toBe(true);
  });
  it("解答がない科目は判定しない", () => {
    expect(isBelowCutoff(0, 0)).toBe(false);
  });
});

describe("hasNoAnswers", () => {
  const s = (answered: number) =>
    toSubjectStats({ subject_id: 1, name: "a", answered, correct: 0 });
  it("すべて 0 件なら true、空配列も true", () => {
    expect(hasNoAnswers([s(0), s(0)])).toBe(true);
    expect(hasNoAnswers([])).toBe(true);
  });
  it("1 科目でも解答があれば false", () => {
    expect(hasNoAnswers([s(0), s(2)])).toBe(false);
  });
});

describe("toSubjectStats", () => {
  it("API の形式を画面用に変換する", () => {
    expect(
      toSubjectStats({ subject_id: 2, name: "財務", answered: 4, correct: 3 }),
    ).toEqual({ subjectId: 2, name: "財務", answered: 4, correct: 3 });
  });
});
