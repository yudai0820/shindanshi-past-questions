# UI ルール

全画面で共通の見た目のルール。画面ごとに独自の CSS を書かず、shadcn/ui のコンポーネントと Tailwind のユーティリティだけで組む。
見た目の正は承認済みのモック（`docs/mockups/`）。モックの数値は下のトークンに置き換えて実装する。ダークモードは対応しない。

## 色
- 色は `globals.css` のトークン（`bg-background` / `text-foreground` / `text-muted-foreground` / `bg-primary` / `bg-success` / `border-border` など）で指定する。`text-zinc-500` や `#fff` のような直書きはしない

| トークン | 値 | 用途 |
| --- | --- | --- |
| `background` | #F4F5F7 | 画面の背景 |
| `card` | #FFFFFF | カード・ヘッダーの背景 |
| `foreground` | #16191D | 本文 |
| `muted-foreground` | #5F6875 | 補足説明・非選択のナビ |
| `border` | #DDE1E6 | 区切り線・カードの枠 |
| `input` | #9AA3AF | 入力欄・選択肢の枠 |
| `primary` | #2445B8（文字 #FFFFFF） | 主な操作、現在地、進捗 |
| `accent` | #E9EDFB（文字 `accent-foreground` #1A3490） | 主操作の薄い背景（選択中など） |
| `success` / `success-soft` | #0B6B57 / #E3F3EE | 正解（文字・枠 / 背景） |
| `incorrect` / `incorrect-soft` | #A8430B / #FCEEE5 | 不正解（文字・枠 / 背景） |

- 正解・不正解は色だけに頼らず、「正解」「不正解」の文言とアイコンも併記する
- 角丸の基準 `--radius` は 12px（カード・ボタン）

## フォント
- 本文は Noto Sans JP（400 / 500 / 700、`next/font/google`）。Geist Sans は使わない

## 文字サイズ
- 画面タイトル：`text-2xl font-bold`
- 見出し：`text-base font-semibold`（Card のタイトルは `CardTitle`）
- 本文：`text-base`（問題文・選択肢は読みやすさを優先して小さくしない）
- 補足・ラベル：`text-sm`、バッジなどの最小は `text-xs`
- これ以外のサイズは使わない

## 余白
- Tailwind の 4px 単位（`gap-2` `gap-4` `gap-8`、`p-4` など）だけを使い、`[13px]` のような任意値は使わない
- 画面の左右余白：スマホ `px-4`、`sm` 以上 `px-6`
- 画面の上下余白：スマホ `py-8`、`sm` 以上 `py-12`
- セクション間は `gap-8`、セクション内の要素間は `gap-2`〜`gap-4`
- コンテンツの最大幅は `max-w-2xl`、中央寄せ（`mx-auto`）

## モバイルファースト
- スマホを主に設計する。まずスマホ幅の画面を作り、PC 幅は `md:` で足す
- ヘッダーはスマホ（`md` 未満）で 1 行（高さ 56px 程度）：左にアプリ名、右にハンバーガーボタン。押すと Sheet でメニューを開き、項目を押したら閉じる（`aria-label`・`aria-expanded` を付ける）。PC（`md` 以上）はタブ
- 1次の科目・年度の選択：スマホは科目一覧 → 科目を押して年度一覧の画面（`/exam1/[subjectId]`）へ遷移し、上部に「← 科目を選び直す」と科目名を出す。PC は左に科目・右に年度の 2 列
- 基準幅は 375px。まず 375px で崩れないように書き、広い画面向けは `sm:` `md:` で足す
- 横スクロールを出さない。長い文字列は折り返す
- タップできる要素は高さ 44px 以上にする（`min-h-11`）
- 一覧は 1 列から始め、`sm:` 以上で 2 列にするなど段階的に増やす
- 実装後は 375px と PC 幅（1280px 程度）の両方で確認する

## コンポーネントの使い分け
`frontend/src/components/ui/` に追加済み。足りないときは `npx shadcn@latest add <名前> -c frontend` で追加する。

| 用途 | コンポーネント |
| --- | --- |
| 操作（回答する、次へ、など） | `Button`（主操作は `default`、副次は `outline` / `secondary`） |
| 情報のまとまり（科目、問題、結果） | `Card` |
| 状態・分類の短いラベル（正常、準備中、科目名） | `Badge` |
| 同じ画面内の表示切り替え（科目別・年度別など） | `Tabs`（画面遷移を伴うものはリンクにする） |
| 複数行の入力（解説メモなど） | `Textarea` |
| 進捗（解答済み 12 / 40 問など） | `Progress` |

- 見た目を変えたいときは、まず `variant` / `size` で対応し、`className` での上書きは余白や幅の調整にとどめる
- 例外：`ui/` 配下の小さいサイズ（`text-[0.8rem]`、`size="sm"` の Button など）は使わない。Button は `default` / `lg` を使う（タップ 44px・文字サイズのルールに合わないため）
- `ui/` 配下のファイルは原則そのまま使う。独自の部品は `src/components/` に作り、中で `ui/` を組み合わせる
