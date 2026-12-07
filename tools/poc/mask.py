# 検証用：テキストの構造だけを見るため、本文の文字を伏せ字にする（問題文をログに出さない）
import re, sys
KEEP = set("第問アイウエオカ〔〕［］【】()（）解答群設問ａｂｃｄｅＡＢＣＤＥ①②③④⑤⑥⑦⑧⑨⑩0123456789０１２３４５６７８９:：・、。 　\t-─|")
def mask(line):
    return "".join(ch if (ch in KEEP or ch.isascii()) else "○" for ch in line.rstrip("\n"))
path, start, n = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
lines = open(path, encoding="utf-8").read().split("\n")
for i, l in enumerate(lines[start:start+n], start):
    m = re.sub("○+", lambda x: f"○{len(x.group())}", mask(l))
    print(f"{i:5d}|{m}")
