import { describe, expect, it } from "vitest";
import {
  isAuthorized,
  isBasicAuthEnabled,
  parseBasicAuthHeader,
  safeEqual,
} from "./basic-auth";

const config = { user: "owner", password: "secret" };

function header(user: string, password: string): string {
  const bytes = new TextEncoder().encode(`${user}:${password}`);
  return `Basic ${btoa(String.fromCharCode(...bytes))}`;
}

describe("isBasicAuthEnabled", () => {
  it("両方が設定されているときだけ有効", () => {
    expect(isBasicAuthEnabled(config)).toBe(true);
    expect(isBasicAuthEnabled({ user: "a", password: undefined })).toBe(false);
    expect(isBasicAuthEnabled({ user: undefined, password: "b" })).toBe(false);
    expect(isBasicAuthEnabled({ user: "", password: "" })).toBe(false);
  });
  it("disabled が true なら無効（false などは無視）", () => {
    expect(isBasicAuthEnabled({ ...config, disabled: "true" })).toBe(false);
    expect(isBasicAuthEnabled({ ...config, disabled: " TRUE " })).toBe(false);
    expect(isBasicAuthEnabled({ ...config, disabled: "false" })).toBe(true);
    expect(isBasicAuthEnabled({ ...config, disabled: "" })).toBe(true);
  });
});

describe("safeEqual", () => {
  it("同じ文字列は true、違う文字列・長さが違う文字列は false", () => {
    expect(safeEqual("abc", "abc")).toBe(true);
    expect(safeEqual("abc", "abd")).toBe(false);
    expect(safeEqual("abc", "abcd")).toBe(false);
    expect(safeEqual("", "a")).toBe(false);
  });
});

describe("parseBasicAuthHeader", () => {
  it("ID とパスワードを取り出す（パスワードに : を含んでもよい）", () => {
    expect(parseBasicAuthHeader(header("u", "p:w"))).toEqual({
      user: "u",
      password: "p:w",
    });
  });

  it("日本語も扱える", () => {
    expect(parseBasicAuthHeader(header("ユーザー", "パス"))).toEqual({
      user: "ユーザー",
      password: "パス",
    });
  });

  it("不正な形式は null", () => {
    expect(parseBasicAuthHeader(null)).toBeNull();
    expect(parseBasicAuthHeader("")).toBeNull();
    expect(parseBasicAuthHeader("Bearer abc")).toBeNull();
    expect(parseBasicAuthHeader("Basic !!!")).toBeNull();
    expect(parseBasicAuthHeader(`Basic ${btoa("nocolon")}`)).toBeNull();
  });
});

describe("isAuthorized", () => {
  it("正しい認証情報なら true", () => {
    expect(isAuthorized(header("owner", "secret"), config)).toBe(true);
  });

  it("ヘッダーなしは false", () => {
    expect(isAuthorized(null, config)).toBe(false);
  });

  it("誤った ID・パスワードは false", () => {
    expect(isAuthorized(header("owner", "wrong"), config)).toBe(false);
    expect(isAuthorized(header("other", "secret"), config)).toBe(false);
  });

  it("環境変数が未設定なら認証なしで true", () => {
    expect(isAuthorized(null, { user: undefined, password: undefined })).toBe(
      true,
    );
    expect(isAuthorized(null, { user: "owner", password: "" })).toBe(true);
  });
});
