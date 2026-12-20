package importer

import (
	"fmt"
	"regexp"
	"strings"
)

// 2次試験（筆記）の問題 PDF の読み取り。
// PDF は「1ページ目：注意事項 → 与件文 → 最後のページ：第N問（配点N点）と設問」の構成。

var (
	reCaseQuestion = regexp.MustCompile(`^[\s\x{3000}]*第[\s\x{3000}]*([０-９0-9]+)[\s\x{3000}]*問[\s\x{3000}]*[（(][\s\x{3000}]*配点[\s\x{3000}]*([０-９0-9]+)[\s\x{3000}]*点[\s\x{3000}]*[）)][\s\x{3000}]*(.*)$`)
	reCaseSubPts   = regexp.MustCompile(`^[（(][\s\x{3000}]*配点[\s\x{3000}]*([０-９0-9]+)[\s\x{3000}]*点[\s\x{3000}]*[）)]`)
	reCharLimit    = regexp.MustCompile(`([０-９0-9]+)[\s\x{3000}]*字以内`)
)

// CaseQuestion は2次の設問。
type CaseQuestion struct {
	Number    int
	SubNumber int // 小問なしは 0
	Body      string
	CharLimit int // 「N字以内」が無い（計算問題など）ときは 0
	Points    int
}

// Case は2次の事例（与件文と設問）。
type Case struct {
	Body      string
	Questions []CaseQuestion
}

// ParseCase は2次の問題 PDF のテキスト（pdftotext -layout の出力）から与件文と設問を取り出す。
func ParseCase(text string) (Case, error) {
	raw := strings.Split(text, "\n")
	// 1ページ目（注意事項）を飛ばす：最初の組版フッターの次の行から。
	// 2022年度以前の PDF には組版フッター（.indd）が無いため、pdftotext の改ページ（\f）を区切りにする
	start := -1
	for i, l := range raw {
		if reFooter.MatchString(l) {
			start = i + 1
			break
		}
	}
	if start < 0 {
		for i, l := range raw {
			if strings.Contains(l, "\f") {
				start = i
				break
			}
		}
	}
	if start < 0 {
		return Case{}, fmt.Errorf("parse case: 1ページ目の区切り（フッター・改ページ）が見つからない")
	}
	lines := cleanLines(strings.ReplaceAll(strings.Join(raw[start:], "\n"), "\f", "\n"))

	qStart := -1
	for i, l := range lines {
		if reCaseQuestion.MatchString(l) {
			qStart = i
			break
		}
	}
	if qStart < 0 {
		return Case{}, fmt.Errorf("parse case: 設問（第N問（配点N点））が見つからない")
	}
	c := Case{Body: joinParagraphs(lines[:qStart])}

	type qb struct {
		number, points int
		lines          []string
	}
	var qs []*qb
	for _, l := range lines[qStart:] {
		if m := reCaseQuestion.FindStringSubmatch(l); m != nil {
			qs = append(qs, &qb{number: toInt(m[1]), points: toInt(m[2]), lines: []string{m[3]}})
			continue
		}
		qs[len(qs)-1].lines = append(qs[len(qs)-1].lines, l)
	}

	for _, q := range qs {
		type sb struct {
			sub    int
			points int
			lines  []string
		}
		var head []string
		var subs []*sb
		for _, l := range q.lines {
			if m := reSub.FindStringSubmatch(l); m != nil {
				s := &sb{sub: toInt(m[1])}
				rest := strings.TrimSpace(m[2])
				if pm := reCaseSubPts.FindStringSubmatch(rest); pm != nil {
					s.points = toInt(pm[1])
					rest = strings.TrimSpace(rest[len(pm[0]):])
				}
				s.lines = []string{rest}
				subs = append(subs, s)
				continue
			}
			if len(subs) > 0 {
				subs[len(subs)-1].lines = append(subs[len(subs)-1].lines, l)
			} else {
				head = append(head, l)
			}
		}
		if len(subs) == 0 {
			body := join(q.lines)
			c.Questions = append(c.Questions, CaseQuestion{
				Number: q.number, Body: body, CharLimit: charLimit(body), Points: q.points,
			})
			continue
		}
		// 小問：共通の前文を各小問の先頭に付ける。配点の書かれていない小問には、
		// 問題の配点から書かれている分を引いた残りを均等に分ける（端数は最初の対象の小問）
		lead := join(head)
		assigned, unassigned := 0, 0
		for _, s := range subs {
			assigned += s.points
			if s.points == 0 {
				unassigned++
			}
		}
		share, rem := 0, 0
		if unassigned > 0 && q.points > assigned {
			share, rem = (q.points-assigned)/unassigned, (q.points-assigned)%unassigned
		}
		first := true
		for _, s := range subs {
			body := join(s.lines)
			if lead != "" {
				body = lead + "\n" + body
			}
			pts := s.points
			if pts == 0 {
				pts = share
				if first {
					pts += rem
					first = false
				}
			}
			c.Questions = append(c.Questions, CaseQuestion{
				Number: q.number, SubNumber: s.sub, Body: body, CharLimit: charLimit(join(s.lines)), Points: pts,
			})
		}
	}
	return c, nil
}

