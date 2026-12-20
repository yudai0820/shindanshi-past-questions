# 中小企業診断士試験対策 要件・アーキテクチャ・開発プロセス定義

> ステータス：v7（2026-12-07）— デザイン承認・画面の先行実装・難易度と分野の要件・運用の実態を反映
> 更新：このドキュメントは変更に合わせて随時更新する（更新のルールは `CLAUDE.md` の「ドキュメントの更新」）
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
| リポジトリ | GitHub、1リポジトリに frontend と backend を同居（モノレポ）。ブランチの push・PR・マージはエージェントが行う（→ 10.2） |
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

### コンセプト（2026-12-16 オーナー決定）

1. **スマホファースト**：わかりやすく、操作しやすいシンプルな UI にする。PC 専用の UI は作らない（PC ではスマホの画面を中央に表示する）
2. **速さ**：動作が速く、いつでもサクッと問題に挑戦できる（過去問・事例のページは静的生成して CDN から配信する → #68）
3. **継続**：楽しく毎日続けられる仕組みを取り入れる（継続カレンダーなど。Duolingo やカウシェを参考にする）

### ユーザーストーリー

- 受験生として、科目と年度を選んで過去問を解きたい。すきま時間にスマホで演習するため
- 受験生として、解いた直後に正誤と解説を見たい。理解を定着させるため
- 受験生として、間違えた問題だけを解き直したい。弱点を効率よく潰すため
- 受験生として、科目ごとの正答率を知りたい。足切り（40%未満）科目を避けるため
- 受験生として、やさしい練習問題から始めて本番レベル（過去問）へ段階的に移りたい。いきなり過去問だと難しすぎるため
- 受験生として、科目の中の分野（例：企業経営理論の組織論）を選んで解きたい。苦手な分野を集中して潰すため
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
| F-12 | 分野別の演習 | 科目の中の分野（大分類→中分類）を選んで出題し、分野別に集計する（→ 2.4） |
| F-15 | 難易度（練習→本番） | 練習レベル（やさしい問題）と本番レベル（過去問）を選んで出題する（→ 2.4） |
| F-13 | 模試モード | 科目単位・制限時間つきの通し演習 |
| F-14 | 事例Ⅳの計算問題の自動採点 | 数値解答はルールで採点し、記述部分だけ AI に任せる |

### 2.3 卒業後（Could）

間隔反復による再出題、学習カレンダー、1次の解説を AI で補足。

### 2.4 難易度と分野（F-12・F-15）の方針

Issue #24 でオーナーと合意した内容。実装の時期はスケジュールの相談で決める。

- **分野は2階層**：大分類（例：企業経営理論の「経営戦略論」「組織論」「マーケティング論」）→ 中分類（例：組織論の「組織構造」「組織行動」「人的資源管理と労働関連法規」）。演習では中分類を選ぶ（大分類ごとまとめて選ぶこともできる）
- **分類の名称は公式のシラバス**（試験科目設置の目的と内容）の用語に合わせる。粒度は市販の問題集の章立てを参考にする。より細かい論点は、選択肢ではなく問題のタグとして扱う
- 過去問にも同じ分類を付ける（データ整備のときに AI で分類し、人が確認する案）
- **練習レベルの問題**：市販の問題集の問題はそのまま使えない（著作権）。暫定案は「AI（Claude）がシラバスの論点ごとに作成し、計画エージェントが内容を確認して登録する」。まず1科目で作り、オーナーが質を確認してから広げる

---

## 3. 非機能要件

| 分類 | 要件 |
|---|---|
| デプロイ | `main` へのマージで本番にデプロイする。プレビュー環境は使わず、本番（Production）だけにする（`vercel.json` で `main` 以外はデプロイしない） |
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
  BE -->|2次の AI 採点| AI[生成AI API<br>OpenAI]
  GA[GitHub Actions] -->|main マージ時に migrate up<br>Session プーラー :5432| DB
  GA -->|6時間ごとに /api/health| R
