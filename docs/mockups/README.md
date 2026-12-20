# 承認済みモック

主要2画面のモック（Issue #3、2026-12-07 にオーナーが承認）。実装はこの見た目に合わせる。
各ファイルは HTML（デザインツールの形式）で、`style` 属性に色・余白・文字サイズがそのまま書いてある。数値は `docs/ui.md` のトークンに置き換えて実装する。

| ファイル | 画面 | 幅 |
| --- | --- | --- |
| `HomeMobile.html` | トップ：1次／2次のスライド切り替え（1次を選択中、Issue #101） | 375px |
| `Exam1MobileBefore.dc.html` | 1次 問題演習：解答前 | 375px |
| `Exam1MobileAnswered.dc.html` | 1次 問題演習：解答後（不正解の例） | 375px |
| `Exam1Desktop.dc.html` | 1次 問題演習：解答後 | PC |
| `Exam2MobileBefore.dc.html` | 2次 解答：採点前（与件文／設問のタブ） | 375px |
| `Exam2MobileScoring.dc.html` | 2次 解答：採点中 | 375px |
| `Exam2MobileResult.dc.html` | 2次 解答：採点結果 | 375px |
| `Exam2DesktopBefore.dc.html` | 2次 解答：採点前（左右分割） | PC |
| `Exam2DesktopResult.dc.html` | 2次 解答：採点結果 | PC |

- PC 用のモック（`*Desktop*`）は参考扱い。スマホファーストの方針（`docs/ui.md`）により、PC でもスマホのレイアウトを中央に表示するので、実装は 375px のモックに合わせる（2列・左右分割は採用しない）
- 与件文・設問・選択肢はモック用のサンプルで、実際の過去問ではない
- `Exam2DesktopResult` の与件文の黄色の強調（AI が根拠と判断した箇所）は提案段階で、要件には含めない
