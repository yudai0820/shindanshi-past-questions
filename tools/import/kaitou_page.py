"""年度のページの HTML から、第1次試験の「正解と配点」のページの URL を取り出す。

使い方: python3 kaitou_page.py <HTML ファイル> <年度のページの URL>
見つからなければ何も出力しない。令和元年度は 010_c_h31_shiken/R01_... のように
規則から外れるため、規則で URL を作る前にこれで探す。
"""

import re
import sys
from urllib.parse import urljoin


def main(path: str, page_url: str) -> None:
    html = open(path, "rb").read().decode("utf-8", "replace")
    m = re.search(r"""href\s*=\s*["']([^"']*_1ji_shiken_kaitou\.html)""", html, re.I)
    if m:
        print(urljoin(page_url, m.group(1)))


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