```

- **Vercel Services** で Next.js と Go を**1つのプロジェクト・1つのドメイン**にまとめる
  - フロントとバックエンドが**同時にデプロイ・同時にロールバック**される
  - 同一ドメインなので CORS 設定が不要（参考リポジトリの `rewrites` と同じ効果）
  - Go のサービスには `/api/health` のように**元のパスのまま**リクエストが届く
- **データの取得方式**
  - 変わらないデータ（科目・年度・1次の問題・2次の事例）は、**ビルド時に全ページを静的に生成（SSG）**し、CDN から配信する。対象：トップ・`/exam1`・`/exam1/[subjectId]`・`/exam1/[subjectId]/[year]`・`/exam2`・`/exam2/cases/[caseId]`。`generateStaticParams` ですべての科目×年度・事例を返す。取得は `"use cache"` + `cacheLife("max")` で、`server.ts` の関数から行い、props で表示用コンポーネントに渡す。`connection()` と `searchParams` は使わない（選択状態は URL のパスで表す。2次のトップの事例カードは `/exam2#case-N`）。存在しない科目・年度・事例は 404
  - **データの更新は再デプロイで反映する**。データを取り込んだ後は `main` へのマージ（再デプロイ）が必要
  - **ビルド時の取得元**（`src/lib/dataSource.ts`）：Vercel のビルド（`VERCEL=1`）は公開中の本番 API（`BUILD_API_BASE_URL`、未設定なら `https://shindanshi-past-questions.vercel.app`）から取得する。Basic 認証の値は `BASIC_AUTH_USER` / `BASIC_AUTH_PASSWORD`（Production の環境変数はビルド時にも読める）。取得に失敗したらビルドを失敗させる（空のページを焼き込まない）。Vercel 以外で `BUILD_API_BASE_URL` 未設定のビルド（CI など）は、リポジトリ内のダミーのデータ（`src/lib/dummyData.ts`）を使う。ローカルで実データを使うときは `BUILD_API_BASE_URL=http://localhost:8080`
  - 実行時（ビルド後に生成されていない科目・年度などの要求）にサーバーから backend へは、`vercel.json` の frontend に設定した Services の**バインディング**（`BACKEND_URL`）の URL に `/api/...` をつないで呼ぶ。ローカルは `BACKEND_URL` 未設定なら `http://localhost:8080`（docker-compose は `http://backend:8080`）
  - backend は Basic 認証を確認するため、サーバーからの呼び出しには `BASIC_AUTH_USER` / `BASIC_AUTH_PASSWORD`（両方設定時のみ）の Authorization ヘッダーを付ける。`server-only` でクライアントに渡らないようにする。取得関数は `src/features/<機能>/server.ts` にまとめる
  - 利用者ごとのデータ（`/api/me/*`・解答の送信・採点）は、ブラウザから同一オリジンの `/api/*` を呼ぶ。1次の解答の送信はバックグラウンドで行い、正誤は送信を待たずに表示する（失敗時だけ控えめに表示）
- 問題文中の図表画像は静的コンテンツなので `frontend/public/questions/` に置く（ストレージサービス不要）

#### 画面一覧（スマホファースト。PC でも同じレイアウトを中央に表示する）

| パス | 画面 | 内容 |
| --- | --- | --- |
| `/` | トップ | 1次の科目カード（`/exam1` と同じ2列のグリッド）と2次の事例カード（2列）を直接並べる。1タップで年度・事例の選択に進む |
| `/exam1` | 1次の科目選択 | 科目カードの2列グリッド（科目名・問題数と試験時間の目安・収録問題数）。押すと `/exam1/[subjectId]` へ |
| `/exam1/[subjectId]` | 1次の年度選択 | 「‹ 科目を選び直す」と科目名、年度一覧（問題数つき）。存在しない科目は 404 |
| `/exam1/[subjectId]/[year]` | 1次の問題演習 | 1 列（`max-w-md` で中央）。「次の問題へ」は画面下部に固定 |
| `/exam2` | 2次の事例選択 | 1 列 |
| `/exam2/cases/[caseId]` | 2次の解答 | 1 列。与件文／設問・解答をタブで切り替える（PC でも同じ） |
| `/me` | 学習履歴 | 1 列 |

- ヘッダーは 1 行（高さ 56px）：アプリ名とハンバーガーボタン。押すと Sheet でメニュー（1次試験・2次試験・学習履歴）を開き、項目を押すと閉じる。PC も同じ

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
| UI | shadcn/ui（Base UI）、フォントは Noto Sans JP。見た目のルールは `docs/ui.md`、正は承認済みモック `docs/mockups/` | 部品を自前で作らず、見た目を揃える |
| フロントのテスト | Vitest | 画面から切り出したロジック（正誤判定・字数カウント・状態遷移）を単体テストする |
| API クライアント | `openapi-typescript` + `openapi-fetch`（W2 で導入） | `openapi.yaml` から型を生成し、型安全に呼び出す |
| バックエンド | Go 1.27、標準 `net/http`（1.22 以降のメソッド・パスパラメータ対応ルーティング） | Gin は任意要件。依存を減らし、Vercel の Go ランタイムの標準形に合わせる |
| API コード生成 | `oapi-codegen`（std-http サーバー、W2 で導入） | `openapi.yaml` から Go の型とハンドラのインターフェースを生成し、仕様とのズレをコンパイルで検出 |
| DB | Postgres（本番：Supabase／ローカル：Docker） | 将来の認証を Supabase Auth にまとめられる |
| DB ドライバ | `pgx` v5（`database/sql` 経由、シンプルプロトコル） | Supabase のトランザクションプーラーで安全に使うため |
| マイグレーション | `golang-migrate` | 参考リポジトリと同じ。実行は CI と compose に移す |
| ホスティング | Vercel（Hobby）+ Services | push だけでフロントとバックをまとめてデプロイ |
| 生成AI | OpenAI API（Chat Completions を標準 `net/http` で呼ぶ。SDK は使わない）。既定は mini クラス（`gpt-5.4-mini`）、`OPENAI_MODEL` で切り替え。提供元は `Scorer` インターフェースで差し替え可能 | 2次の記述採点。結果は JSON（Structured Outputs）で受け取り DB に保存 |
| CI・自動化 | GitHub Actions | テスト・lint・型チェック・ビルド・マイグレーション・死活監視、Claude Code による実装・レビュー（→ 10.2） |

