# 中小企業診断士 過去問アプリ 要件・アーキテクチャ・開発プロセス定義

> ステータス：v6（2026-12-06）— 複数エージェントによる開発フローを追加
> 位置づけ：アプリ開発講座の卒業制作（オリジナルアプリ）
> 参考リポジトリ：`go-samurai-store`（Next.js + Go/Gin + MySQL + docker-compose）

---

## 0. 前提

| 項目 | 内容 |
|---|---|
| 目的 | 講座の卒業要件を満たすオリジナルアプリを、期限までに完成・デプロイする |
| 卒業要件 | ① 完成物のデプロイ必須　② バックエンドは Go 必須（Gin は任意）　③ それ以外の制約なし |
| 提出期限 | **2027-01-24（日）**（本ドキュメント作成時点で残り7週間） |
| メンター面談 | **毎週月曜**。前日の**日曜をデプロイ締め**とし、面談では本番 URL でデモする |
| リポジトリ | GitHub、1リポジトリに frontend と backend を同居（モノレポ）。push は本人が行う |
| ローカルパス | `~/dev/project/shindanshi-past-questions` |
| コスト | 無料枠内で運用する |

### 設計の最優先事項

1. **デプロイが簡単であること**：`main` にマージすれば、フロントもバックエンドも自動で本番に出る
2. **毎週デモできること**：未完成でも「動いている最新版」を常に見せられる
3. **期限に間に合うこと**：参考リポジトリの構成を流用し、新しく学ぶ要素は絞る

---

## 1. アプリ概要

中小企業診断士試験の対策 Web アプリ。

- **1次試験**：過去問を科目・年度ごとに解いて復習する
- **2次試験**：事例問題の設問に記述で解答し、**AI が採点・講評**する

### ユーザーストーリー

- 受験生として、科目と年度を選んで過去問を解きたい。すきま時間にスマホで演習するため
- 受験生として、解いた直後に正誤と解説を見たい。理解を定着させるため
- 受験生として、間違えた問題だけを解き直したい。弱点を効率よく潰すため
- 受験生として、科目ごとの正答率を知りたい。足切り（40%未満）科目を避けるため
- 受験生として、2次試験の設問に記述で解答し、すぐに採点と講評を受けたい。添削を待たずに何度も練習するため

### スコープ

| 区分 | 対象 |
|---|---|
| 対象 | 第1次試験（7科目、択一式）、第2次試験 筆記（事例Ⅰ〜Ⅳ、記述式） |
| 対象外 | 第2次試験 口述試験 |

> 1次の問題データは公式サイトの過去問から整備する（整備方法は別途決定）。2次は公式サイトの事例問題と「出題の趣旨」を使う。2次は公式の模範解答がないため、AI 採点は「出題の趣旨」と採点観点に基づく**参考評価**と位置づけ、画面にもその旨を表示する。

---

## 2. 機能要件

### 2.1 卒業までに必ず作る（Must）

| ID | 機能 | 内容 |
|---|---|---|
| F-01 | 科目・年度の選択 | 科目と年度を選んで演習を開始する |
| F-02 | 問題の解答 | 選択肢を選ぶと、正誤・正解・解説を表示する |
| F-03 | 解答履歴の記録 | 「問題・選んだ選択肢・正誤・日時」を保存する |
| F-04 | 科目別正答率 | 科目ごとの解答数・正答率を表示する |
| F-05 | 間違えた問題の解き直し | 直近で不正解だった問題だけを出題する |
| F-21 | 事例の閲覧（2次） | 年度・事例（Ⅰ〜Ⅳ）を選び、与件文と設問を表示する |
| F-22 | 記述解答の入力（2次） | 設問ごとに解答を入力する。文字数カウンタと制限字数の表示つき |
| F-23 | AI 採点（2次） | 解答を送信すると、AI が点数・観点別評価・講評・改善のヒントを返す |
| F-24 | 採点履歴（2次） | 過去の解答と採点結果を一覧・再表示する |
| F-25 | AI 利用の上限 | ゲストIDごとの1日あたり採点回数と、アプリ全体の1日の上限を設け、API 費用の暴走を防ぐ |

> **認証なしで履歴を持つ方法**：初回アクセス時にゲストID（UUID）を発行して HttpOnly Cookie に保存し、解答履歴はゲストIDに紐付ける。認証を導入したら、ゲストIDの履歴をユーザーへ引き継ぐ。

