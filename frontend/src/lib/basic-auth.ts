/** Basic 認証の ID とパスワード。両方が空でないときだけ認証を有効にする。 */
export type BasicAuthConfig = {
  user: string | undefined;
  password: string | undefined;
  /** BASIC_AUTH_DISABLED。"true" なら ID・パスワードがあっても認証をかけない */
  disabled?: string | undefined;
};

export function isBasicAuthEnabled(config: BasicAuthConfig): boolean {
  if (config.disabled?.trim().toLowerCase() === "true") return false;
  return Boolean(config.user) && Boolean(config.password);
}

/** 長さに依存せず、文字列の全バイトを比較する（早期リターンしない）。 */
export function safeEqual(a: string, b: string): boolean {
  const encoder = new TextEncoder();
  const x = encoder.encode(a);
  const y = encoder.encode(b);
  const length = Math.max(x.length, y.length);
  let diff = x.length ^ y.length;
  for (let i = 0; i < length; i++) {
    diff |= (x[i] ?? 0) ^ (y[i] ?? 0);
  }
  return diff === 0;
}

/** Authorization ヘッダーから ID とパスワードを取り出す。形式が不正なら null。 */
export function parseBasicAuthHeader(
  header: string | null | undefined,
): { user: string; password: string } | null {
  if (!header) return null;
  const match = /^Basic\s+(\S+)$/i.exec(header.trim());
  if (!match) return null;

  let decoded: string;
  try {
    const binary = atob(match[1]);
    const bytes = Uint8Array.from(binary, (c) => c.charCodeAt(0));
    decoded = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
  } catch {
    return null;
  }

  const index = decoded.indexOf(":");
  if (index < 0) return null;
  return { user: decoded.slice(0, index), password: decoded.slice(index + 1) };
}

/**
 * リクエストを通してよいかを判定する。
 * 認証が無効（未設定）なら常に true。
 */
export function isAuthorized(
  header: string | null | undefined,
  config: BasicAuthConfig,
): boolean {
  if (!isBasicAuthEnabled(config)) return true;
  const credentials = parseBasicAuthHeader(header);
  if (!credentials) return false;
  // 両方を必ず比較する（片方が不一致でも打ち切らない）
  const userOk = safeEqual(credentials.user, config.user ?? "");
  const passwordOk = safeEqual(credentials.password, config.password ?? "");
  return userOk && passwordOk;
}