### 4.4 Supabase の構成と自動停止対策

| 項目 | 方針 |
|---|---|
| プロジェクト | 無料枠の **production** プロジェクトを使う（プレビュー環境を使わないため、preview 用は作らない） |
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

- **実装**：`backend/internal/scoring`。`Scorer` インターフェースの実装は OpenAI（Chat Completions、`response_format` に JSON Schema を指定）。出力は形式（点数の範囲・4観点の key と順序・評価記号・講評・ヒント）を検証してから保存し、崩れていたら1回だけ再試行、だめなら 502 を返す
- **利用上限**：ゲストID（Cookie `guest_id`）ごとに1日5回、アプリ全体で1日100回（`SCORING_DAILY_LIMIT_PER_GUEST`・`SCORING_DAILY_LIMIT_GLOBAL`）。「1日」は日本時間の0時区切り。回数は `essay_answers` の件数を DB で数える（サーバーレスでインスタンスがまたがるため）。回数の確認と保存は1つの `INSERT ... SELECT ... WHERE` で行い、同時リクエストでも上限を超えない。採点に失敗した解答も回数に含める（費用の暴走を防ぐため）
- **プロンプト**：`backend/internal/scoring/prompts/v1.md`。変えたら `PromptVersion` を上げ、`scorings.prompt_version` に残る。解答は `<answer>` タグの中のデータとして扱わせる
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
| AI 採点の連打による API 費用の暴走 | ゲストIDごと・アプリ全体の1日の採点回数に上限（F-25）、解答の最大文字数、OpenAI 側の月額支出上限（10ドル） |
| 他サイトから勝手に POST させられる（CSRF） | Cookie は SameSite=Lax。状態を変える API（POST）では `Origin` ヘッダーが自サイトか確認し、`Content-Type: application/json` 以外は拒否する |
| 巨大なリクエストでの負荷 | `http.MaxBytesReader` でボディサイズを制限、DB 問い合わせにタイムアウト |
| Supabase の Data API からテーブルを直接読まれる | 全テーブルで RLS を有効化（ポリシーなし＝anon キーでは何も読めない）。アプリはテーブル所有者のロールで接続するので影響しない |
| 秘密情報の漏えい | DB の接続文字列・OpenAI API キー（`OPENAI_API_KEY`）は Vercel の環境変数だけに置く。フロントのコード・ログ・エラーレスポンスに出さない |
| 2次の正解に相当する情報の流出 | 1次の正解は当面、問題一覧と一緒に返す（演習画面の都合。履歴保存の実装時に見直す）。採点観点（ルーブリック）は API で返さない |
| 過去問データの利用条件の確認が済むまで、関係者以外に使われる | アプリ全体に Basic 認証をかける（一時的な公開制限）。環境変数 `BASIC_AUTH_USER`・`BASIC_AUTH_PASSWORD` の両方が設定されているときだけ有効。画面は frontend の `src/proxy.ts`、`/api/*` は backend の `internal/handler` のミドルウェアでチェックする（Vercel Services では `/api/*` が Next.js を通らないため両方必要）。`/api/health` は死活監視のため除外。比較は定数時間で行い、パスワードをログに出さない。ユーザーの区別には使わない |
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
| `gpt-5.4-mini`（既定） | 0.75 / 4.50 ドル | 約0.015〜0.03ドル（推論トークン込み） | 約170〜330回（残高5ドルなら約170〜330回） |
| `gpt-5-mini`（参考） | 0.25 / 2 ドル | 約0.005〜0.01ドル | 安いが OpenAI のドキュメントで非推奨（Deprecated）のため既定にしない |

- 料金は実装時点の目安。採用するモデルの現行の料金は OpenAI の料金ページで確認する
- 日本語は1文字あたりのトークン数が多めなので、見積もりは多めに取っている。推論モデルは思考の分も出力として課金される。実際の値はレスポンスの `usage` で確認する
- 同じ事例の与件文は、先頭に置くことで OpenAI の自動プロンプトキャッシュが効き、入力側が安くなる場合がある
- **方針**：開発は mini クラスで進め、W3〜W5 で同じ解答を上位モデルでも採点して精度を比べ、本番のモデルを決める。モデルは環境変数 `OPENAI_MODEL` で切り替える。1日の上限回数（既定：ゲストIDごと5回・全体100回）は、採用するモデルで月の予算に収まるように決める。全体の上限100回が毎日使われた場合の費用は、1回0.02ドルとして月約60ドルになる。残高（約5ドル）が少ない間は `SCORING_DAILY_LIMIT_GLOBAL` を下げて運用する（Basic 認証で利用者は関係者のみ）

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

### 4.9 1次の過去問の取り込み

公式サイト（日本中小企業診断士協会連合会）の問題 PDF と正解 PDF から、過去問を取り込む（#4 で技術検証、#27 で実装）。