### 2.2 余裕があれば作る（Should）

| ID | 機能 | 内容 |
|---|---|---|
| F-11 | 認証 | Supabase Auth（推奨）または Auth.js でログインし、履歴を端末間で共有する。導入したら AI 採点はログイン必須にする |
| F-12 | 論点タグ | 論点別の演習・集計 |
| F-13 | 模試モード | 科目単位・制限時間つきの通し演習 |
| F-14 | 事例Ⅳの計算問題の自動採点 | 数値解答はルールで採点し、記述部分だけ AI に任せる |

### 2.3 卒業後（Could）

間隔反復による再出題、学習カレンダー、1次の解説を AI で補足、2次の口述試験対策。

---

## 3. 非機能要件

| 分類 | 要件 |
|---|---|
| デプロイ | `main` へのマージで本番、PR ごとにプレビュー環境が自動作成される |
| コスト | Vercel Hobby・Supabase Free・GitHub Free の無料枠内。**AI API だけは従量課金**のため、利用上限（F-25）とプロバイダ側の支出上限で月額を固定する |
| 性能 | 問題表示・1次の採点で体感の待ちがないこと（Vercel の関数と Supabase を東京リージョンに配置）。2次の AI 採点は数十秒かかる前提で、処理中の表示を出す |
| 可用性 | Supabase 無料プランの自動停止を、定期ヘルスチェックで防ぐ（→ 4.4） |
| 品質 | 1 Issue = 1 PR。CI（テスト・lint・型チェック・ビルド）成功をマージ条件とする |
| 対応端末 | スマホ・PC ブラウザ（レスポンシブ） |
| 保守性 | API 仕様は `openapi.yaml` を正とし、フロントとバックエンドの型を生成で同期する |

---

## 4. アーキテクチャ

### 4.1 全体構成（本番）

```mermaid
flowchart LR
  U[ブラウザ] -->|HTTPS| R

  subgraph V[Vercel 1プロジェクト・1ドメイン（Services）]
    R{{vercel.json の rewrites}}
    FE[frontend サービス<br>Next.js App Router]
    BE[backend サービス<br>Go 標準 net/http]
    R -->|/api/*| BE
    R -->|それ以外| FE
  end

  BE -->|トランザクションプーラー :6543| DB[(Supabase Postgres<br>東京リージョン)]
  BE -->|2次の AI 採点| AI[生成AI API<br>Claude 等]
  GA[GitHub Actions] -->|main マージ時に migrate up<br>Session プーラー :5432| DB
  GA -->|6時間ごとに /api/health| R
```

- **Vercel Services** で Next.js と Go を**1つのプロジェクト・1つのドメイン**にまとめる
  - フロントとバックエンドが**同時にデプロイ・同時にロールバック**される
  - 同一ドメインなので CORS 設定が不要（参考リポジトリの `rewrites` と同じ効果）
  - Go のサービスには `/api/health` のように**元のパスのまま**リクエストが届く
- ブラウザからの API 呼び出しは同一オリジンの `/api/*`。Server Components から呼ぶ必要が出たら、Services の**バインディング**で内部 URL を注入する
- 問題文中の図表画像は静的コンテンツなので `frontend/public/questions/` に置く（ストレージサービス不要）

### 4.2 ローカル開発構成

参考リポジトリと同じく docker-compose で一括起動する。

```mermaid
flowchart LR
  B[ブラウザ<br>localhost:3000] --> FE[frontend<br>next dev]
  FE -->|開発時のみ rewrites<br>/api/* → backend:8080| BE[backend<br>Go + air]
  MG[migrate<br>起動時に up して終了] --> DB
  BE --> DB[(postgres:18)]
```

| サービス | 内容 | 参考リポジトリからの変更点 |
|---|---|---|
| db | `postgres:18-alpine` | MySQL 8 → Postgres（本番の Supabase と揃える） |
| migrate | `migrate/migrate` で `up` して終了 | 新規（サーバー起動時のマイグレーションをやめたため） |
| backend | Go + air（ホットリロード） | Gin → 標準 `net/http` |
| frontend | Next.js dev サーバー | ほぼそのまま |

### 4.3 技術スタック

