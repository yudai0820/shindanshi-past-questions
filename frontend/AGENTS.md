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

- `cacheComponents` が有効。変わらないデータ（科目・年度・問題・事例）のページはビルド時に静的生成（SSG）する。取得は `src/features/<機能>/server.ts` の `"use cache"` 付き関数（`cacheLife("max")`）で行い、サーバーコンポーネントから props で渡す。クライアントの `useLoad` で取得しない。データの更新は再デプロイで反映する
- 動的ルートは `generateStaticParams` ですべての科目×年度・事例を返す（取得は `server.ts` の `get*Params`）。`connection()` と `searchParams` は使わない（静的にならない）。選択状態は URL のパスで表す。存在しないものは `notFound()`
- 取得元は `src/lib/dataSource.ts` の1か所で切り替える。ビルド時：Vercel（`VERCEL=1`）または `BUILD_API_BASE_URL` 設定時は本番 API（未設定なら `https://shindanshi-past-questions.vercel.app`、失敗したらビルドを失敗させる）、それ以外（CI）はダミーのデータ（`src/lib/dummyData.ts`）。実行時は `process.env.BACKEND_URL`（Vercel のバインディング）、未設定なら `http://localhost:8080`。Basic 認証の値を扱うファイルは `import "server-only"` を付ける
- `params` を使う部分や `usePathname` を使う `AppHeader` は `<Suspense>` で囲む
- 利用者ごとのデータ・解答の送信は、ブラウザから `/api/*` を呼ぶ