```
問題 PDF・正解 PDF をダウンロード（GitHub Actions。問題は「試験問題」のページ、正解はその年度の「正解と配点」のページ `contents/010_c_/010_c_{r07|h30}_shiken/{R07|H30}_1ji_shiken_kaitou.html` から、科目名を手がかりにリンクを取る：`tools/import/answer_links.py`）
  → pdftotext -layout でテキスト化
  → 問題（第N問・設問N）・本文・選択肢（ア〜オ）と、正解表（問題・設問・正解・配点）を読み取る
  → 検証（選択肢が4〜5個でアから連番、正解の記号が選択肢にある、本文が空でない、正解表に行がある）
  → 検証に通った問題だけを DB に投入（科目・年度単位のトランザクション、再実行しても重複しない）
```

- ツール：`backend/cmd/importer`（読み取りと検証は `backend/internal/importer`、投入は `internal/store`）
- **問題データはリポジトリに置かない**（公式サイトの利用条件を確認中のため）。ログ・Issue・PR にも問題文を出さず、件数と照合結果だけを出す
- 図・グラフは PDF 内で線で描かれていてテキストにならないため、問題の範囲を画像として取り込む（#29）。`--figures` を付けたときだけ動く（`pdftoppm` が必要。CI のテストはフェイクに差し替え、poppler を必須にしない）
  - 範囲の特定：`pdftotext -bbox-layout` の座標から、「第N問」「（設問N）」の見出しの位置を求め、見出しから次の見出しの直前までを問題の範囲とする（ページ番号・フッターは除く）。小問がある問題の最初の小問は「第N問」の見出しから始め、共通の本文・図表も含める。問題がページをまたぐときはページごとに複数枚にする
  - 画像にする問題：図表を含む可能性がある問題（`has_figure`）と、選択肢が図の問題
  - 選択肢が図（グラフ）の問題：選択肢を4〜5個読み取れなかったとき、範囲の中の単独の「ア」「イ」…を数えて、本文が空の選択肢（記号だけ）を補う。範囲が分かる問題だけ、選択肢の本文が空でも取り込む。この問題の `has_figure` は true にする。選択肢の中身は画像で見せる
  - 保存：`pdftoppm -r 150 -png -f <page> -l <page> -x -y -W -H` で範囲を PNG にし、DB の `question_figures`（`question_id`・`seq`・`png`・`width`・`height`）に保存する。再取り込みでは対象の問題の画像を入れ替える。リポジトリや公開ストレージには置かない（利用条件を確認中のため #36）
  - 配信：`GET /api/exam1/questions/{id}/figures/{seq}`（Basic 認証の配下、`Cache-Control: private, max-age=86400`。seq は 32767 以下、範囲外は 404）。問題の取得結果の `figure_count` が枚数
  - 出力は件数（画像にする問題の数・画像の枚数）と、範囲が見つからない問題の番号だけ。問題文・画像は出さない
- 解説は公式にないため、AI（OpenAI API、既定 `gpt-5.4-mini`。2次の採点と同じ提供元）で作成する（#45）。ツール：`backend/cmd/explainer`（AI の呼び出しは `internal/explain` の `Explainer` インターフェース、保存は `internal/store`）
  - 解説が未作成（`explanation IS NULL`）の問題だけを対象にするため再実行できる。実行前に件数とトークン・費用の見積もりを表示し、`--dry-run` で見積もりだけ出せる。API の呼び出しが3回続けて失敗したら打ち切る
  - 「正解の理由」と「正解以外の各選択肢がなぜ誤りか」を作らせ、全選択肢に理由があるか検証してから `【正解の理由】`・`【誤りの選択肢】` の形の文字列で保存する。モデルは `explanation_model`、人の確認済みかは `explanation_reviewed` に持つ
  - 画面には「AI が作成した解説です」と表示する。本番の実行は GitHub Actions（`explain-questions.yml`、手動実行）で行い、`OPENAI_API_KEY` は GitHub の Secret に置く。図表がある問題（`has_figure`）は図表なしで作るため、抜き取り確認の対象に必ず含める
- 問題文・前文では、行頭が項目の記号（a〜e・ａ〜ｅ、①〜⑩、（１）など。記号の後に空白か「：」が続くもの）の行の前で改行する。選択肢の中では全角スペースで区切る。それ以外の折り返しはそのままつなぐ（#71）
- ふりがな（ルビ）だけの行（本文の基準の字下げより深い、ひらがな・カタカナと空白だけの短い行）は取り除く。選択肢の行と、本文と同じ字下げの行は残す（#84）
- **2次（筆記）の事例**も同じ方式で取り込む（#41）：`backend/cmd/caseimporter`（読み取りと検証は `backend/internal/importer/case.go`）、ワークフロー `import-cases.yml`。PDF は「1ページ目：注意事項 → 与件文 → 最後のページ：第N問（配点N点）と設問」の構成で、制限字数は設問文の「N字以内」から取る。「N字以内」が無い設問（事例Ⅳの計算問題など）は取り込まずにレポートに出す。小問に配点が書かれていない場合は、問題の配点を小問で均等に分ける

---

## 5. API 開発の進め方：OpenAPI と画面の先行実装

### 5.1 方針