| レイヤー | 採用 | 理由 |
|---|---|---|
| フロントエンド | Next.js 16（App Router）+ TypeScript + Tailwind CSS 4 | 参考リポジトリと同系統 |
| API クライアント | `openapi-typescript` + `openapi-fetch`（W2 で導入） | `openapi.yaml` から型を生成し、型安全に呼び出す |
| バックエンド | Go 1.27、標準 `net/http`（1.22 以降のメソッド・パスパラメータ対応ルーティング） | Gin は任意要件。依存を減らし、Vercel の Go ランタイムの標準形に合わせる |
| API コード生成 | `oapi-codegen`（std-http サーバー、W2 で導入） | `openapi.yaml` から Go の型とハンドラのインターフェースを生成し、仕様とのズレをコンパイルで検出 |
| DB | Postgres（本番：Supabase／ローカル：Docker） | 将来の認証を Supabase Auth にまとめられる |
| DB ドライバ | `pgx` v5（`database/sql` 経由、シンプルプロトコル） | Supabase のトランザクションプーラーで安全に使うため |
| マイグレーション | `golang-migrate` | 参考リポジトリと同じ。実行は CI と compose に移す |
| ホスティング | Vercel（Hobby）+ Services | push だけでフロントとバックをまとめてデプロイ |
| 生成AI | Claude API（Anthropic の Go SDK）を第一候補。モデルは採点精度と費用で選定 | 2次の記述採点。結果は JSON（構造化出力）で受け取り DB に保存 |
| CI | GitHub Actions | テスト・lint・型チェック・ビルド・マイグレーション・死活監視 |

### 4.4 Supabase の構成と自動停止対策

| 項目 | 方針 |
|---|---|
| プロジェクト | 無料枠の2プロジェクトを **production** と **preview**（プレビュー環境・動作検証用）に分ける |
| アプリからの接続 | **トランザクションプーラー（ポート 6543）**。サーバーレスで接続数が増えても上限に達しにくい |
| マイグレーション | **Session プーラー（ポート 5432）**。GitHub Actions のランナーから IPv4 で接続できるため |
| 自動停止対策 | 1週間アクセスが少ないと停止するため、GitHub Actions で**6時間ごとに本番の `/api/health` を呼ぶ**。ヘルスチェックは `subjects` テーブルを実際に読むので、DB のアクティビティになる |
| バックアップ | 無料プランにはないため、節目（毎週の面談前など）に CLI でエクスポートする |

### 4.5 2次試験の AI 採点の仕組み

```
解答送信（POST /api/essay-answers）
  → 利用上限チェック（ゲストID・全体）
  → プロンプト組み立て：与件文＋設問＋制限字数＋配点＋出題の趣旨＋採点観点＋受験者の解答
  → AI API 呼び出し（構造化出力で JSON を受け取る）
  → 点数・観点別評価・講評・改善のヒントを DB に保存して返す
```

- **API キーはバックエンドだけが持つ**（フロントから AI を直接呼ばない）
- 採点観点（例：与件の根拠を使っているか、設問の要求に答えているか、因果が明確か、字数内に収まっているか）はプロンプトとして**リポジトリで管理**し、バージョンを採点結果に記録する
- 同じ解答でも結果がぶれるため、温度を低めに設定し、点数は幅（目安）として表示する
- AI 呼び出しはインターフェースで抽象化し、テストではフェイクに差し替える（CI で API を呼ばない）
- Vercel の関数の最大実行時間を、採点にかかる時間に合わせて設定する

### 4.6 API のセキュリティ方針

**前提**：ブラウザから呼べる API は、curl などからも同じように呼べる。これは構成（Vercel・Cloud Run・自前サーバー）を問わず同じで、API を「隠す」ことはできない。そこで「公開されている前提で、呼ばれても困らない作り」にする。

