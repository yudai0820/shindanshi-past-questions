import { describe, expect, it, vi } from "vitest";
import { BackendError } from "./backend";
import {
  DEFAULT_BUILD_API_BASE_URL,
  fetchRequiredJSON,
  fetchStaticJSON,
  resolveDataSource,
  rethrowDuringBuild,
} from "./dataSource";

const build = { NEXT_PHASE: "phase-production-build" };

describe("resolveDataSource", () => {
  it("実行時は BACKEND_URL", () => {
    expect(resolveDataSource({ BACKEND_URL: "http://b" })).toMatchObject({
      kind: "api",
      env: { BACKEND_URL: "http://b" },
    });
  });
  it("Vercel のビルドは本番 API（既定の URL）", () => {
    const s = resolveDataSource({ ...build, VERCEL: "1", BACKEND_URL: "http://b" });
    expect(s).toMatchObject({ kind: "api", env: { BACKEND_URL: DEFAULT_BUILD_API_BASE_URL } });
  });
  it("BUILD_API_BASE_URL があればそれを使う", () => {
    const s = resolveDataSource({ ...build, BUILD_API_BASE_URL: "http://localhost:8080" });
    expect(s).toMatchObject({ kind: "api", env: { BACKEND_URL: "http://localhost:8080" } });
  });
  it("Vercel 以外で URL 未設定のビルドはダミー", () => {
    expect(resolveDataSource(build)).toEqual({ kind: "dummy" });
  });
});

describe("fetchStaticJSON / fetchRequiredJSON", () => {
  it("ダミーのデータを返す。無いパスは null", async () => {
    const fetchFn = vi.fn();
    const data = await fetchStaticJSON<{ subjects: unknown[] }>("/api/subjects", build, fetchFn);
    expect(data?.subjects).toHaveLength(1);
    expect(await fetchStaticJSON("/api/none", build, fetchFn)).toBeNull();
    expect(fetchFn).not.toHaveBeenCalled();
  });
  it("ビルド時に API の取得が失敗したら例外（ビルドが失敗する）", async () => {
    const env = { ...build, VERCEL: "1" };
    const down = vi.fn().mockRejectedValue(new Error("down"));
    await expect(fetchRequiredJSON("/api/subjects", env, down)).rejects.toBeInstanceOf(BackendError);
    const err500 = vi.fn().mockResolvedValue(new Response("", { status: 500 }));
    await expect(fetchRequiredJSON("/api/subjects", env, err500)).rejects.toBeInstanceOf(BackendError);
    const notFound = vi.fn().mockResolvedValue(new Response("", { status: 404 }));
    await expect(fetchRequiredJSON("/api/subjects", env, notFound)).rejects.toBeInstanceOf(BackendError);
  });
});

describe("rethrowDuringBuild", () => {
  it("ビルド中は例外を投げ直す（エラー画面を焼き込まない）", () => {
    const err = new BackendError("down");
    expect(() => rethrowDuringBuild(err, build)).toThrow(err);
  });
  it("実行時は何もしない", () => {
    expect(() => rethrowDuringBuild(new Error("down"), {})).not.toThrow();
  });
});
