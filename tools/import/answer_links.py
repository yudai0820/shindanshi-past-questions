"""1次試験の「正解と配点」のページの HTML から、科目ごとの正解 PDF のリンクを取り出す。

使い方: python3 answer_links.py <HTML ファイル> <ページの URL>
出力: 1行に「科目記号 リンク」（例: "A attach/test/r07/1ji_seikai/2025a.pdf"）

ファイル名は年度によって形式が違う（例: 2025a.pdf、d_v2_20250902.pdf）ため、
リンクの直前にある科目名から科目を判定する。正解の訂正のお知らせ・試験案内の PDF は除く。
訂正後の正解 PDF（例: 2021g_teisei.pdf）は取り込みの対象とし、同じ科目に訂正前の PDF もあれば訂正後を優先する。
"""

import html
import re
import sys
from urllib.parse import urljoin, urlparse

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
# 訂正のお知らせ（seikai_teisei.pdf など）・試験案内・正誤表はファイル名で除く。
# 「2021g_teisei.pdf」のような訂正後の正解 PDF は除かない
EXCLUDE = re.compile(r"annai|seigo|^(seikai_)?teisei", re.I)
CORRECTED = re.compile(r"teisei", re.I)


def main(path: str, page_url: str) -> None:
    data = open(path, "rb").read()
    # ページの文字コードは年度によって違う（UTF-8 / Shift_JIS）
    for enc in ("utf-8", "cp932", "euc_jp"):
        try:
            raw = data.decode(enc)
            break
        except UnicodeDecodeError:
            continue
    else:
        raw = data.decode("utf-8", errors="replace")
    found: dict[str, str] = {}
    for m in re.finditer(r"""href\s*=\s*["']([^"']+\.pdf)["']""", raw, re.I):
        href = m.group(1)
        basename = href.rsplit("/", 1)[-1]
        if EXCLUDE.search(basename):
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
        # 絶対 URL・ルートからのパス・相対パス（../）を、ページの URL を基準にサイトのルートからのパスにそろえる
        path = urlparse(urljoin(page_url, href)).path.lstrip("/")
        # 同じ科目で複数あれば最初のもの。ただし訂正後の PDF があればそちらを優先する
        if key not in found or (CORRECTED.search(basename) and not CORRECTED.search(found[key])):
            found[key] = path
    pdfs = len(re.findall(r"\.pdf", raw, re.I))
    print(f"PDF へのリンク {pdfs} 件 / 科目を判定できた {len(found)} 件", file=sys.stderr)
    for key in sorted(found):
        print(key, found[key])


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
