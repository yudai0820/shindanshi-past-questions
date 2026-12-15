"""1次試験の「正解と配点」のページの HTML から、科目ごとの正解 PDF のリンクを取り出す。

使い方: python3 answer_links.py <HTML ファイル>
出力: 1行に「科目記号 リンク」（例: "A attach/test/r07/1ji_seikai/2025a.pdf"）

ファイル名は年度によって形式が違う（例: 2025a.pdf、d_v2_20250902.pdf）ため、
リンクの直前にある科目名から科目を判定する。正解の訂正のお知らせ・試験案内の PDF は除く。
"""

import html
import re
import sys

# 科目名の手がかりと科目記号（「企業経営理論」と「中小企業経営」を区別するため、長い語で判定する）
SUBJECTS = [
    ("経済学", "A"),
    ("財務", "B"),
    ("企業経営理論", "C"),
    ("運営管理", "D"),
    ("経営法務", "E"),
    ("経営情報", "F"),
    ("中小企業経営", "G"),
]
EXCLUDE = re.compile(r"teisei|annai|seigo", re.I)


def main(path: str) -> None:
    raw = open(path, encoding="utf-8", errors="replace").read()
    found: dict[str, str] = {}
    for m in re.finditer(r'href="([^"]+\.pdf)"', raw, re.I):
        href = m.group(1)
        if EXCLUDE.search(href):
            continue
        # リンクの直前（とリンク文字列）の本文から、いちばん近くに出てくる科目名を探す
        end = raw.find("</a>", m.end())
        context = raw[max(0, m.start() - 600) : end if end != -1 else m.end()]
        text = html.unescape(re.sub(r"<[^>]+>", "", context))
        best = None
        for word, key in SUBJECTS:
            pos = text.rfind(word)
            if pos != -1 and (best is None or pos > best[0]):
                best = (pos, key)
        if best is None:
            continue
        key = best[1]
        if key not in found:  # 同じ科目で複数あれば最初のもの
            found[key] = re.sub(r"^(https?://[^/]+)?/", "", href)
    for key in sorted(found):
        print(key, found[key])


if __name__ == "__main__":
    main(sys.argv[1])
