import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";
import { isAuthorized } from "@/lib/basic-auth";

// 全ページに Basic 認証をかける。
// BASIC_AUTH_USER・BASIC_AUTH_PASSWORD の両方が設定されているときだけ有効。BASIC_AUTH_DISABLED=true なら無効。
// /api/* は Vercel が backend に直接転送するため、backend 側でも別にチェックしている。
export function proxy(request: NextRequest) {
  const ok = isAuthorized(request.headers.get("authorization"), {
    user: process.env.BASIC_AUTH_USER,
    password: process.env.BASIC_AUTH_PASSWORD,
    disabled: process.env.BASIC_AUTH_DISABLED,
  });
  if (ok) return NextResponse.next();

  return new NextResponse("認証が必要です", {
    status: 401,
    headers: {
      "WWW-Authenticate": 'Basic realm="shindanshi", charset="UTF-8"',
      "Content-Type": "text/plain; charset=utf-8",
    },
  });
}

export const config = {
  // 静的ファイル（_next/static・_next/image・favicon など）は除外する
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
