import { describe, expect, it, vi } from "vitest";
import {
  BackendError,
  backendHeaders,
  backendURL,
  fetchBackendJSON,
} from "./backend";

describe("backendURL", () => {
  it("未設定ならローカルの backend", () => {
    expect(backendURL("/api/subjects", {})).toBe(
      "http://localhost:8080/api/subjects",
    );
  });
  it("末尾のスラッシュを重ねない", () => {
    expect(
      backendURL("/api/subjects", { BACKEND_URL: "https://b.example/" }),
    ).toBe("https://b.example/api/subjects");
  });
});

describe("backendHeaders", () => {
  it("両方設定されているときだけ Authorization を付ける", () => {
    const h = backendHeaders({ BASIC_AUTH_USER: "u", BASIC_AUTH_PASSWORD: "p" });
    expect(h.Authorization).toBe(`Basic ${btoa("u:p")}`);
    expect(backendHeaders({ BASIC_AUTH_USER: "u" }).Authorization).toBeUndefined();
    expect(backendHeaders({}).Authorization).toBeUndefined();
  });
});

describe("fetchBackendJSON", () => {
  const respond = (body: unknown, status = 200) =>
    vi.fn().mockResolvedValue({
      ok: status < 400,
      status,
      json: async () => body,
    });

  it("JSON を返し、認証ヘッダー付きで呼ぶ", async () => {
    const f = respond({ a: 1 });
    const env = { BASIC_AUTH_USER: "u", BASIC_AUTH_PASSWORD: "p" };
    expect(
      await fetchBackendJSON("/api/x", env, f as unknown as typeof fetch),
    ).toEqual({ a: 1 });
    const [url, init] = f.mock.calls[0];
    expect(url).toBe("http://localhost:8080/api/x");
    expect(init.headers.Authorization).toBeDefined();
  });
  it("404 は null", async () => {
    const f = respond({}, 404) as unknown as typeof fetch;
    expect(await fetchBackendJSON("/api/x", {}, f)).toBeNull();
  });
  it("500 と通信エラーは BackendError", async () => {
    const f500 = respond({}, 500) as unknown as typeof fetch;
    await expect(fetchBackendJSON("/api/x", {}, f500)).rejects.toThrow(
      BackendError,
    );
    const fErr = vi.fn().mockRejectedValue(new TypeError("x")) as unknown as typeof fetch;
    await expect(fetchBackendJSON("/api/x", {}, fErr)).rejects.toThrow(
      BackendError,
    );
  });
});