| リスク | 対策 |
|---|---|
| 他人の解答履歴を見られる・書き換えられる | ゲストID は推測できない UUID を HttpOnly・Secure・SameSite=Lax の Cookie に保存し、サーバー側で取り出す。ボディやクエリで受け取った ID は使わない。履歴の取得・更新は必ず `owner_id` で絞り込む |
| AI 採点の連打による API 費用の暴走 | ゲストIDごと・アプリ全体の1日の採点回数に上限（F-25）、解答の最大文字数、Claude Console の月額支出上限（10ドル） |
| 他サイトから勝手に POST させられる（CSRF） | Cookie は SameSite=Lax。状態を変える API（POST）では `Origin` ヘッダーが自サイトか確認し、`Content-Type: application/json` 以外は拒否する |
| 巨大なリクエストでの負荷 | `http.MaxBytesReader` でボディサイズを制限、DB 問い合わせにタイムアウト |
| Supabase の Data API からテーブルを直接読まれる | 全テーブルで RLS を有効化（ポリシーなし＝anon キーでは何も読めない）。アプリはテーブル所有者のロールで接続するので影響しない |
| 秘密情報の漏えい | DB の接続文字列・Claude API キーは Vercel の環境変数だけに置く。フロントのコード・ログ・エラーレスポンスに出さない |
| 2次の正解に相当する情報の流出 | 1次の正解は解答送信後にだけ返す。採点観点（ルーブリック）は API で返さない |
| プレビュー環境の公開 | Vercel のデプロイ保護（Deployment Protection）がプレビューに効いているか確認する |
| 大量アクセス・ボット | 必要になったら Vercel Firewall のレート制限・Bot 対策を検討（使えるルールはプランで要確認） |

> **補足**：Vercel Services では、rewrites で公開しないサービスはインターネットから呼べない「内部サービス」にできる。Go を内部サービスにし、Next.js だけを公開して Next.js から Go を呼ぶ（BFF 構成）こともできる。ただし今度は Next.js の API が公開面になるだけなので、上の対策は同じく必要。今回は構成を単純に保つため、Go を `/api/*` で公開したまま上の対策を入れる。

### 4.7 AI 採点の費用見積もり

1回の採点（2次の1設問、解答 約400字）の想定トークン数：

| 内訳 | 目安 |
|---|---|
| 入力：採点の指示・観点 | 約1,500 |
| 入力：与件文（約3,000〜4,000字） | 約5,000 |
| 入力：設問・出題の趣旨・解答（400字） | 約1,000 |
| **入力 合計** | **約7,500** |
| **出力**：点数・観点別評価・講評・改善のヒント（約1,200字の JSON） | **約1,500** |

| モデル | 料金（入力 / 出力、100万トークンあたり） | 1回あたり | 10ドルで使える回数 |
|---|---|---|---|
| Claude Haiku 5.5 | 0.10 / 0.50 ドル | 約0.0015ドル | 約6,500回 |
| Claude Sonnet 5.5 | 2 / 10 ドル | 約0.03ドル | 約330回 |
| Claude Opus 5.5 | 4 / 20 ドル | 約0.06ドル | 約170回 |

- 日本語は1文字あたりのトークン数が多めなので、見積もりは多めに取っている。実際の値はレスポンスの `usage` で確認する
- 同じ事例の与件文はプロンプトキャッシュで再利用でき、入力側はさらに安くなる
- 拡張思考（extended thinking）を使うと、思考の分も出力として課金される
- **方針**：開発は Haiku 5.5 で進め、W3〜W5 で同じ解答を Sonnet 5.5 でも採点して精度を比べ、本番のモデルを決める。1日の上限回数は、採用するモデルで月10ドルに収まるように決める（例：Sonnet 5.5 なら全体で1日10回程度、Haiku 5.5 なら1日100回でも余裕がある）

### 4.8 参考リポジトリから変える点

| 項目 | 参考リポジトリ | 本プロジェクト | 理由 |
|---|---|---|---|
| フロント | Next.js 15 | Next.js 16 | 最新版で新規作成 |
| バックエンド | Gin | 標準 `net/http` | Gin は任意。依存を減らす |
| DB | MySQL 8 | Postgres（Supabase） | 無料のマネージド DB、将来の Supabase Auth |
| マイグレーション実行 | サーバー起動時 | CI（本番）・compose（ローカル） | サーバーレスでは起動のたびに走ってしまうため |
| 画像 | backend のローカルディスク | `frontend/public` の静的ファイル | サーバーレスはディスクが消えるため |
| API 仕様 | コード内の構造体のみ | `openapi.yaml` を正とする | フロントとバックの型ズレ防止 |
| 認証 | 自前（bcrypt + JWT Cookie） | 当面なし（ゲストID）→ 余裕があれば Supabase Auth | 卒業要件ではないため後回し |
| 本番 Dockerfile | frontend のみ（Cloud Run 想定） | 不要（Vercel がビルド） | デプロイを単純化 |
| CI・テスト | なし | あり | 週次デプロイを安全に回すため |

