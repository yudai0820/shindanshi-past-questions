# 中小企業診断士試験対策

中小企業診断士試験の対策 Web アプリです。アプリ開発講座の卒業制作（提出期限 2027-01-24）。

- **1次試験**：過去問を科目・年度ごとに解き、正誤と解説を確認する
- **2次試験**：事例の設問に記述で解答し、AI（OpenAI API）が採点・講評する（AI 採点は 1/5 リリース予定。それまでは解答の入力・下書きだけ使える）

コンセプト：**スマホファースト**のシンプルな UI で、**いつでもサクッと**問題に挑戦でき、**楽しく毎日続けられる**こと。

> このドキュメントは、構成や運用の変更に合わせて随時更新します（更新のルールは [CLAUDE.md](CLAUDE.md) の「ドキュメントの更新」）。

## ドキュメント

| ファイル | 内容 |
|---|---|
| [docs/design.md](docs/design.md) | 要件・アーキテクチャ・データ設計・開発プロセス |
| [docs/ui.md](docs/ui.md) | 画面の見た目のルール（色・文字・余白・コンポーネント） |
| [docs/mockups/](docs/mockups/) | 承認済みの画面モック |
| [openapi.yaml](openapi.yaml) | API 仕様（正） |
| [CLAUDE.md](CLAUDE.md) | エージェントが守る開発ルール |

本番：https://shindanshi-past-questions.vercel.app （2026-12-21 から Basic 認証なしで公開）

## 技術構成

| 役割 | 技術 |
|---|---|
| フロントエンド | Next.js 16（App Router）/ TypeScript / Tailwind CSS 4 / shadcn/ui / Noto Sans JP |
| フロントのテスト | Vitest |
| データの取得 | 科目・年度・問題・事例はビルド時に静的生成（SSG）。ビルド時は本番 API（`BUILD_API_BASE_URL`、Vercel 以外で未設定ならダミーのデータ）から取得し、取得に失敗したらビルドが失敗する。データを更新したら再デプロイが必要。実行時の取得は `BACKEND_URL`（Vercel のバインディングが注入、未設定なら `http://localhost:8080`） |
| バックエンド | Go 1.27（標準 `net/http`）/ pgx v5 |
| DB | Postgres（本番：Supabase、ローカル：Docker） |
| マイグレーション | golang-migrate（本番は、`backend/db/migrations/` を変更した PR を `main` にマージしたときに GitHub Actions で適用） |
| ホスティング | Vercel（Services で、フロントとバックエンドを1プロジェクト・1ドメインで配信） |
| AI 採点 | OpenAI API（Chat Completions、バックエンドからのみ呼ぶ） |
| CI・自動化 | GitHub Actions（テスト・lint・型チェック・ビルド、マイグレーション、死活監視、Claude Code による実装・レビュー） |

```
ブラウザ ──▶ Vercel ─┬─ /api/* ──▶ backend（Go）──▶ Supabase Postgres
                      └─ それ以外 ─▶ frontend（Next.js）
```

## ローカル開発

前提：Docker、asdf（`golang` と `nodejs` プラグイン）

```bash
asdf install            # .tool-versions の Go / Node を入れる
cp .env.example .env    # ローカル用のダミー値（本番の値は入れない）
docker compose up --build
```

- フロント：http://localhost:3000
- API：http://localhost:8080/api/health

`docker compose up` で db → migrate（マイグレーション適用）→ backend → frontend の順に起動します。

### テスト・静的解析

CI と同じチェックです。PR を出す前に実行してください。

```bash
go -C backend vet ./...
go -C backend test ./...
npm --prefix frontend run lint
npm --prefix frontend run typecheck
npm --prefix frontend run test
npm --prefix frontend run build
```

### マイグレーションの追加

```bash
docker run --rm -v "$PWD/backend/db/migrations:/migrations" migrate/migrate \
  create -ext sql -dir /migrations -seq <name>
docker compose run --rm migrate
```

- 後方互換で書く（列の削除・改名をしない）。`.down.sql` も書く
- 新しいテーブルには、同じマイグレーションで RLS を有効にする（詳細は [CLAUDE.md](CLAUDE.md)）

### 過去問の取り込み

1次の過去問は、公式サイトの問題 PDF・正解 PDF から取り込みツールで DB に入れます。問題データはリポジトリに置きません（詳細は [docs/design.md の 4.9](docs/design.md)）。

```bash
# pdftotext（poppler-utils）が必要。DATABASE_URL の DB に投入する
go -C backend run ./cmd/importer --subject C --year 2026 \
  --questions /path/to/問題.pdf --answers /path/to/正解.pdf \
  --source-url <問題 PDF の URL> --dry-run   # --dry-run を外すと投入する
```

- `--figures` を付けると、図表を含む問題・選択肢が図の問題の範囲を画像にして DB（`question_figures`）に保存します（`pdftoppm` が必要。問題画面に表示されます）
- 出力は件数・照合結果・取り込めなかった問題の番号と理由だけです（問題文は出しません）
- 本番への取り込みは GitHub Actions で行います（1次：`Import past questions`、2次：`Import 2nd-stage cases`。どちらも手動実行で、既定は dry-run）
- 2次の事例は `go -C backend run ./cmd/caseimporter --case A --year 2026 --pdf <問題 PDF> --source-url <URL> --dry-run` で取り込みます

### 解説の作成

