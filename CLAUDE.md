# 診断士 過去問トレーニング

中小企業診断士 第1次試験の過去問アプリ。アプリ開発講座の卒業制作（提出期限 2027-01-24）。
要件・アーキテクチャは `docs/design.md` を参照。画面の見た目のルール（色・文字サイズ・余白・コンポーネントの使い分け）は `docs/ui.md` を参照し、フロントエンドの実装では必ず従う。

## 構成
- `frontend/`：Next.js 16（App Router）+ TypeScript + Tailwind CSS 4。Next.js 固有のルールは `frontend/AGENTS.md` を参照
- `backend/`：Go 1.27、標準 `net/http`（Gin は使わない）、`pgx` v5（`database/sql` 経由）
- DB：Postgres（本番 Supabase、ローカル docker-compose）。マイグレーションは `backend/db/migrations`（golang-migrate）
- 本番：Vercel Services。`vercel.json` で `/api/*` を backend、それ以外を frontend に振り分ける。backend には `/api/...` のパスのまま届く
- API 仕様：`openapi.yaml` が正。API を変えるときは先に `openapi.yaml` を更新する

## 開発ルール
- 1 Issue = 1 ブランチ = 1 PR。PR 本文に `Closes #<番号>`。ブランチ名は、実装エージェントは GitHub Actions が作る `claude/issue-<番号>-...`、計画エージェントは `feature/<番号>-<英語の短い概要>`
- Issue の受け入れ条件がこの作業のゴール。仕様があいまいなら推測で進めず、Issue / PR にコメントで質問する
- PR 本文には、受け入れ条件ごとの対応状況と、マージ後に本番で確認できる画面・手順を書く（Vercel のプレビュー環境は使わない。デプロイは `main` のみ）
- `main` のマージは計画エージェント（claude.ai のチャット）が行う。条件：CI 成功、かつレビューエージェントの必須指摘がないこと。Approve は不要
- PR 本文・Issue の完了条件に「CI が通っている」の項目は書かない（CI 成功はブランチ保護でマージの前提条件になっており、マージできた時点で保証される）
- `main` には直接コミットしない
- `.github/workflows/` の変更は実装エージェントの権限では push できない。必要な場合は PR 本文に差分を書き、計画エージェントが反映する
- シェルのコマンドは `&&` などでつながず1つずつ実行する。ディレクトリは `go -C backend ...` / `npm --prefix frontend ...` で指定する
- Go のエラーは `fmt.Errorf("...: %w", err)` でラップし、`errors.Is` / `errors.As` で判定する
- ハンドラは `internal/handler`、DB アクセスは `internal/store` に置く。ハンドラはインターフェース経由で store を使い、テストではフェイクに差し替える
- API のエラーレスポンスは `{"error": {"code", "message"}}` 形式
- マイグレーションは後方互換で書く（列の削除・改名をしない）。追加したら `.down.sql` も書く
- 新しいテーブルを作ったら、同じマイグレーションで `ALTER TABLE ... ENABLE ROW LEVEL SECURITY;` を必ず書く（Supabase の Data API から読まれないようにするため）
- 利用者を区別するID（ゲストID・ユーザーID）は Cookie またはトークンからサーバー側で取り出す。リクエストのボディやクエリで受け取ったIDを信用しない
- リクエストボディは `http.MaxBytesReader` でサイズを制限し、入力値は必ず検証する
- Claude API のキーなど秘密情報はバックエンドの環境変数だけに置き、フロントやログに出さない
- ブラウザからの API 呼び出しは同一オリジンの `/api/*` を使う（ローカルは next.config.ts の rewrites、本番は Vercel が転送）
- コメント・UI の文言は日本語

## 完了前に必ず実行
- `go -C backend vet ./...`
- `go -C backend test ./...`
- `npm --prefix frontend run lint`
- `npm --prefix frontend run typecheck`
- `npm --prefix frontend run test`
- `npm --prefix frontend run build`