| 論点 | 方針 |
|---|---|
| `openapi.yaml` を使うか | **使う**。API を作るときは「API 仕様を先に書く → バックとフロントを実装」の順で進める |
| 画面と API のどちらを先に作るか | **画面を先に作ってよい**。フロントに置いたサンプルデータ（`src/features/<機能>/sample-data.ts`）で画面と操作を完成させ、あとで API に差し替える（1次の問題演習・2次の解答画面はこの方法で先行した） |
| 差し替えやすくする工夫 | データの取得や採点の呼び出しは、機能ごとに1か所の関数にまとめる（例：2次の `src/features/exam2/api.ts` に事例の取得・`scoreAnswer()`・残り回数の取得をまとめてある。サンプルデータから API への差し替えは済み） |
| モックサーバー | 原則使わない。必要になったら `openapi.yaml` から **Prism** で起動する（モックのコードは書かない） |

### 5.2 理由

- 画面のデザインを早く確定でき、毎週のデモで操作して見せられる
- 問題データの整備（1次）や AI 採点（2次）のように時間のかかる部分を待たずに、画面側を進められる
- `openapi.yaml` の価値は変わらない
  - フロント（TypeScript）とバック（Go）の**型を同じ仕様から生成**でき、ズレをコンパイル時に検出できる
  - **エージェントへの Issue に API 仕様をそのまま渡せる**ので、実装の精度が上がる

### 5.3 機能1つ分の開発サイクル

