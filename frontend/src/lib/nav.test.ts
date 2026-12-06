import { describe, expect, it } from "vitest";
import { isCurrent } from "./nav";

describe("isCurrent", () => {
  it("配下のパスも現在地として扱う", () => {
    expect(isCurrent("/exam1/3/2025", "/exam1")).toBe(true);
    expect(isCurrent("/exam1", "/exam1")).toBe(true);
  });
  it("前方一致だけでは現在地にしない", () => {
    expect(isCurrent("/exam10", "/exam1")).toBe(false);
    expect(isCurrent("/", "/exam1")).toBe(false);
  });
});
