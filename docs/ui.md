# UI ルール

全画面で共通の見た目のルール。画面ごとに独自の CSS を書かず、shadcn/ui のコンポーネントと Tailwind のユーティリティだけで組む。
配色は暫定（主要画面のモックの承認後に確定する）。ダークモードは対応しない。

## 色
- 色は `globals.css` のトークン（`bg-background` / `text-foreground` / `text-muted-foreground` / `bg-primary` / `text-destructive` / `border-border` など）で指定する。`text-zinc-500` や `#fff` のような直書きはしない
- 本文は `text-foreground`、補足説明は `text-muted-foreground`
- 主な操作は `primary`、エラー・警告は `destructive`
- 正解・不正解のような意味のある色は、色だけに頼らず文言やアイコンも併記する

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
- 基準幅は 375px。まず 375px で崩れないように書き、広い画面向けは `sm:` `md:` で足す
- 横スクロールを出さない。長い文字列は折り返す
- タップできる要素は高さ 40px 以上を目安にする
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
- `ui/` 配下のファイルは原則そのまま使う。独自の部品は `src/components/` に作り、中で `ui/` を組み合わせる
