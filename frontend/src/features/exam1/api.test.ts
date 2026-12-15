import { afterEach, describe, expect, it, vi } from "vitest";
import { saveAnswer } from "./api";

afterEach(() => vi.unstubAllGlobals());

describe("saveAnswer", () => {
  it("questionId と choiceLabel だけを POST /api/answers に送る", async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true });
    vi.stubGlobal("fetch", fetchMock);
    expect(await saveAnswer("q1", "ア")).toBe(true);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/answers");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({
      questionId: "q1",
      choiceLabel: "ア",
    });
  });

  it("サーバーエラーでも例外を投げず false を返す", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue({ ok: false }));
    expect(await saveAnswer("q1", "ア")).toBe(false);
  });

  it("通信エラーでも例外を投げず false を返す", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("x")));
    expect(await saveAnswer("q1", "ア")).toBe(false);
  });
});
