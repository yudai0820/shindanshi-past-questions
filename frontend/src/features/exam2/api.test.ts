import { afterEach, describe, expect, it, vi } from "vitest";
import { getCase, getUsage, scoreAnswer } from "./api";
import { ScoreError } from "./scoreError";

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status }));
  vi.stubGlobal("fetch", fn);
  return fn;
}

afterEach(() => vi.unstubAllGlobals());

describe("scoreAnswer", () => {
  const input = { questionId: "q1", answer: "解答" };

  it("設問 ID と解答を送り、結果を返す", async () => {
    const result = { score: 10, maxScore: 20, criteria: [], comment: "c", hints: [] };
    const fn = mockFetch(201, result);
    await expect(scoreAnswer(input)).resolves.toEqual(result);
    const [url, init] = fn.mock.calls[0];
    expect(url).toBe("/api/essay-answers");
    expect(JSON.parse(init.body)).toEqual({ caseQuestionId: "q1", body: "解答" });
  });

  it.each([
    [429, "rate_limited"],
    [502, "failed"],
    [503, "unavailable"],
  ])("%i は %s の ScoreError", async (status, kind) => {
    mockFetch(status, { error: { code: "x", message: "m" } });
    await expect(scoreAnswer(input)).rejects.toMatchObject({ kind });
  });

  it("通信エラーは network", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("fail")));
    const err = await scoreAnswer(input).catch((e) => e);
    expect(err).toBeInstanceOf(ScoreError);
    expect(err.kind).toBe("network");
  });
});

describe("getCase / getUsage", () => {
  it("存在しない事例は null", async () => {
    mockFetch(404, { error: { code: "not_found", message: "m" } });
    await expect(getCase("c1")).resolves.toBeNull();
  });
  it("回数を取得できなければ null", async () => {
    mockFetch(500, {});
    await expect(getUsage()).resolves.toBeNull();
  });
  it("回数を返す", async () => {
    mockFetch(200, { remainingToday: 4, limitPerDay: 5 });
    await expect(getUsage()).resolves.toEqual({ remainingToday: 4, limitPerDay: 5 });
  });
});
