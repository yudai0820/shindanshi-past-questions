<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->

## このリポジトリのデータ取得ルール

- `cacheComponents` が有効。変わらないデータは `src/features/<機能>/server.ts` の `"use cache"` 付き関数（`cacheLife("hours")`）で取得し、サーバーコンポーネントから props で渡す。クライアントの `useLoad` で取得しない
- backend の URL は `process.env.BACKEND_URL`（Vercel のバインディング）、未設定なら `http://localhost:8080`。Basic 認証の値を扱うファイルは `import "server-only"` を付ける
- ビルド時は backend に繋がらないので、取得する関数は先頭で `await connection()`（`next/server`）を呼び、失敗した表示を静的 HTML に焼き込まない
- `connection()` や `searchParams`・`params` を使う部分は `<Suspense>` で囲む
- 利用者ごとのデータ・解答の送信は、ブラウザから `/api/*` を呼ぶ
