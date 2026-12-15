// サーバー（Next.js のサーバーコンポーネント）から backend を呼ぶための、環境に依存しない部分。
// 本番は Vercel Services の service binding が BACKEND_URL を注入する。

export type BackendEnv = {
  BACKEND_URL?: string;
  BASIC_AUTH_USER?: string;
  BASIC_AUTH_PASSWORD?: string;
};

/** サーバーからの取得に失敗した（通信エラー・サーバーエラー・不正な応答） */
export class BackendError extends Error {}

/** backend の URL を組み立てる。BACKEND_URL 未設定ならローカルの backend。 */
export function backendURL(path: string, env: BackendEnv): string {
  const base = (env.BACKEND_URL || "http://localhost:8080").replace(/\/+$/, "");
  return `${base}${path}`;
}

/** Basic 認証が有効（ID・パスワードの両方が設定済み）のときだけ Authorization を付ける。 */
export function backendHeaders(env: BackendEnv): Record<string, string> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (env.BASIC_AUTH_USER && env.BASIC_AUTH_PASSWORD) {
    const token = Buffer.from(
      `${env.BASIC_AUTH_USER}:${env.BASIC_AUTH_PASSWORD}`,
      "utf-8",
    ).toString("base64");
    headers.Authorization = `Basic ${token}`;
  }
  return headers;
}

/** 404 のとき null を返す。それ以外の失敗は BackendError。 */
export async function fetchBackendJSON<T>(
  path: string,
  env: BackendEnv,
  fetchFn: typeof fetch = fetch,
): Promise<T | null> {
  let res: Response;
  try {
    res = await fetchFn(backendURL(path, env), {
      headers: backendHeaders(env),
    });
  } catch {
    throw new BackendError("通信に失敗しました");
  }
  if (res.status === 404) return null;
  if (!res.ok) throw new BackendError(`取得に失敗しました（${res.status}）`);
  try {
    return (await res.json()) as T;
  } catch {
    throw new BackendError("応答を読み取れませんでした");
  }
}
