// Package importer は公式の問題 PDF・正解 PDF のテキストから 1次試験の過去問を読み取る。
//
// 入力は `pdftotext -layout` の出力。問題文・選択肢の本文はログに出さないこと。
package importer

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const markers = "アイウエオ"

// Choice は選択肢。
type Choice struct {
	Label string
	Body  string
}

// Question は問題 PDF から読み取った問題（小問ごとに1件）。
type Question struct {
	Number    int
	SubNumber int // 小問なしは 0
	Lead      string
	Body      string
	Choices   []Choice
	HasGroup  bool // 「〔解答群〕」を含む
}

// Answer は正解 PDF から読み取った正解表の1行。
type Answer struct {
	Number    int
	SubNumber int // 小問なしは 0
	Label     string
	Points    int
}

// 全角スペース（U+3000）も空白として扱う（Go の \s は全角スペースを含まないため）
var (
	reFooter   = regexp.MustCompile(`\.indd[\s\x{3000}]`)
	rePageNo   = regexp.MustCompile(`^[\s\x{3000}]*\d{1,3}[\s\x{3000}]*$`)
	reSubject  = regexp.MustCompile(`^[\s\x{3000}]*[Ａ-Ｇ][\s\x{3000}]*$`)
	reGroup    = regexp.MustCompile(`^[\s\x{3000}]*〔解答群〕[\s\x{3000}]*$`)
	reChoice   = regexp.MustCompile(`^[\s\x{3000}]*([アイウエオ])(?:[\s\x{3000}]+(.*))?$`)
	reQuestion = regexp.MustCompile(`^[\s\x{3000}]*第[\s\x{3000}]*([０-９0-9]+)[\s\x{3000}]*問[\s\x{3000}]*$`)
	reSub      = regexp.MustCompile(`^[\s\x{3000}]*[（(][\s\x{3000}]*設問[\s\x{3000}]*([０-９0-9]+)[\s\x{3000}]*[）)][\s\x{3000}]*(.*)$`)
	// 正解表の1行。設問欄は「-」（全角のハイフン・長音・ダッシュも）・「設問N」・数字、または空（小問なし）。
	// 設問欄が空のとき（「第8問　ウ　4」）は、「第N問」がある行だけを読む。
	// 「設問N」の前に注記の記号が付いていてもよい。配点が「-」の行（正解が「－」の行）も読む。
	reAnswer = regexp.MustCompile(`(?:第[\s\x{3000}]*([0-9０-９]+)[\s\x{3000}]*問[\s\x{3000}]+(?:(?:[^\s\x{3000}0-9０-９]{0,2}設問[\s\x{3000}]*)?([0-9０-９]+|[-－ー―])[\s\x{3000}]+)?|(?:[^\s\x{3000}0-9０-９]{0,2}設問[\s\x{3000}]*)?([0-9０-９]+|[-－ー―])[\s\x{3000}]+)([^\s\x{3000}]+)[\s\x{3000}]+([0-9０-９]+|[-－ー―])(?:[\s\x{3000}]|$)`)
	reDash   = regexp.MustCompile(`^[-－ー―]$`)
	reFigure   = regexp.MustCompile(`図|表|グラフ|下記の(?:資料|データ)`)

	digits = strings.NewReplacer("０", "0", "１", "1", "２", "2", "３", "3", "４", "4",
		"５", "5", "６", "6", "７", "7", "８", "8", "９", "9")
)

func toInt(s string) int {
	n, _ := strconv.Atoi(digits.Replace(s))
	return n
}

// HasFigure は図表を含む可能性があるかを返す。
func (q Question) HasFigure() bool {
	return reFigure.MatchString(q.Lead + q.Body)
}

func cleanLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		s := strings.TrimRight(l, " \t\r")
		if reFooter.MatchString(s) || rePageNo.MatchString(s) || reSubject.MatchString(s) {
			continue
		}
		out = append(out, s)
	}
	return dropRubyLines(out)
}

// questionRubyMinExtraIndent は、1次の問題 PDF でルビの行とみなす字下げの深さ（本文の基準との差）。
// 選択肢の折り返し行は選択肢の記号の分（数文字）だけ深く字下げされるため、それより十分深い行だけをルビとみなす。
const questionRubyMinExtraIndent = 8

