package importer

import (
	"fmt"
	"strings"
)

// Valid は検証を通った問題（正解・配点を結合済み）。
type Valid struct {
	Question
	AnswerLabel string
	Points      int
	// AllCorrect は正解表の正解が「－」の問題（全員正解）。AnswerLabel は「-」。
	AllCorrect bool
}

// AllCorrectLabel は、正解表の正解が「－」（全員正解）のときの正解の記号。
const AllCorrectLabel = "-"

// EmptyChoices は選択肢の本文が空（選択肢が図・グラフ）の選択肢を含むかを返す。
func (q Question) EmptyChoices() bool {
	for _, c := range q.Choices {
		if strings.TrimSpace(c.Body) == "" {
			return true
		}
	}
	return false
}

// Issue は検証に通らなかった問題とその理由。本文は含めない。
type Issue struct {
	Number    int
	SubNumber int
	Reason    string
}

// Result は検証結果。
type Result struct {
	Valid        []Valid
	Issues       []Issue
	QuestionRows int // 読み取った問題（小問含む）
	AnswerRows   int // 正解表の行
	TotalPoints  int // 正解表の配点合計
	// UnmatchedAnswers は、対応する問題が見つからなかった正解表の行。
	UnmatchedAnswers []Issue
}

type key struct{ number, sub int }

// Validate は問題と正解表を照合し、取り込める問題だけを返す。
func Validate(qs []Question, answers []Answer) Result {
	return ValidateWithFigures(qs, answers, nil)
}

// ValidateWithFigures は Validate に加え、figureChoices が true を返す問題は、
// 選択肢の本文が空でもよいとする（選択肢が図・グラフで、問題の画像に含まれる）。
func ValidateWithFigures(qs []Question, answers []Answer, figureChoices func(number, sub int) bool) Result {
	res := Result{QuestionRows: len(qs), AnswerRows: len(answers)}
	amap := make(map[key]Answer, len(answers))
	for _, a := range answers {
		amap[key{a.Number, a.SubNumber}] = a
		res.TotalPoints += a.Points
	}
	seen := make(map[key]bool, len(qs))
	for _, q := range qs {
		k := key{q.Number, q.SubNumber}
		var reasons []string
		if seen[k] {
			reasons = append(reasons, "問題番号が重複している")
		}
		seen[k] = true

		n := len(q.Choices)
		if n < 4 || n > 5 {
			reasons = append(reasons, fmt.Sprintf("選択肢が%d個", n))
		}
		markerRunes := []rune(markers)
		for i, c := range q.Choices {
			if i >= len(markerRunes) || c.Label != string(markerRunes[i]) {
				reasons = append(reasons, "選択肢の記号がアから連番でない")
				break
			}
		}
		for _, c := range q.Choices {
			if strings.TrimSpace(c.Body) == "" && (figureChoices == nil || !figureChoices(q.Number, q.SubNumber)) {
				reasons = append(reasons, "選択肢の本文が空")
				break
			}
		}
		a, ok := amap[k]
		if !ok {
			reasons = append(reasons, "正解表に対応する行がない")
		} else if a.Label != AllCorrectLabel {
			found := false
			for _, c := range q.Choices {
				if c.Label == a.Label {
					found = true
				}
			}
			if !found {
				reasons = append(reasons, "正解の記号が選択肢にない")
			}
		}
		if len(reasons) > 0 {
			res.Issues = append(res.Issues, Issue{q.Number, q.SubNumber, strings.Join(reasons, "、")})
			continue
		}
		res.Valid = append(res.Valid, Valid{Question: q, AnswerLabel: a.Label, Points: a.Points, AllCorrect: a.Label == AllCorrectLabel})
	}
	for _, a := range answers {
		if !seen[key{a.Number, a.SubNumber}] {
			res.UnmatchedAnswers = append(res.UnmatchedAnswers, Issue{a.Number, a.SubNumber, "問題 PDF に対応する問題がない"})
		}
	}
	return res
}
