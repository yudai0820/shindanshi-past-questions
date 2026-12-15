// Package scoring は2次試験の記述解答を生成AI で採点する。
//
// 生成AI の呼び出しは Scorer インターフェースで抽象化し、テストではフェイクに差し替える。
package scoring

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"
)

// ErrInvalidOutput は AI の出力が期待する形式でないことを表す。
var ErrInvalidOutput = errors.New("scoring: invalid output")

// 観点のキー。出力ではこの順に並べる。
const (
	CriterionIntent     = "intent"
	CriterionEvidence   = "evidence"
	CriterionLogic      = "logic"
	CriterionExpression = "expression"
)

// 評価の記号。
const (
	RatingGood = "good"
	RatingFair = "fair"
	RatingPoor = "poor"
)

var criteria = []struct{ Key, Label string }{
	{CriterionIntent, "題意への対応"},
	{CriterionEvidence, "与件文の根拠"},
	{CriterionLogic, "因果・論理"},
	{CriterionExpression, "表現・字数"},
}

// 採点結果の各項目の長さの上限（文字数）。AI の出力が暴走しても保存・返却が膨らまないようにする。
const (
	maxCommentRunes = 1500
	maxHints        = 6
	maxHintRunes    = 400
)

// Input は採点する1設問分の入力。
type Input struct {
	CaseTitle    string
	CaseBody     string // 与件文
	Intent       string // 出題の趣旨
	QuestionBody string
	CharLimit    int
	Points       int
	Answer       string
}

// Criterion は観点別評価。
type Criterion struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Rating  string `json:"rating"`
	Comment string `json:"comment"`
}

// Result は採点結果。
type Result struct {
	Score    int         `json:"score"`
	MaxScore int         `json:"maxScore"`
	Criteria []Criterion `json:"criteria"`
	Comment  string      `json:"comment"`
	Hints    []string    `json:"hints"`
}

// Output は採点結果と、どのモデル・プロンプトで採点したかの記録。
type Output struct {
	Result        Result
	Model         string
	PromptVersion string
}

// Scorer は記述解答を採点する。
type Scorer interface {
	Score(ctx context.Context, in Input) (Output, error)
}

// aiOutput は AI が返す JSON。点数以外の満点・観点名は、こちらで補う。
type aiOutput struct {
	Score    int `json:"score"`
	Criteria []struct {
		Key     string `json:"key"`
		Rating  string `json:"rating"`
		Comment string `json:"comment"`
	} `json:"criteria"`
	Comment string   `json:"comment"`
	Hints   []string `json:"hints"`
}

// buildResult は AI の出力を検証し、画面に返す形に整える。形式が崩れていれば ErrInvalidOutput。
func buildResult(o aiOutput, maxScore int) (Result, error) {
	if o.Score < 0 || o.Score > maxScore {
		return Result{}, fmt.Errorf("%w: score %d out of range", ErrInvalidOutput, o.Score)
	}
	if len(o.Criteria) != len(criteria) {
		return Result{}, fmt.Errorf("%w: criteria count %d", ErrInvalidOutput, len(o.Criteria))
	}
	res := Result{Score: o.Score, MaxScore: maxScore, Criteria: make([]Criterion, len(criteria))}
	for i, want := range criteria {
		got := o.Criteria[i]
		if got.Key != want.Key {
			return Result{}, fmt.Errorf("%w: criterion %d key %q", ErrInvalidOutput, i, got.Key)
		}
		switch got.Rating {
		case RatingGood, RatingFair, RatingPoor:
		default:
			return Result{}, fmt.Errorf("%w: criterion %q rating %q", ErrInvalidOutput, got.Key, got.Rating)
		}
		if got.Comment == "" || utf8.RuneCountInString(got.Comment) > maxCommentRunes {
			return Result{}, fmt.Errorf("%w: criterion %q comment", ErrInvalidOutput, got.Key)
		}
		res.Criteria[i] = Criterion{Key: want.Key, Label: want.Label, Rating: got.Rating, Comment: got.Comment}
	}
	if o.Comment == "" || utf8.RuneCountInString(o.Comment) > maxCommentRunes {
		return Result{}, fmt.Errorf("%w: comment", ErrInvalidOutput)
	}
	if len(o.Hints) == 0 || len(o.Hints) > maxHints {
		return Result{}, fmt.Errorf("%w: hints count %d", ErrInvalidOutput, len(o.Hints))
	}
	for _, h := range o.Hints {
		if h == "" || utf8.RuneCountInString(h) > maxHintRunes {
			return Result{}, fmt.Errorf("%w: hint", ErrInvalidOutput)
		}
	}
	res.Comment = o.Comment
	res.Hints = o.Hints
	return res, nil
}
