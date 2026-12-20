"""pdftotext -layout の出力を、構造だけ残して伏せ字にする（#115 の調査用）。

問題文・選択肢・正解表の本文をログに出さないため、許可した文字（数字・問題番号の語・
選択肢の記号・括弧など）以外はすべて「□」に置き換える。行と列の位置はそのまま残す。

使い方:
  python3 -I mask_layout.py <テキスト> [問題番号,…]
  問題番号を指定すると、「第N問」の見出しから次の見出しの直前までの行だけを出す。
"""

import re
import sys

ALLOWED = set(
    "0123456789０１２３４５６７８９"
    "第問設小"
    "アイウエオカキクケコ"
    "abcdefABCDEFａｂｃｄｅ"
    "①②③④⑤⑥⑦⑧⑨⑩ⅠⅡⅢⅣⅤ"
    "（）()〔〕［］[]【】「」・、。,.:：-－―～〜/／"
    "又は全員正解点配又"
    " \u3000\t\f"
)

HEAD = re.compile(r"^[\s\u3000]*第[\s\u3000]*([0-9０-９]+)[\s\u3000]*問")


def to_int(s: str) -> int:
    return int(s.translate(str.maketrans("０１２３４５６７８９", "0123456789")))


def mask(line: str) -> str:
    return "".join(c if c in ALLOWED else "□" for c in line)


def main() -> None:
    with open(sys.argv[1], encoding="utf-8") as f:
        lines = f.read().split("\n")
    targets = None
    if len(sys.argv) > 2 and sys.argv[2].strip():
        targets = {int(x) for x in sys.argv[2].split(",") if x.strip()}
    current = None
    for no, line in enumerate(lines, 1):
        m = HEAD.match(line.replace("\f", ""))
        if m:
            current = to_int(m.group(1))
        if targets is None or current in targets:
            # 改ページは目印に置き換える
            out = mask(line).replace("\f", "<改ページ>")
            print(f"{no:5d}|{out.rstrip()}")


if __name__ == "__main__":
    main()