---

## 5. API 開発の進め方：OpenAPI とモックの方針

### 5.1 結論

| 論点 | 方針 |
|---|---|
| `openapi.yaml` を使うか | **使う**。機能ごとに「API 仕様を先に書く → バックとフロントを実装」の順で進める |
| フロントはモックで作るか | **基本はモックを作らない**。docker-compose の Postgres ＋ 実バックエンドにつないで開発する |
| モックが必要なとき | `openapi.yaml` から **Prism** でモックサーバーを即起動する（モックのコードは書かない） |

### 5.2 理由

- **1人でフロントもバックも作る**ので、モックで分業するメリットが小さい。手書きのモックは実装との二重メンテになる
- **毎週デプロイして見せる**ので、モックで画面だけできていてもデモでは動かない。小さくても「本物の API ＋ DB」で縦に1機能ずつ通す方が、毎週の成果になる
- それでも `openapi.yaml` は価値が大きい
  - フロント（TypeScript）とバック（Go）の**型を同じ仕様から生成**でき、ズレをコンパイル時に検出できる
  - **Claude Code への Issue に API 仕様をそのまま渡せる**ので、実装の精度が上がる
  - メンターとの相談で API 設計を共有しやすい

### 5.3 機能1つ分の開発サイクル

```
1. Issue を作成（ユーザーストーリー・受け入れ条件）
2. openapi.yaml にエンドポイントを追加 → 生成（Go の型・インターフェース、TS の型）
3. マイグレーションを追加（必要なら）
4. Go のハンドラを実装 ＋ テスト
5. フロントの画面を実装（生成した型で API を呼ぶ）
6. PR → CI → Vercel のプレビューで確認 → main にマージ → 本番デプロイ
```

バックエンドが間に合わない週だけ、`npx @stoplight/prism-cli mock openapi.yaml` でフロントを先行させる。

---

## 6. 認証・認可（段階導入）

| 段階 | 内容 |
|---|---|
| Phase 1（Must） | 認証なし。ゲストID（UUID、HttpOnly Cookie）で解答履歴を区別する |
| Phase 2（Should） | Supabase Auth を導入（DB と同じ Supabase で管理できる）。ログイン時にゲストIDの履歴をユーザーへ移行し、AI 採点をログイン必須にする |

- 認証は IdP に任せ、パスワードは自前で持たない
- 認可はアプリ側で判断する：解答履歴は本人（ゲストID またはユーザーID）の行のみ返す
- 問題データは管理画面を作らず、シードデータ（JSON）とマイグレーションで投入する
- Phase 1 では AI 採点を誰でも呼べてしまうため、F-25 の利用上限で費用を守る

---

## 7. データ設計

```mermaid
erDiagram
  subjects ||--o{ questions : has
  questions ||--o{ choices : has
  questions ||--o{ answers : answered
  choices ||--o{ answers : selected
  cases ||--o{ case_questions : has
  case_questions ||--o{ essay_answers : answered
  essay_answers ||--o| scorings : scored

  subjects {
    smallint id PK
    text name
    smallint sort_order
  }
  questions {
    uuid id PK
    smallint subject_id FK
    smallint year
    smallint number
    smallint sub_number
    text body
    text explanation
    text image_path
    boolean all_correct
    smallint points
  }
  choices {
    uuid id PK
    uuid question_id FK
    text label
    text body
    boolean is_correct
  }
  answers {
    uuid id PK
    uuid owner_id
    uuid question_id FK
    uuid choice_id FK
    boolean is_correct
    timestamptz answered_at
  }
  cases {
    uuid id PK
    smallint year
    smallint case_no
    text title
    text body
    text intent
  }
  case_questions {
    uuid id PK
    uuid case_id FK
    smallint number
    smallint sub_number
    text body
    smallint char_limit
    smallint points
  }
  essay_answers {
    uuid id PK
    uuid owner_id
    uuid case_question_id FK
    text body
    timestamptz submitted_at
  }
  scorings {
    uuid id PK
    uuid essay_answer_id FK
    text model
    text rubric_version
    smallint score
    smallint max_score
    jsonb feedback
    timestamptz created_at
  }
```