// dropRubyLines は、ふりがな（ルビ）だけの行を取り除く（#84）。
// ルビは漢字の上に置かれるため、本文の基準の字下げより深い位置にある、ひらがな・カタカナと空白だけの短い行をルビとみなす。
// 選択肢の行（「ア　…」）や、本文と同じ字下げの行（折り返しでひらがなだけになった本文）は残す。
func dropRubyLines(lines []string) []string {
	var nonEmpty []string
	for _, l := range lines {
		if strings.TrimSpace(strings.Trim(l, "　")) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	base := modeIndent(nonEmpty)
	out := lines[:0:0]
	for _, l := range lines {
		t := strings.TrimSpace(strings.Trim(l, "　"))
		if t != "" && !reChoice.MatchString(l) && isRubyLine(t) && indentWidth(l) >= base+questionRubyMinExtraIndent {
			continue
		}
		out = append(out, l)
	}
	return out
}

func join(lines []string) string {
	return joinWith(lines, "")
}

// reItem は、行頭の項目の記号（a〜e・ａ〜ｅ、①〜⑩、（１）〜（９）・(1)〜(9)）。
// 「ａ社」のような語と区別するため、記号の後に空白か「：」「:」が続くものだけを項目とみなす。
var reItem = regexp.MustCompile(`^(?:[a-eａ-ｅ][\s　：:]|[①-⑩]|[（(][1-9１-９][）)])`)

// joinWith は行をつなぐ。行頭が項目の記号の行の前には sep を入れる（文の途中の折り返しはそのままつなぐ）。
// 本文では sep を改行にして項目ごとに行を分け、選択肢では全角スペースにして区切りを残す。
func joinWith(lines []string, sep string) string {
	var b strings.Builder
	for _, l := range lines {
		t := strings.TrimSpace(strings.Trim(l, "　"))
		if t == "" {
			continue
		}
		if sep != "" && b.Len() > 0 && reItem.MatchString(t) {
			b.WriteString(sep)
		}
		b.WriteString(t)
	}
	return b.String()
}

type block struct {
	body     string
	choices  []Choice
	hasGroup bool
}

// parseBlock は本文と選択肢に分ける。選択肢は行頭の ア〜オ を、ア から順に現れたものだけとみなす。
func parseBlock(lines []string) block {
	markerRunes := []rune(markers)
	var body []string
	var labels []string
	var chLines [][]string
	hasGroup := false
	cur := -1
	for _, l := range lines {
		if reGroup.MatchString(l) {
			hasGroup = true
			continue
		}
		if len(labels) < len(markerRunes) {
			expected := string(markerRunes[len(labels)])
			if m := reChoice.FindStringSubmatch(l); m != nil && m[1] == expected {
				labels = append(labels, m[1])
				chLines = append(chLines, []string{m[2]})
				cur = len(labels) - 1
				continue
			}
		}
		if cur >= 0 {
			chLines[cur] = append(chLines[cur], l)
		} else {
			body = append(body, l)
		}
	}
	chs := make([]Choice, len(labels))
	for i := range labels {
		chs[i] = Choice{Label: labels[i], Body: joinWith(chLines[i], "　")}
	}
	return block{body: joinWith(body, "\n"), choices: chs, hasGroup: hasGroup}
}

// ParseQuestions は問題 PDF のテキストから問題（小問含む）を取り出す。
func ParseQuestions(text string) []Question {
	type rawQ struct {
		number int
		lines  []string
	}
	var qs []*rawQ
	var cur *rawQ
	for _, l := range cleanLines(text) {
		if m := reQuestion.FindStringSubmatch(l); m != nil {
			cur = &rawQ{number: toInt(m[1])}
			qs = append(qs, cur)
			continue
		}
		if cur != nil {
			cur.lines = append(cur.lines, l)
		}
	}

	var result []Question
	for _, q := range qs {
		type part struct {
			sub   int
			lines []string
		}
		var parts []*part
		var head []string
		var sub *part
		for _, l := range q.lines {
			if m := reSub.FindStringSubmatch(l); m != nil {
				sub = &part{sub: toInt(m[1]), lines: []string{m[2]}}
				parts = append(parts, sub)
				continue
			}
			if sub != nil {
				sub.lines = append(sub.lines, l)
			} else {
				head = append(head, l)
			}
		}
		if len(parts) > 0 {
			lead := joinWith(head, "\n")
			for _, p := range parts {
				b := parseBlock(p.lines)
				result = append(result, Question{Number: q.number, SubNumber: p.sub, Lead: lead,
					Body: b.body, Choices: b.choices, HasGroup: b.hasGroup})
			}
		} else {
			b := parseBlock(q.lines)
			result = append(result, Question{Number: q.number, Body: b.body, Choices: b.choices, HasGroup: b.hasGroup})
		}
	}
	return result
}

// ParseAnswers は正解 PDF のテキストから「問題・設問・正解・配点」を取り出す。
//
// 正解表は2段組みで、小問の2行目以降は「第N問」が省略される。列ごとに直前の問題番号を引き継ぐ。
func ParseAnswers(text string) []Answer {
	var rows []Answer
	last := map[int]int{}
	// 右列の先頭が「設問N」で始まる（第N問がない）行は、左列の最後の問題の小問が表の折り返しで右列に続いたもの。
	// 左列の最後の問題が決まるまで待つ。
	var pending []Answer
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "問題") && strings.Contains(line, "正解") {
			continue
		}
		for _, loc := range reAnswer.FindAllStringSubmatchIndex(line, -1) {
			group := func(i int) string {
				if loc[2*i] < 0 {
					return ""
				}
				return line[loc[2*i]:loc[2*i+1]]
			}
			col := 0
			if utf8.RuneCountInString(line[:loc[0]]) >= 15 {
				col = 1
			}
			hasNum := group(1) != ""
			if hasNum {
				last[col] = toInt(group(1))
			}
			sub := group(2) + group(3)
			subNo := 0
			if !reDash.MatchString(sub) {
				subNo = toInt(sub)
			}
			label := group(4)
			if reDash.MatchString(label) {
				label = "-" // 正解が「－」（全員正解の可能性）
			}
			row := Answer{SubNumber: subNo, Label: label, Points: toInt(group(5))}
			if num, ok := last[col]; ok {
				row.Number = num
				rows = append(rows, row)
			} else if col == 1 && !hasNum && subNo > 0 {
				pending = append(pending, row)
			}
		}
	}
	if n, ok := last[0]; ok {
		for _, row := range pending {
			row.Number = n
			rows = append(rows, row)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Number != rows[j].Number {
			return rows[i].Number < rows[j].Number
		}
		return rows[i].SubNumber < rows[j].SubNumber
	})
	return rows
}