1次の解説は、解説が未作成の問題について AI（OpenAI API。2次の採点と同じ）で作り、`questions.explanation` に保存します。解説がある問題はスキップするので、再実行できます。

```bash
# DATABASE_URL の DB を対象にする。まず --dry-run で件数と費用の見積もりだけを見る
go -C backend run ./cmd/explainer --subject C --year 2026 --dry-run
# 見積もりを確認してから、--dry-run を外して実行する（OPENAI_API_KEY が必要）
go -C backend run ./cmd/explainer --subject C --year 2026 --limit 10
```

- 実行前に、対象件数とトークン数・費用の見積もりを表示します（単価は既定で `gpt-5.4-mini` の値。`--price-in` / `--price-out` で変えられます）
- API の呼び出しが3回続けて失敗したら（キーの誤り・残高不足など）打ち切ります
- 出力は件数・失敗した問題の番号と理由だけです（問題文・解説は出しません）
- 作成後は、人が抜き取りで内容を確認します（`explanation_reviewed` は確認済みの印）
- 本番への実行は GitHub Actions の `Explain questions`（手動実行、既定は dry-run）で行います

## 環境変数・Secret

値はリポジトリに書きません。

| 名前 | 種類・設定場所 | 用途 |
|---|---|---|
| `DATABASE_URL` | Vercel の環境変数（Production） | backend から Supabase への接続（Transaction pooler、ポート 6543） |
| `BASIC_AUTH_USER` | Vercel の環境変数（Production） | アプリ全体の Basic 認証の ID。`BASIC_AUTH_PASSWORD` と両方が設定されているときだけ認証を有効にする（未設定のローカル開発では認証なし）。本番では `BASIC_AUTH_DISABLED` で解除中 |
| `BASIC_AUTH_DISABLED` | Vercel の環境変数（Production） | `true` なら ID・パスワードが設定されていても Basic 認証をかけない（frontend の `src/proxy.ts` と backend）。2026-12-21 から本番は `true`。ID・パスワードを消さずにこの値で解除するのは、ビルドが公開中の本番 API からデータを取得するため（認証中の旧デプロイから取得するのに ID・パスワードが要る） |
| `BASIC_AUTH_PASSWORD` | Vercel の環境変数（Production） | アプリ全体の Basic 認証のパスワード（frontend の `src/proxy.ts` と backend の両方で使う） |
| `OPENAI_API_KEY` | Vercel の環境変数（Production）・GitHub の Secret | OpenAI の API キー。Vercel では2次の AI 採点で backend だけが読む（未設定なら `POST /api/essay-answers` は 503）。GitHub では1次の解説の作成（`cmd/explainer`、ワークフロー `Explain questions`）で使う |
| `OPENAI_MODEL` | Vercel の環境変数・ワークフロー入力（任意） | 採点・解説の作成に使うモデル。未設定なら `gpt-5.4-mini` |
| `SCORING_DAILY_LIMIT_PER_GUEST` | Vercel の環境変数（任意） | ゲストIDごとの1日（日本時間）の採点回数の上限。未設定なら 5 |
| `SCORING_DAILY_LIMIT_GLOBAL` | Vercel の環境変数（任意） | アプリ全体の1日（日本時間）の採点回数の上限。未設定なら 100 |
| `SCORING_DISABLED` | Vercel の環境変数（Production） | `true`（大文字小文字・前後の空白は問わない）なら採点 API（`POST /api/essay-answers`）は OpenAI を呼ばず 503（`scoring_not_released`）を返し、採点回数も消費しない。2026-12-21 から本番は `true`（1/5 リリースまで）。画面側は `frontend/src/features/exam2/release.ts` の `SCORING_RELEASE` を `undefined` にすると採点ボタンが戻る |
| `MIGRATION_DATABASE_URL` | GitHub の Secret | マイグレーション用の接続（Session pooler、ポート 5432） |
| `CLAUDE_CODE_OAUTH_TOKEN` | GitHub の Secret | 実装・レビュー・修正エージェント（Claude Code GitHub Actions）の認証 |
| `PRODUCTION_URL` | GitHub の Variable（任意） | 6時間ごとの本番ヘルスチェック（Supabase の自動停止対策）の接続先。未設定なら本番 URL を使う |

- AI 採点には OpenAI API を使います。キーは Vercel の環境変数（Production）に入れ、OpenAI 側でも月の支出上限を設定します
- ローカルで採点を試すときだけ、`.env` に `OPENAI_API_KEY` を追加します（未設定でも他の API は動きます）
- ローカルの `.env` は `.env.example` のダミー値で動きます

## 開発の流れ

Issue 駆動で、Claude のエージェントが実装・レビューします。詳細は [docs/design.md の 10章](docs/design.md) を参照してください。

1. オーナーが要件を伝え、計画エージェント（claude.ai のチャット）が Issue を起票して `claude` ラベルを付ける
2. 実装エージェント（GitHub Actions）が実装・テストして PR を作る
3. レビューエージェントがレビューし、修正エージェントが必須の指摘を直す
4. CI が成功し必須の指摘がなければ、計画エージェントが `main` にマージする（本番へ自動デプロイ）
5. オーナーが本番を確認し、要望を伝える

- `main` はブランチ保護（PR 必須・CI 成功必須）。直接コミットしない
- プレビュー環境は使わず、デプロイは `main` のみ
- 毎週日曜がデプロイ締め、月曜にメンター面談で本番をデモする