- `subjects` は 7科目のマスタ（初期化時のマイグレーションで作成済み）
- `owner_id`：Phase 1 はゲストID、Phase 2 以降はユーザーID
- `sub_number`：設問1・設問2 のような小問（小問なしは NULL）
- `all_correct`：公式に「すべての受験者の解答を正解とした」問題
- `points`：配点（公式の「正解と配点」から）
- `cases.body` は与件文、`cases.intent` は公式の「出題の趣旨」
- `scorings.feedback` は観点別評価・講評・改善のヒント（JSON）。`model` と `rubric_version` で「どのモデル・どの採点基準で採点したか」を残す
- 問題データは `backend/db/seed/*.json` で管理し、**1次は1科目・1年分、2次は1事例分**から始める

---

## 8. API 設計（初期案）

ベースパス `/api`、JSON。詳細は `openapi.yaml` を正とする。

| メソッド | パス | 内容 | 週 |
|---|---|---|---|
| GET | `/api/health` | API と DB の状態（実装済み） | W1 |
| GET | `/api/subjects` | 科目一覧（年度ごとの問題数つき） | W2 |
| GET | `/api/questions?subjectId=&year=` | 問題一覧（正解は含めない） | W2 |
| GET | `/api/questions/{id}` | 問題詳細（正解は含めない） | W2 |
| POST | `/api/answers` | 解答を記録し、正誤・正解・解説を返す | W3 |
| GET | `/api/me/stats` | 科目別の解答数・正答率 | W4 |
| GET | `/api/me/review` | 直近で不正解だった問題 | W4 |
| GET | `/api/cases?year=` | 2次の事例一覧 | W3 |
| GET | `/api/cases/{id}` | 事例詳細（与件文・設問・制限字数） | W3 |
| POST | `/api/essay-answers` | 記述解答を保存し、AI 採点結果を返す | W3 |
| GET | `/api/me/essay-answers` | 2次の解答・採点履歴 | W4 |

- エラーは `{"error": {"code": "...", "message": "..."}}` で統一
- 正解は解答送信後にだけ返す（問題取得時には返さない）

---

## 9. ディレクトリ構成

```
.
├── CLAUDE.md                    # Claude Code 向けのプロジェクトルール
├── README.md                    # セットアップ・デプロイ手順
├── openapi.yaml                 # API 仕様（正）
├── vercel.json                  # Vercel Services の定義とルーティング
├── docker-compose.yml           # db / migrate / backend / frontend
├── .env.example
├── .tool-versions               # asdf（golang / nodejs）
├── docs/design.md               # 本ドキュメント
├── .github/
│   ├── ISSUE_TEMPLATE/{feature,bug}.md
│   ├── pull_request_template.md
│   └── workflows/
│       ├── ci.yml               # backend: tidy/vet/test、frontend: lint/typecheck/build
│       ├── migrate.yml          # main マージ時に本番 DB へマイグレーション
│       └── keepalive.yml        # 6時間ごとに本番 /api/health（Supabase 停止対策）
├── backend/
│   ├── go.mod
│   ├── .air.toml / Dockerfile.dev
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/              # 環境変数の読み込み
│   │   ├── handler/             # HTTP ハンドラ・ルーティング
│   │   └── store/               # DB アクセス（pgx）
│   └── db/
│       ├── migrations/          # golang-migrate
│       └── seed/                # 問題データ（JSON）
└── frontend/
    ├── package.json
    ├── next.config.ts           # 開発時のみ /api rewrites
    ├── Dockerfile.dev
    ├── public/questions/        # 図表画像
    └── src/
        ├── app/
        └── components/
```

---

## 10. 開発プロセス

### 10.1 ブランチ・デプロイ戦略

```
feature/#12-xxx ──PR──▶ main ──自動──▶ Vercel 本番
       │
       └─ PR ごとに Vercel プレビュー URL（DB は Supabase の preview プロジェクト）
```

- `main` は常にデプロイ可能な状態を保つ（ブランチ保護：CI 成功を必須にする）
- 未完成の機能は**画面からリンクしない**ことで隠し、`main` にマージしてよい
- マイグレーションは**後方互換**で書く（列の削除・改名は2段階で行う）。Vercel のデプロイと CI のマイグレーションの順序が前後しても壊れないようにするため
- **日曜のデプロイ締め**：本番 URL で通し確認し、Git タグ（`week-01` など）を打つ

