import type { NextConfig } from "next";

// ローカル開発時だけ /api/* を Go のバックエンドに転送する。
// 本番（Vercel Services）では vercel.json のルーティングが /api/* を backend サービスに振り分けるため不要。
const isDev = process.env.NODE_ENV !== "production";
const apiBaseURL = process.env.API_BASE_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    if (!isDev) return [];
    return [
      {
        source: "/api/:path*",
        destination: `${apiBaseURL}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
