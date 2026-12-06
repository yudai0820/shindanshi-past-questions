# 診断士 過去問トレーニング

中小企業診断士 第1次試験の過去問を、科目・年度ごとに解いて復習できる Web アプリです。

- 本番：（初回デプロイ後に記入）
- 設計：[docs/design.md](docs/design.md)
- API 仕様：[openapi.yaml](openapi.yaml)

## 技術構成

| 役割 | 技術 |
|---|---|
| フロントエンド | Next.js 16 / TypeScript / Tailwind CSS |
| バックエンド | Go 1.27（標準 net/http）/ pgx |
| DB | Postgres（本番：Supabase） |
| ホスティング | Vercel（Services でフロントとバックを1プロジェクトに） |
| CI | GitHub Actions |

## ローカル開発

前提：Docker、asdf（`golang` と `nodejs` プラグイン）

```bash
asdf install                 # .tool-versions の Go / Node を入れる
cp .env.example .env

# 初回のみ：go.sum を生成する（依存のダウンロード）
cd backend && go mod tidy && cd ..

docker compose up --build
```

- フロント：http://localhost:3000
- API：http://localhost:8080/api/health

`docker compose up` で db → migrate（マイグレーション適用）→ backend → frontend の順に起動します。

### テスト・静的解析

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm run lint && npm run typecheck && npm run build
```

### マイグレーションの追加

```bash
docker run --rm -v "$PWD/backend/db/migrations:/migrations" migrate/migrate \
  create -ext sql -dir /migrations -seq <name>
docker compose run --rm migrate
```

## デプロイ（初回セットアップ）

### 1. Supabase

1. 東京リージョンで **production** と **preview** の2プロジェクトを作成する
2. 各プロジェクトの「Connect」から次の接続文字列を控える
   - **Transaction pooler**（ポート 6543）：アプリ用 `DATABASE_URL`
   - **Session pooler**（ポート 5432）：マイグレーション用
3. 初回は手元から両プロジェクトにマイグレーションを適用する

```bash
docker run --rm -v "$PWD/backend/db/migrations:/migrations" migrate/migrate \
  -path=/migrations -database="<Session pooler の接続文字列>" up
```

### 2. Vercel

1. GitHub リポジトリをインポートする
2. Project Settings → **Framework Preset を「Services」** にする（`vercel.json` の `services` を使うため）
3. Environment Variables に `DATABASE_URL` を設定する
   - Production：Supabase **production** の Transaction pooler
   - Preview：Supabase **preview** の Transaction pooler
4. Functions のリージョンを **Tokyo（hnd1）** にする
5. デプロイ後、`https://<本番URL>/api/health` が `{"status":"ok","database":"ok","subjects":7}` を返せば完了

### 3. GitHub

| 種類 | 名前 | 値 |
|---|---|---|
| Secret | `MIGRATION_DATABASE_URL` | Supabase production の Session pooler |
| Variable | `PRODUCTION_URL` | Vercel の本番 URL（末尾の `/` なし） |
| Secret | `CLAUDE_CODE_OAUTH_TOKEN` | 手元で `claude setup-token` を実行して発行したトークン |

- Claude GitHub App（https://github.com/apps/claude）をリポジトリにインストールする（手元の Claude Code で `/install-github-app` を実行してもよい）
- ラベル `claude`（実装開始の合図）を作成する

- Settings → Branches で `main` を保護し、CI（`backend` / `frontend`）の成功と、1件の Approve を必須にする
- `PRODUCTION_URL` を設定すると、6時間ごとに本番のヘルスチェックが走り、Supabase 無料プランの自動停止を防ぎます

## 開発の流れ

詳細は [docs/design.md の 10.2](docs/design.md) を参照。

1. 要件をもとに、エージェントが Issue を起票し `claude` ラベルを付ける
2. 実装エージェント（GitHub Actions）が実装・テストして PR を作成
3. レビューエージェントがレビューし、修正エージェントが必須の指摘を直す
4. オーナーが Vercel のプレビューで受け入れ確認 → Approve・マージ（本番へ自動デプロイ）。直してほしい点は PR に `@claude` でコメント
5. 日曜にデプロイ締め・タグ付け（`week-01` …）、月曜にメンター面談