### 10.2 役割分担と開発フロー（Issue 駆動 ＋ 複数エージェント）

| 担当 | 役割 |
|---|---|
| **オーナー（人）** | 要件定義、デザインの承認、受け入れレビュー（プレビューで確認して Approve・マージ） |
| **計画エージェント**（Claude、チャット） | 要件を Issue に分解して GitHub に起票（受け入れ条件・マイルストーン・ラベル付き）、デザインのモック作成、週次計画 |
| **実装エージェント**（GitHub Actions） | `claude` ラベルの付いた Issue を実装・テストし、PR を作成 |
| **レビューエージェント**（GitHub Actions） | 実装に関わっていない別のエージェントが、受け入れ条件・ルール・バグの観点で PR をレビュー |
| **修正エージェント**（GitHub Actions） | レビューの「必須」指摘を1回だけ修正。以降の修正依頼は PR に `@claude` で書く |

```
① オーナーが要件を伝える（チャット）
② 計画エージェントが Issue を起票（受け入れ条件つき）→ `claude` ラベルを付ける
③ 実装エージェントがブランチ作成 → 実装 → テスト → PR 作成
④ CI ＋ レビューエージェント → 修正エージェントが必須指摘を修正
⑤ オーナーが Vercel のプレビューで受け入れ確認
   - OK → Approve してマージ（本番に自動デプロイ、Issue も自動でクローズ）
   - NG → PR に「@claude 〇〇を直して」とコメント → 修正 → 再確認
```

- `main` はブランチ保護で「CI 成功」と「1件の Approve」を必須にする。エージェントは自分の PR を Approve できないため、**マージは必ずオーナーの受け入れを通る**
- 画面を含む Issue は、計画エージェントが先にモックを作り、オーナーがデザインを承認してから `claude` ラベルを付ける
- エージェント同士が無限に呼び合わないよう、レビュー・修正は PR 作成時の1回だけ自動で走り、以降はオーナーの `@claude` コメントで動く
- 認証は Claude のサブスクリプションの OAuth トークン（`CLAUDE_CODE_OAUTH_TOKEN`）。API の従量課金は発生しないが、サブスクリプションの利用枠と GitHub Actions の実行時間を消費する
- ワークフロー：`claude-implement.yml`（実装）、`claude-review.yml`（レビュー＋修正）、`claude.yml`（`@claude` 対話）

### 10.3 週次サイクル（面談：月曜、デプロイ締め：日曜）

| 曜日 | やること |
|---|---|
| 月 | メンター面談で本番 URL をデモ・技術相談 → その週のゴールを決め、Issue を2〜4件に絞る |
| 火〜土 | Issue → PR → マージを回す。マージのたびに本番へ出る |
| 日 | デプロイ締め。本番 URL で通し確認、タグ付け、DB エクスポート、面談の相談事項をメモ |

---

## 11. スケジュール（2026-12-06 〜 2027-01-24）

| 週 | 期間（月〜日） | 面談 | デモのゴール | 主な作業 |
|---|---|---|---|---|
| W0 | 12/06（日）今夜 | — | **本番 URL でトップページが表示され、DB まで通る** | GitHub に push、Supabase・Vercel のセットアップ、初回デプロイ |
| W1 | 12/07〜12/13 | 12/14 | 1次：1科目・1年分の問題を一覧・表示できる | 1次の問題データ整備方法の決定、問題テーブル・シード、OpenAPI のコード生成導入、`/subjects`・`/questions`、問題画面 |
| W2 | 12/14〜12/20 | 12/21 | 1次：解いて正誤・解説が出る、履歴が残る | ゲストID、`POST /answers`、解答画面、ブランチ保護 |
| W3 | 12/21〜12/27 | 12/28 | **2次：1事例分を記述で解答し、AI 採点が返る** | 事例テーブル・シード、AI 採点 API、解答画面、利用上限 |
| W4 | 12/28〜01/03 | 01/04 | 1次の正答率・解き直し、2次の採点履歴（年末年始のため軽め） | `/me/stats`、`/me/review`、`/me/essay-answers` |
| W5 | 01/04〜01/10 | 01/11 | データ拡充、AI 採点の精度改善 | 1次・2次のデータ追加、採点観点・プロンプトの調整 |
| W6 | 01/11〜01/17 | 01/18 | 仕上げ（余裕があればログイン） | UI・レスポンシブ、テスト拡充、Supabase Auth |
| W7 | 01/18〜01/24 | — | **提出**（1/24 期限） | バグ修正、README、最終デプロイ、提出 |