```
1. Issue を作成（ユーザーストーリー・受け入れ条件）。画面を含む場合は先にモックを作り、オーナーが承認する
2. 画面を先行する場合：サンプルデータで画面を実装（Vitest でロジックをテスト）
3. openapi.yaml にエンドポイントを追加 → 生成（Go の型・インターフェース、TS の型）
4. マイグレーションを追加（必要なら）
5. Go のハンドラを実装 ＋ テスト
6. 画面のデータ取得をサンプルデータから API に差し替える
7. PR → CI・レビュー → 計画エージェントが main にマージ → 本番デプロイ → オーナーが本番で確認
```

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
  subjects ||--o{ topics : has
  topics ||--o{ questions : classifies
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
  topics {
    smallint id PK
    smallint subject_id FK
    smallint parent_id FK
    text name
    smallint sort_order
  }
  questions {
    uuid id PK
    smallint subject_id FK
    smallint topic_id FK
    text level
    smallint year
    smallint number
    smallint sub_number
    text lead
    text body
    text answer_label
    boolean has_figure
    text source_url
    text explanation
    text explanation_model
    boolean explanation_reviewed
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
    text choice_label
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
    text prompt_version
    smallint score
    smallint max_score
    jsonb feedback
    timestamptz created_at
  }
```

- `subjects` は 7科目のマスタ（初期化時のマイグレーションで作成済み）
- `topics`・`questions.topic_id`・`questions.level` は 2.4 の難易度と分野のための**案**。`topics` は `parent_id` が空なら大分類、あれば中分類。`level` は `practice`（練習）/ `exam`（本番＝過去問）。練習問題は `year`・`number` を持たないため、実装時にこの2列を NULL 許可にする必要がある。確定は実装の Issue で行う
- `owner_id`：Phase 1 はゲストID、Phase 2 以降はユーザーID
- `sub_number`：設問1・設問2 のような小問（小問なしは NULL）
- `all_correct`：公式に「すべての受験者の解答を正解とした」問題
- `points`：配点（公式の「正解と配点」から）
- `cases.body` は与件文、`cases.intent` は公式の「出題の趣旨」
- `cases`・`case_questions`・`essay_answers`・`scorings` はマイグレーション `000004` で作成済み（事例データの投入は別 Issue）。`scorings.prompt_version` は採点プロンプトのバージョン。`essay_answers (owner_id, submitted_at)` のインデックスで1日の回数を数える
- `scorings.feedback` は観点別評価・講評・改善のヒント（JSON）。`model` と `prompt_version` で「どのモデル・どの採点基準で採点したか」を残す
- 1次の `questions`・`choices` はマイグレーション `000002` で作成済み（`lead`：小問に共通の本文、`answer_label`：正解の記号、`has_figure`：図表を含む可能性、`source_url`：取り込み元の PDF）。`explanation`・`explanation_model`・`explanation_reviewed` はマイグレーション `000005` で追加済み（問題一覧 API が `explanation` を返す）。図表の画像は `question_figures` テーブル（マイグレーション `000006`、RLS 有効）に保存する（問題の取得結果の `figure_count`）。`topic_id`・`level`・`image_path`・`all_correct` は後続で追加する（`image_path` は `question_figures` で置き換えたため作らない）
- 1次の `answers` はマイグレーション `000003` で作成済み（`choice_label`：選んだ選択肢の記号、`is_correct`：保存時に DB の正解で判定した結果。`owner_id, answered_at` にインデックス、RLS 有効）。ゲストID は Cookie `guest_id`（UUID、HttpOnly・Secure・SameSite=Lax、1年）で、`POST /api/answers` の初回呼び出しで発行する
- 1次の問題データは公式サイトの PDF から取り込みツールで投入する（→ 4.9）。リポジトリには置かない。2次の事例データの扱いは別途決める

---

## 8. API 設計（初期案）

ベースパス `/api`、JSON。詳細は `openapi.yaml` を正とする。

| メソッド | パス | 内容 | 週 |
|---|---|---|---|
| GET | `/api/health` | API と DB の状態（実装済み） | W1 |
| GET | `/api/subjects` | 科目一覧（実装済み） | W2 |
| GET | `/api/subjects/{subjectId}/years` | その科目で問題がある年度と問題数（実装済み） | W2 |
| GET | `/api/subjects/{subjectId}/years/{year}/questions` | 問題一覧。演習画面で解答直後に正誤を出すため、正解の記号も含める（実装済み） | W2 |
| POST | `/api/answers` | 解答を記録し、正誤・正解の記号を返す（実装済み。ボディは `questionId`・`choiceLabel`。解説は未対応） | W2 |
| GET | `/api/me/stats` | 科目別の解答数・正答数。問題ごとに直近の解答で数える。Cookie がなければ空（実装済み） | W4 |
| GET | `/api/me/review?subjectId=` | 直近で不正解だった問題。形式は問題一覧と同じ（実装済み） | W4 |
| GET | `/api/cases` | 2次の事例一覧（新しい年度から、事例番号順）（実装済み） | W3 |
| GET | `/api/cases/{caseId}` | 事例詳細（与件文・設問・制限字数・配点。出題の趣旨は返さない）（実装済み） | W3 |
| POST | `/api/essay-answers` | 記述解答を保存し、AI 採点結果を返す（実装済み） | W3 |
| GET | `/api/me/usage` | 本日の残り採点回数（実装済み） | W3 |
| GET | `/api/me/essay-answers` | 2次の解答・採点履歴の一覧（新しい順）。自分のものだけ。Cookie がなければ空（実装済み） | W4 |
| GET | `/api/me/essay-answers/{id}` | 解答1件と採点結果。他人のもの・存在しないものは 404（実装済み） | W4 |

- エラーは `{"error": {"code": "...", "message": "..."}}` で統一
- 1次の問題一覧は正解の記号を含めて返す（解答履歴の保存を作るまでの暫定。履歴保存の Issue で見直す）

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
├── docs/
│   ├── design.md                # 本ドキュメント
│   ├── ui.md                    # 画面の見た目のルール
│   └── mockups/                 # 承認済みの画面モック
├── .github/
│   ├── ISSUE_TEMPLATE/{feature,bug,chore}.md
│   ├── pull_request_template.md
│   └── workflows/
│       ├── ci.yml               # backend: tidy/vet/test、frontend: lint/typecheck/test/build
│       ├── migrate.yml          # main マージ時に本番 DB へマイグレーション
│       ├── keepalive.yml        # 6時間ごとに本番 /api/health（Supabase 停止対策）
│       ├── claude-implement.yml # 実装エージェント（claude ラベルで起動）
│       ├── claude-review.yml    # レビュー＋修正エージェント（PR 作成時）
│       └── claude.yml           # @claude コメントでの対話
├── backend/
│   ├── go.mod
│   ├── .air.toml / Dockerfile.dev
│   ├── cmd/server/main.go       # API サーバー
│   ├── cmd/importer/main.go     # 1次の過去問の取り込みツール（→ 4.9）
│   ├── cmd/caseimporter/main.go # 2次の事例の取り込みツール（→ 4.9）
│   ├── internal/
│   │   ├── config/              # 環境変数の読み込み
│   │   ├── handler/             # HTTP ハンドラ・ルーティング
│   │   ├── importer/            # 過去問 PDF の読み取りと検証
│   │   └── store/               # DB アクセス（pgx）
│   └── db/
│       └── migrations/          # golang-migrate
└── frontend/
    ├── package.json
    ├── next.config.ts           # 開発時のみ /api rewrites
    ├── Dockerfile.dev
    ├── public/questions/        # 図表画像
    └── src/
        ├── app/                 # ルーティング（/exam1/[subjectId]/[year]、/exam2/cases/[caseId] など）
        ├── components/          # 共通部品（AppHeader など）と shadcn/ui（ui/）
        └── features/            # 機能ごとの画面・ロジック・テスト（exam1/、exam2/）
```

---

## 10. 開発プロセス

### 10.1 ブランチ・デプロイ戦略

```
claude/issue-12-… または feature/12-xxx ──PR──▶ main ──自動──▶ Vercel 本番
       │
       └─ プレビュー環境は使わない（Vercel は main だけをデプロイする）
```

- `main` は常にデプロイ可能な状態を保つ（ブランチ保護：PR 必須・CI 成功必須・管理者にも適用。Approve は必須にしない）
- 未完成の機能は**画面からリンクしない**ことで隠し、`main` にマージしてよい
- マイグレーションは**後方互換**で書く（列の削除・改名は2段階で行う）。Vercel のデプロイと CI のマイグレーションの順序が前後しても壊れないようにするため
- **日曜のデプロイ締め**：本番 URL で通し確認し、Git タグ（`week-01` など）を打つ

### 10.2 役割分担と開発フロー（Issue 駆動 ＋ 複数エージェント）

| 担当 | 役割 |
|---|---|
| **オーナー（人）** | 要件定義、デザインの承認、マージ後の本番の確認と要望のチャットでの連絡。手元の Claude Code はこのプロジェクトの進行には使わない |
| **計画エージェント**（claude.ai のチャット。PM 役） | 要件・デザインの吸い上げ、Issue の起票（受け入れ条件・マイルストーン・ラベル付き）、エージェントへの指示（`claude` ラベル）、デザインのモック作成、週次計画、マージ、オーナーへの完了報告 |
| **実装エージェント**（GitHub Actions） | `claude` ラベルの付いた Issue を実装・テストし、PR を作成。ブランチは GitHub Actions が作る `claude/issue-<番号>-...` |
| **レビューエージェント**（GitHub Actions） | 実装に関わっていない別のエージェントが、受け入れ条件・ルール・バグの観点で PR をレビュー |
| **修正エージェント**（GitHub Actions） | レビューの「必須」指摘を1回だけ修正。以降の修正依頼は PR に `@claude` で書く |

```
① オーナーが要件を伝える（チャット）
② 計画エージェントが Issue を起票（受け入れ条件つき）→ `claude` ラベルを付ける
③ 実装エージェントがブランチ作成 → 実装 → テスト → PR 作成
④ CI ＋ レビューエージェント → 修正エージェントが必須指摘を修正
⑤ 必須指摘がなく CI が成功していれば、計画エージェントがマージ（本番に自動デプロイ、Issue も自動でクローズ）し、オーナーに完了を連絡
⑥ オーナーがマージ後の本番を見て、要望をチャットで伝える
⑦ 計画エージェントが要望を Issue にして ② に戻る（改善）
```

- `main` はブランチ保護で「PR 必須」「CI（backend / frontend）成功必須」「管理者にも適用」とする。Approve は必須にしない
- マージの条件は「レビューエージェントの必須指摘がない」かつ「CI が成功している」こと。満たしていれば計画エージェントがマージする
- Vercel のプレビュー環境は使わない。本番（Production）だけにする
- 画面を含む Issue は、計画エージェントが先にモックを作り、オーナーがデザインを承認してから `claude` ラベルを付ける
- エージェント同士が無限に呼び合わないよう、レビュー・修正は PR 作成時の1回だけ自動で走り、以降は `@claude` コメントで動く
- 認証は Claude のサブスクリプションの OAuth トークン（`CLAUDE_CODE_OAUTH_TOKEN`）。API の従量課金は発生しないが、サブスクリプションの利用枠と GitHub Actions の実行時間を消費する
- ワークフロー：`claude-implement.yml`（実装）、`claude-review.yml`（レビュー＋修正）、`claude.yml`（`@claude` 対話）
- 実装エージェント（Claude の GitHub App）は `.github/workflows/` を変更できない。必要な変更は PR 本文に差分を書き、計画エージェントが反映する。ワークフローを変更する PR ではレビューエージェントが動かないため、計画エージェントが差分を確認する
- レビューエージェントの指摘は誤りのこともあるため、計画エージェントが妥当性を判断する。修正エージェントが直さなかった必須指摘は、計画エージェントが直してからマージする
- 計画エージェントのブランチは `feature/<番号>-<英語の短い概要>`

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
| Vercel | Hobby（無料） | 非商用利用が前提。Services と Go ランタイムは Beta。関数の無料枠は月あたり Active CPU 4時間・Provisioned Memory 360 GB-時間・呼び出し100万回。**超えるとチームの全デプロイが停止し、30日間は戻らない（自動では再開しない）**。本番のログは1時間分しか残らない |
| Supabase | Free | DB 500MB、2プロジェクトまで、1週間の低アクティビティで自動停止（keepalive で対策）、バックアップなし |
| GitHub | Free | プライベートリポジトリは Actions の実行時間に上限。keepalive は1回数秒 |
| Claude Code | 既存のサブスクリプション | GitHub Actions も OAuth トークンでサブスクリプション内に収める |
| 生成AI API | 従量課金 | **唯一の有料要素**。OpenAI 側で月の支出上限（10ドル）を設定し、F-25 の利用上限と合わせて費用を固定する |

- Go の API は1リクエストあたりの CPU 時間がごく短く、通常の利用では Vercel の無料枠に届かない。最も枠を使うのは AI 採点（応答待ちの間もメモリを消費する）で、F-25 の利用上限で抑える
- Vercel の使用量の通知メール（無料枠に近づいたとき）が届いたら、オーナーが計画エージェントに伝える

---

## 13. 未決事項・リスク

| # | 項目 | 内容 | いつまでに |
|---|---|---|---|
| Q-1 | リポジトリの公開設定 | public / private。private の場合は Actions の実行時間の上限に注意 | W1 |
| Q-2 | 過去問の利用条件 | 本番 URL は誰でもアクセスできる。1次の問題文、2次の与件文・出題の趣旨とも、日本中小企業診断士協会連合会の利用条件を確認し、必要なら出典表記・掲載範囲の調整・許諾取得を行う。メンターにも相談する | W1（データ投入前） |
| Q-3 | 1次の問題データの整備方法 | 公式サイトの過去問から持ってくる。具体的な方法はオーナーの説明を受けて決める（Issue #4） | W1 |
| Q-6 | 練習レベルの問題の作り方 | 暫定案は AI 作成＋計画エージェントの確認（→ 2.4）。実装時期と合わせて決める（Issue #24） | スケジュール相談時 |
| Q-4 | AI のモデル | OpenAI API に決定（2026-12-16 に Claude API から変更）。既定は mini クラス。上位モデルと採点精度を比較して決める（→ 4.7） | W5 |
| Q-5 | 2次の採点観点 | 公式の模範解答がないため、出題の趣旨をもとにした採点観点（ルーブリック）を作る | W3 |
| R-1 | Vercel Services / Go ランタイムが Beta | 仕様変更や不具合の可能性。詰まったら backend だけ Cloud Run に切り出す | 継続監視 |
| R-2 | 問題データ作成の工数 | 図表・計算問題の構造化に時間がかかる。1科目・1年分から段階的に増やす | W2〜W5 |
| R-3 | 年末年始 | W4 は作業時間が減る前提で軽めに計画 | — |
| R-4 | AI 採点の妥当性 | 模範解答がないため点数の正しさを保証できない。「参考評価」と明示し、同じ解答で結果がぶれないか確認する | W3〜W5 |
| R-5 | AI 費用の暴走 | 公開 URL から誰でも採点を呼べる。利用上限（F-25）と支出上限で防ぐ | W3 |
| R-6 | Vercel Hobby の無料枠超過による停止 | ボットのアクセスや処理の暴走で無料枠を超えると、チーム全体のデプロイが停止し30日間戻らない（提出直前だと致命的）。AI 採点の利用上限（F-25）、使用量の通知の確認、必要なら Vercel Firewall のルールで防ぐ。止まった場合は Pro（月20ドル）へ移すのが最短の復旧手段 | 継続監視 |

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
| 2026-12-06 | AI は Claude API を使い、月の上限額は10ドル（2026-12-16 に下の決定で OpenAI API に変更） |
| 2026-12-16 | 2次の AI 採点は OpenAI API を使う（オーナーの残高を使うため。Claude API から変更）。呼び出しは `Scorer` インターフェースで抽象化して提供元を差し替え可能にし、モデルは `OPENAI_MODEL`（既定 `gpt-5.4-mini`。`gpt-5-mini` は非推奨のため避けた）で切り替える。事例テーブル（`cases`・`case_questions`）と採点テーブル（`essay_answers`・`scorings`）はマイグレーション `000004` で作る（#42） |
| 2026-12-06 | API は公開される前提で、利用者の区別・利用上限・CSRF 対策・RLS で守る |
| 2026-12-06 | リポジトリは GitHub。Issue 起票・設計・実装・テスト・修正はエージェントが担い、オーナーは要件定義・デザイン承認・本番での確認と要望出しを担う |
| 2026-12-07 | 運用を「承認なしマージ・本番のみ」に変更。`main` の保護は PR 必須・CI 成功必須・管理者にも適用で、Approve は必須にしない。必須指摘がなく CI 成功なら計画エージェントがマージして完了をオーナーに連絡する。Vercel のプレビュー環境と Supabase の preview プロジェクトは使わず本番のみ。オーナーはマージ後の本番を見て要望をチャットで伝え、計画エージェントが Issue にして改善する。要件吸い上げからマージ・完了報告までは計画エージェント（claude.ai のチャット）が担い、手元の Claude Code は進行に使わない |
| 2026-12-07 | PR 本文・Issue の完了条件に「CI が通っている」を書かない（マージできた時点で保証されるため） |
| 2026-12-07 | 主要2画面（1次の問題演習・2次の解答）のデザインをオーナーが承認（#3）。モックは `docs/mockups/`、見た目のルールは `docs/ui.md` |
| 2026-12-07 | UI は shadcn/ui ＋ Noto Sans JP、フロントのテストは Vitest を採用 |
| 2026-12-07 | 画面はフロントのサンプルデータで先行して作り、あとで API に差し替える進め方を採用（1次の問題演習・2次の解答画面で実施。2次の採点は当面ダミー） |
| 2026-12-07 | 難易度（練習→本番）と分野（大分類→中分類、名称はシラバス準拠）で出題する要件を追加（#24）。練習問題は AI 作成＋確認を暫定案とし、実装時期は未定 |
| 2026-12-07 | 構成・ルール・要件・データ設計・API・運用に影響する変更では、同じ PR で README.md・CLAUDE.md・docs/design.md も更新する |
| 2026-12-16 | Vercel の関数リージョンを `vercel.json` の `regions: ["hnd1"]`（東京）で指定する。未指定だと既定の米国東部（iad1）で動き、東京の Supabase と往復していた（#37） |
| 2026-12-08 | 過去問データの利用条件の確認が済むまで、本番のアプリ全体（画面と `/api/*`）に Basic 認証をかける（`/api/health` は除外）。ログイン機能（F-11）とは別の一時的な制限 |
