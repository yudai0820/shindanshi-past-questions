# 検証用（Issue #4）：問題 PDF のテキストと正解 PDF のテキストを読み取り、構造化して JSON にする
# 出力するのは件数・検証結果だけ（問題文はログに出さない）
import json, os, re, sys, unicodedata

Z2H = str.maketrans("０１２３４５６７８９", "0123456789")
MARKERS = "アイウエオ"

def clean_lines(text):
    out = []
    for l in text.split("\n"):
        s = l.rstrip()
        if re.search(r"\.indd\s", s):            # 組版ソフトのフッター
            continue
        if re.fullmatch(r"\s*\d{1,3}\s*", s):     # ページ番号
            continue
        if re.fullmatch(r"\s*[Ａ-Ｇ]\s*", s):     # 科目記号だけの行
            continue
        out.append(s)
    return out

def join(lines):
    return "".join(l.strip() for l in lines if l.strip())

def parse_block(lines):
    """本文と選択肢に分ける。選択肢は行頭の ア〜オ ＋ 空白2つ以上"""
    body, choices, cur, in_group = [], [], None, False
    for l in lines:
        if re.fullmatch(r"\s*〔解答群〕\s*", l):
            in_group = True
            continue
        # 選択肢の行：行頭の ア〜オ ＋ 空白。ア→イ→ウ… の順に現れたものだけを選択肢とみなす（本文中の誤検知を防ぐ）
        expected = MARKERS[len(choices)] if len(choices) < len(MARKERS) else None
        m = re.match(r"^\s*([アイウエオ])(?:\s+(.*))?$", l)
        if m and m.group(1) == expected:
            cur = {"label": m.group(1), "lines": [m.group(2) or ""]}
            choices.append(cur)
            continue
        if cur is not None:
            cur["lines"].append(l)
        else:
            body.append(l)
    chs = [{"label": c["label"], "body": join(c["lines"])} for c in choices]
    return {"body": join(body), "choices": chs, "has_group": in_group}

RAW = {}

def mask(line):
    keep = set("第問アイウエオ〔〕解答群設ａｂｃｄｅ①②③④⑤（）() 　")
    m = "".join(ch if (ch in keep or ch.isascii()) else "○" for ch in line)
    return re.sub("○+", lambda x: f"○{len(x.group())}", m)

def parse_questions(text):
    lines = clean_lines(text)
    qs, cur = [], None
    for l in lines:
        m = re.fullmatch(r"\s*第\s*([０-９0-9]+)\s*問\s*", l)
        if m:
            cur = {"number": int(m.group(1).translate(Z2H)), "lines": []}
            qs.append(cur)
            RAW[cur["number"]] = cur["lines"]
            continue
        if cur is not None:
            cur["lines"].append(l)
    result = []
    for q in qs:
        # 小問（設問）に分ける
        parts, head, sub = [], [], None
        for l in q["lines"]:
            m = re.fullmatch(r"\s*[（(]\s*設問\s*([０-９0-9]+)\s*[）)]\s*(.*)", l)
            if m:
                sub = {"sub": int(m.group(1).translate(Z2H)), "lines": [m.group(2)]}
                parts.append(sub)
                continue
            (sub["lines"] if sub else head).append(l)
        if parts:
            lead = join(head)
            for p in parts:
                b = parse_block(p["lines"])
                result.append({"number": q["number"], "sub_number": p["sub"], "lead": lead, **b})
        else:
            b = parse_block(q["lines"])
            result.append({"number": q["number"], "sub_number": None, "lead": "", **b})
    return result

def parse_answers(text):
    """正解表：2段組みで、小問の2行目以降は「第N問」が省略される。列ごとに直前の問題番号を引き継ぐ"""
    rows, last = [], {}
    pat = re.compile(r"(?:第\s*([0-9０-９]+)\s*問\s+)?(-|(?:設問)?[0-9０-９]+)\s+(\S+)\s+([0-9０-９]+)(?=\s|$)")
    for line in text.split("\n"):
        if "問題" in line and "正解" in line:
            continue
        for m in pat.finditer(line):
            col = 0 if m.start() < 15 else 1  # 左の列は行頭付近から始まる
            if m.group(1):
                last[col] = int(m.group(1).translate(Z2H))
            if col not in last:
                continue
            sub = m.group(2).replace("設問", "")
            rows.append({"number": last[col],
                         "sub_number": None if sub == "-" else int(sub.translate(Z2H)),
                         "answer": m.group(3), "points": int(m.group(4).translate(Z2H))})
    rows.sort(key=lambda r: (r["number"], r["sub_number"] or 0))
    return rows

if __name__ == "__main__":
    qtext = open(sys.argv[1], encoding="utf-8").read()
    atext = open(sys.argv[2], encoding="utf-8").read()
    qs, ans = parse_questions(qtext), parse_answers(atext)
    amap = {(a["number"], a["sub_number"]): a for a in ans}
    ok = 0
    print(f"読み取った問題（小問含む）: {len(qs)} / 正解表の行: {len(ans)} / 配点合計: {sum(a['points'] for a in ans)}")
    verbose = os.environ.get("VERBOSE") == "1"
    if verbose:
        print("番号 小問 本文字数 選択肢数 ラベル 解答群 正解 照合 図表の可能性")
    for q in qs:
        a = amap.get((q["number"], q["sub_number"]))
        labels = "".join(c["label"] for c in q["choices"])
        valid = bool(a) and labels == MARKERS[:len(labels)] and len(labels) >= 4 and a["answer"] in labels and all(c["body"] for c in q["choices"])
        ok += valid
        q["_ok"] = valid
        fig = "あり" if re.search(r"図|表|グラフ|下記の(?:資料|データ)", q["lead"] + q["body"]) else ""
        q["answer"] = a["answer"] if a else None
        q["points"] = a["points"] if a else None
        if verbose or not valid:
            print(f"{q['number']:>3} {q['sub_number'] or '-':>3} {len(q['lead'])+len(q['body']):>6} {len(labels):>4} {labels:<5} {'○' if q['has_group'] else '':<2} {q['answer'] or '?':<2} {'OK' if valid else 'NG':<2} {fig}")
    print(f"検証 OK: {ok} / {len(qs)}")
    ng = [q["number"] for q in qs if not q.get("_ok")]
    for n in sorted(set(ng))[:int(sys.argv[4]) if len(sys.argv) > 4 else 0]:
        print(f"----- 第{n}問（伏せ字）")
        for l in RAW[n]:
            if l.strip():
                print("   |" + mask(l))
    json.dump(qs, open(sys.argv[3], "w", encoding="utf-8"), ensure_ascii=False)