- **今夜の W0 で「中身が空でも本番に出る」状態を作る**。以降は毎週その上に機能を足すだけになる
- 2次の AI 採点は最も不確実な機能なので、**W3 で1事例分を先に通し**、残りの週で精度とデータを増やす
- 遅れが出たら、F-11（認証）→ データ量 → F-24（採点履歴）の順に削る

## 12. 運用・コスト

| サービス | プラン | 注意点 |
|---|---|---|
| Vercel | Hobby（無料） | 非商用利用が前提。Services と Go ランタイムは Beta |
| Supabase | Free | DB 500MB、2プロジェクトまで、1週間の低アクティビティで自動停止（keepalive で対策）、バックアップなし |
| GitHub | Free | プライベートリポジトリは Actions の実行時間に上限。keepalive は1回数秒 |
| Claude Code | 既存のサブスクリプション | GitHub Actions も OAuth トークンでサブスクリプション内に収める |
| 生成AI API | 従量課金 | **唯一の有料要素**。プロバイダ側で月の支出上限を設定し、F-25 の利用上限と合わせて費用を固定する |

---

## 13. 未決事項・リスク

| # | 項目 | 内容 | いつまでに |
|---|---|---|---|
| Q-1 | リポジトリの公開設定 | public / private。private の場合は Actions の実行時間の上限に注意 | W1 |
| Q-2 | 過去問の利用条件 | 本番 URL は誰でもアクセスできる。1次の問題文、2次の与件文・出題の趣旨とも、日本中小企業診断士協会連合会の利用条件を確認し、必要なら出典表記・掲載範囲の調整・許諾取得を行う。メンターにも相談する | W1（データ投入前） |
| Q-3 | 1次の問題データの整備方法 | 公式サイトの過去問から持ってくる。具体的な方法は別途決める | W1 |
| Q-4 | AI のモデル | Claude API に決定。モデルは Haiku 5.5 と Sonnet 5.5 を採点精度で比較して決める（→ 4.7） | W5 |
| Q-5 | 2次の採点観点 | 公式の模範解答がないため、出題の趣旨をもとにした採点観点（ルーブリック）を作る | W3 |
| R-1 | Vercel Services / Go ランタイムが Beta | 仕様変更や不具合の可能性。詰まったら backend だけ Cloud Run に切り出す | 継続監視 |
| R-2 | 問題データ作成の工数 | 図表・計算問題の構造化に時間がかかる。1科目・1年分から段階的に増やす | W2〜W5 |
| R-3 | 年末年始 | W4 は作業時間が減る前提で軽めに計画 | — |
| R-4 | AI 採点の妥当性 | 模範解答がないため点数の正しさを保証できない。「参考評価」と明示し、同じ解答で結果がぶれないか確認する | W3〜W5 |
| R-5 | AI 費用の暴走 | 公開 URL から誰でも採点を呼べる。利用上限（F-25）と支出上限で防ぐ | W3 |

### 決定済み

| 日付 | 決定事項 |
|---|---|
| 2026-12-06 | 題材は中小企業診断士の過去問アプリ |
| 2026-12-06 | フロントは Next.js、バックエンドは Go（標準 `net/http`） |
| 2026-12-06 | 本番は Vercel 一体（Services）＋ Supabase Postgres |
| 2026-12-06 | OpenAPI を仕様の正とし、モックは原則作らない（必要時のみ Prism） |
| 2026-12-06 | 認証は必須ではなく、余裕があれば Supabase Auth（または Auth.js） |
| 2026-12-06 | 面談は月曜、デプロイ締めは日曜 |
| 2026-12-06 | 2次試験（筆記）の対策を要件に追加し、記述解答を AI で採点する |
| 2026-12-06 | 1次の過去問は公式サイトから持ってくる |
| 2026-12-06 | AI は Claude API を使い、月の上限額は10ドル |
| 2026-12-06 | API は公開される前提で、利用者の区別・利用上限・CSRF 対策・RLS で守る |
| 2026-12-06 | リポジトリは GitHub。Issue 起票・設計・実装・テスト・修正はエージェントが担い、オーナーは要件定義・デザイン承認・受け入れレビューを担う |
