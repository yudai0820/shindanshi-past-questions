// 変わらないデータ（科目・年度・問題・事例）の取得元を決め、取得する。
// ビルド時（静的生成）は公開中の本番 API から取得し、失敗したらビルドを失敗させる（空のページを焼き込まない）。
// Vercel 以外で BUILD_API_BASE_URL が未設定のビルド（CI など）は、リポジトリ内のダミーのデータを使う。
// 実行時は BACKEND_URL（service binding）から取得する。
import { BackendError, fetchBackendJSON, type BackendEnv } from "./backend";
import { DUMMY_RESPONSES } from "./dummyData";

export const DEFAULT_BUILD_API_BASE_URL = "https://shindanshi-past-questions.vercel.app";

// process.env をそのまま渡せるように、任意の文字列キーを受け付ける
export type DataSourceEnv = Record<string, string | undefined> & {
  BACKEND_URL?: string;
  BASIC_AUTH_USER?: string;
  BASIC_AUTH_PASSWORD?: string;
  NEXT_PHASE?: string;
  VERCEL?: string;
  BUILD_API_BASE_URL?: string;
};

export type DataSource =
  | { kind: "dummy" }
  | { kind: "api"; env: BackendEnv };

export function isBuildPhase(env: DataSourceEnv): boolean {
  return env.NEXT_PHASE === "phase-production-build";
}

export function resolveDataSource(env: DataSourceEnv): DataSource {
  const auth = {
    BASIC_AUTH_USER: env.BASIC_AUTH_USER,
    BASIC_AUTH_PASSWORD: env.BASIC_AUTH_PASSWORD,
  };
  if (!isBuildPhase(env)) {
    return { kind: "api", env: { BACKEND_URL: env.BACKEND_URL, ...auth } };
  }
  const buildBase = env.BUILD_API_BASE_URL?.trim();
  if (buildBase) {
    return { kind: "api", env: { BACKEND_URL: buildBase, ...auth } };
  }
  if (env.VERCEL === "1") {
    return { kind: "api", env: { BACKEND_URL: DEFAULT_BUILD_API_BASE_URL, ...auth } };
  }
  return { kind: "dummy" };
}

/**
 * 取得元から JSON を取得する。存在しなければ null。
 * 通信・サーバーエラーは BackendError（ビルド中ならビルドが失敗する）。
 */
export async function fetchStaticJSON<T>(
  path: string,
  env: DataSourceEnv,
  fetchFn: typeof fetch = fetch,
): Promise<T | null> {
  const source = resolveDataSource(env);
  if (source.kind === "dummy") {
    return (DUMMY_RESPONSES[path] as T | undefined) ?? null;
  }
  return fetchBackendJSON<T>(path, source.env, fetchFn);
}

/** 一覧など、存在するはずのデータ。null（404）も取得失敗として扱う。 */
export async function fetchRequiredJSON<T>(
  path: string,
  env: DataSourceEnv,
  fetchFn: typeof fetch = fetch,
): Promise<T> {
  const data = await fetchStaticJSON<T>(path, env, fetchFn);
  if (data === null) throw new BackendError("取得に失敗しました（404）");
  return data;
}

/**
 * 画面側で取得失敗を捕まえたときに呼ぶ。ビルド中なら例外をそのまま投げ直してビルドを失敗させる
 * （エラー表示の画面を静的に焼き込まない）。実行時は何もしない（呼び出し側がエラー表示を返す）。
 */
export function rethrowDuringBuild(
  err: unknown,
  env: DataSourceEnv = process.env,
): void {
  if (isBuildPhase(env)) throw err;
}