func charLimit(s string) int {
	m := reCharLimit.FindAllStringSubmatch(s, -1)
	if len(m) == 0 {
		return 0
	}
	return toInt(m[len(m)-1][1])
}

// joinParagraphs は与件文の行をつなぐ。
// PDF のレイアウトのずれで行ごとに字下げが少し違うため、最も多い字下げ（本文の基準）より深く、
// かつ直前の行が文の終わり（。」）で終わっている行だけを段落の書き出しとみなして改行する。
// ふりがな（ルビ）だけの行は取り除く。ルビは漢字の上に置かれるため、本文の基準より大きく字下げされた行だけを対象にする
// （折り返しでひらがなだけになった本文の行を消さないため）。
func joinParagraphs(lines []string) string {
	var nonEmpty []string
	for _, l := range lines {
		if strings.TrimSpace(strings.Trim(l, "　")) != "" {
			nonEmpty = append(nonEmpty, l)
		}
	}
	base := modeIndent(nonEmpty)
	var kept []string
	for _, l := range nonEmpty {
		t := strings.TrimSpace(strings.Trim(l, "　"))
		if isRubyLine(t) && indentWidth(l) >= base+rubyMinExtraIndent {
			continue
		}
		kept = append(kept, l)
	}
	var b strings.Builder
	prevEnd := true
	for _, l := range kept {
		t := strings.TrimSpace(strings.Trim(l, "　"))
		if b.Len() > 0 && prevEnd && indentWidth(l) >= base+paragraphMinExtraIndent {
			b.WriteString("\n")
		}
		b.WriteString(t)
		prevEnd = strings.HasSuffix(t, "。") || strings.HasSuffix(t, "」") || strings.HasSuffix(t, "）")
	}
	return b.String()
}

// paragraphMinExtraIndent は、段落の書き出しとみなす字下げの深さ（本文の基準との差）。
// 公式の PDF では、段落の書き出しの全角の字下げが pdftotext -layout で1つ深い字下げになる。
const paragraphMinExtraIndent = 1

// rubyMinExtraIndent は、ルビの行とみなす字下げの深さ（本文の基準との差）。
const rubyMinExtraIndent = 4

// indentWidth は行頭の空白の幅（全角の空白は2）。
func indentWidth(l string) int {
	n := 0
	for _, r := range l {
		switch r {
		case ' ':
			n++
		case '　':
			n += 2
		default:
			return n
		}
	}
	return n
}

// modeIndent は最も多くの行で使われている字下げの幅（同数なら小さい方）。
func modeIndent(lines []string) int {
	count := map[int]int{}
	for _, l := range lines {
		count[indentWidth(l)]++
	}
	best, bestN := 0, -1
	for w, n := range count {
		if n > bestN || (n == bestN && w < best) {
			best, bestN = w, n
		}
	}
	return best
}

// isRubyLine は、ふりがな（ルビ）だけの行か。ひらがな・カタカナと空白だけで、文字数が少なく、句読点がない行をルビとみなす。
func isRubyLine(t string) bool {
	n := 0
	for _, r := range t {
		switch {
		case r == ' ' || r == '　':
			continue
		case (r >= 'ぁ' && r <= 'ゖ') || (r >= 'ァ' && r <= 'ヺ') || r == 'ー':
			n++
		default:
			return false
		}
	}
	return n > 0 && n <= 8
}

// CaseIssue は取り込めない（または要確認の）設問と理由。
type CaseIssue struct {
	Number, SubNumber int
	Reason            string
}

// ValidateCase は事例を検証し、取り込める設問と、取り込まない設問の理由を返す。
// 与件文が空・設問が無い場合はエラー。配点合計が100でないときは警告として返す。
func ValidateCase(c Case) (valid []CaseQuestion, issues []CaseIssue, warnings []string, err error) {
	if strings.TrimSpace(c.Body) == "" {
		return nil, nil, nil, fmt.Errorf("validate case: 与件文が空")
	}
	if len(c.Questions) == 0 {
		return nil, nil, nil, fmt.Errorf("validate case: 設問が無い")
	}
	seen := map[[2]int]bool{}
	total := 0
	for _, q := range c.Questions {
		key := [2]int{q.Number, q.SubNumber}
		switch {
		case seen[key]:
			issues = append(issues, CaseIssue{q.Number, q.SubNumber, "番号の重複"})
		case strings.TrimSpace(q.Body) == "":
			issues = append(issues, CaseIssue{q.Number, q.SubNumber, "設問文が空"})
		case q.CharLimit <= 0:
			issues = append(issues, CaseIssue{q.Number, q.SubNumber, "制限字数（N字以内）が無い（計算問題など）"})
		case q.Points <= 0:
			issues = append(issues, CaseIssue{q.Number, q.SubNumber, "配点が無い"})
		default:
			valid = append(valid, q)
		}
		seen[key] = true
		total += q.Points
	}
	if total != 100 {
		warnings = append(warnings, fmt.Sprintf("配点合計が %d（100 ではない）", total))
	}
	return valid, issues, warnings, nil
}
