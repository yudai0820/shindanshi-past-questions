import { describe, expect, it } from "vitest";
import { canScore, countChars, isOverLimit } from "./answer";

describe("countChars", () => {
  it("改行を除いて数える", () => {
    expect(countChars("あい\nうえ\r\nお")).toBe(5);
  });
  it("絵文字は1字", () => {
    expect(countChars("😀あ")).toBe(2);
    expect(countChars("👨‍👩‍👧")).toBe(1);
  });
  it("空は0", () => {
    expect(countChars("")).toBe(0);
  });
});

describe("canScore / isOverLimit", () => {
  it("空は採点できない", () => {
    expect(canScore("", 100)).toBe(false);
    expect(canScore("\n", 100)).toBe(false);
  });
  it("制限ちょうどは可、超えたら不可", () => {
    expect(canScore("あ".repeat(100), 100)).toBe(true);
    expect(canScore("あ".repeat(101), 100)).toBe(false);
    expect(isOverLimit("あ".repeat(101), 100)).toBe(true);
    expect(isOverLimit("あ".repeat(100), 100)).toBe(false);
  });
});
