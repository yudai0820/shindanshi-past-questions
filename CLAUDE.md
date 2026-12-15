# 中小企業診断士試験対策

中小企業診断士試験の対策アプリ（1次：過去問演習、2次：記述解答の AI 採点）。アプリ開発講座の卒業制作（提出期限 2027-01-24）。
このファイルは、このリポジトリで作業するエージェントが守るルール。背景や説明は書かず、ルールだけを置く。

## 参照するドキュメント
- `docs/design.md`：要件・アーキテクチャ・データ設計・開発プロセス
- `docs/ui.md`：画面の見た目のルール（色・文字・余白・コンポーネント）
- `docs/mockups/`：承認済みの画面モック（見た目の正）
- `openapi.yaml`：API 仕様（正）
- `frontend/AGENTS.md`：Next.js 固有のルール

## 役割分担
- **計画エージェント**（claude.ai のチャット）：Issue の起票、`claude` ラベルでの実装開始、レビュー結果の判断、`main` へのマージ、オーナーへの報告。`.github/workflows/` の変更も担当する
- **実装エージェント**（GitHub Actions、`claude` ラベルで起動）：Issue を実装・テストして PR を作る
- **レビューエージェント**（GitHub Actions、PR 作成時）：PR をレビューし、指摘を「必須」「任意」に分ける
- **修正エージェント**（GitHub Actions、レビュー直後）：「必須」の指摘だけを直す
- 実装・レビュー・修正エージェントは `main` へのマージ、Issue のクローズ、ワークフローの変更をしない

## 構成
- `frontend/`：Next.js 16（App Router）+ TypeScript + Tailwind CSS 4 + shadcn/ui。テストは Vitest
- `backend/`：Go 1.27、標準 `net/http`（Gin は使わない）、`pgx` v5（`database/sql` 経由）
- DB：Postgres（本番 Supabase、ローカル docker-compose）。マイグレーションは `backend/db/migrations`（golang-migrate）
- 本番：Vercel Services。`vercel.json` で `/api/*` を backend、それ以外を frontend に振り分ける。backend には `/api/...` のパスのまま届く

## 進め方
- 1 Issue = 1 ブランチ = 1 PR。PR 本文に `Closes #<番号>`
- ブランチ名：実装エージェントは GitHub Actions が作る `claude/issue-<番号>-...` をそのまま使う。計画エージェントは `feature/<番号>-<英語の短い概要>`
- Issue の受け入れ条件がゴール。仕様があいまいなら推測で進めず、Issue / PR にコメントで質問して止まる
- PR 本文には、受け入れ条件ごとの対応状況と、マージ後に本番で確認できる画面・手順を書く。対応状況は実際の差分と一致させる
- PR 本文・Issue の完了条件に「CI が通っている」の項目は書かない（CI 成功はマージの前提条件で、マージできた時点で保証される）
- Vercel のプレビュー環境は使わない。デプロイは `main` のみ
- `main` のマージは計画エージェントが行う。条件：CI 成功、かつレビューエージェントの必須指摘がないこと。Approve は不要
- `main` には直接コミットしない
- `.github/workflows/` の変更は実装エージェントの権限では push できない。必要な場合は PR 本文に差分を書き、計画エージェントが反映する
- シェルのコマンドは `&&` などでつながず1つずつ実行する。ディレクトリは `go -C backend ...` / `npm --prefix frontend ...` で指定する
- コメント・UI の文言は日本語

## ドキュメントの更新
- 構成・技術スタック・開発ルール・要件・データ設計・API・運用に影響する変更をするときは、同じ PR で `README.md`・`CLAUDE.md`・`docs/design.md` の該当箇所も更新する。ドキュメントの更新漏れを残さない
- API を変えるときは、先に `openapi.yaml` を更新する

## バックエンド
- Go のエラーは `fmt.Errorf("...: %w", err)` でラップし、`errors.Is` / `errors.As` で判定する
- ハンドラは `internal/handler`、DB アクセスは `internal/store` に置く。ハンドラはインターフェース経由で store を使い、テストではフェイクに差し替える
- 外部 API（OpenAI API など）の呼び出しもインターフェースで抽象化し、テストではフェイクに差し替える（CI で外部 API を呼ばない）
- API のエラーレスポンスは `{"error": {"code", "message"}}` 形式
- マイグレーションは後方互換で書く（列の削除・改名をしない）。追加したら `.down.sql` も書く
- 新しいテーブルを作ったら、同じマイグレーションで `ALTER TABLE ... ENABLE ROW LEVEL SECURITY;` を必ず書く（Supabase の Data API から読まれないようにするため）

## フロントエンド
- スマホファースト。PC 専用のレイアウトは作らず、PC ではスマホのレイアウトを中央に表示する（`docs/ui.md` の「方針」）
- 見た目は `docs/mockups/` に合わせ、`docs/ui.md` のルールに従う
- 色は `docs/ui.md` のトークン（`bg-primary`・`text-muted-foreground`・`bg-success` など）で指定し、`text-white` や `#fff` のような直書きをしない
- 画面のロジック（正誤判定・字数カウント・状態遷移など）は UI から切り出した関数にし、Vitest で単体テストを書く
- 画面は機能ごとに `src/features/<機能>/` にまとめる。データの取得や採点の呼び出しは機能ごとに1か所の関数にまとめ、サンプルデータから API へ差し替えやすくする
- 変わらないデータ（科目・年度・問題）はサーバーコンポーネントで `src/features/<機能>/server.ts` の関数から取得し（`"use cache"`）、props で渡す。ページはビルド時に静的生成（`generateStaticParams`）し、`connection()` と `searchParams` は使わない。`BACKEND_URL`・`BUILD_API_BASE_URL` と Basic 認証の値は `server-only` のコードだけで扱う
- 利用者ごとのデータ・解答の送信・採点は、ブラウザから同一オリジンの `/api/*` を使う（ローカルは `next.config.ts` の rewrites、本番は Vercel が転送）

## セキュリティ
- 利用者を区別するID（ゲストID・ユーザーID）は Cookie またはトークンからサーバー側で取り出す。リクエストのボディやクエリで受け取ったIDを信用しない
- リクエストボディは `http.MaxBytesReader` でサイズを制限し、入力値は必ず検証する
- OpenAI API のキー・DB の接続文字列など秘密情報はバックエンドの環境変数だけに置き、フロント・ログ・エラーレスポンスに出さない

## 完了前に必ず実行
- `go -C backend vet ./...`
- `go -C backend test ./...`
- `npm --prefix frontend run lint`
- `npm --prefix frontend run typecheck`
- `npm --prefix frontend run test`
- `npm --prefix frontend run build`
- `git status` で、変更したファイルがすべてコミットに含まれていることを確認する
