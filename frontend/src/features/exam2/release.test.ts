import { describe, expect, it } from "vitest";
import { isScoringReleased, scoringNotice } from "./release";

describe("採点のリリース予定", () => {
  it("予定があれば未リリースで、案内を返す", () => {
    expect(isScoringReleased("1/5 リリース予定")).toBe(false);
    expect(scoringNotice("1/5 リリース予定")).toBe("AI 採点は 1/5 リリース予定です");
  });

  it("undefined なら提供中で、案内は出ない", () => {
    expect(isScoringReleased(undefined)).toBe(true);
    expect(scoringNotice(undefined)).toBeNull();
  });
});
