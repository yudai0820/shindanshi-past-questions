// Package explain は1次試験の問題の解説を AI で作成する。
package explain

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidOutput は AI の出力が期待した形式でないことを表す。
var ErrInvalidOutput = errors.New("explain: invalid output")

// Choice は選択肢。
type Choice struct {
	Label string
	Body  string
}

// Input は解説の作成に渡す問題。
type Input struct {
	Lead        string
	Body        string
	Choices     []Choice
	AnswerLabel string
}

// WrongReason は誤りの選択肢と、その理由。
type WrongReason struct {
	Label  string
	Reason string
}

// Explanation は作成した解説。
type Explanation struct {
	// Reason は正解の理由。
	Reason string
	// Wrong は正解以外の各選択肢がなぜ誤りか。
	Wrong []WrongReason
}

// Output は Explainer の結果。
type Output struct {
	Explanation Explanation
	Model       string
	// InputTokens・OutputTokens は実際に使ったトークン数（不明なら 0）。
	InputTokens  int
	OutputTokens int
}

// Explainer は解説を作成する。テストではフェイクに差し替える。
type Explainer interface {
	Explain(ctx context.Context, in Input) (Output, error)
}

// Format は解説を、画面に表示・DB に保存する文字列にする。
func Format(e Explanation) string {
	var b strings.Builder
	b.WriteString("【正解の理由】\n")
	b.WriteString(strings.TrimSpace(e.Reason))
	if len(e.Wrong) > 0 {
		b.WriteString("\n\n【誤りの選択肢】")
		for _, w := range e.Wrong {
			fmt.Fprintf(&b, "\n%s：%s", w.Label, strings.TrimSpace(w.Reason))
		}
	}
	return b.String()
}

// Validate は、解説が問題と整合していること（正解以外の全選択肢に理由があること）を確かめる。
func Validate(in Input, e Explanation) error {
	if strings.TrimSpace(e.Reason) == "" {
		return fmt.Errorf("%w: empty reason", ErrInvalidOutput)
	}
	want := map[string]bool{}
	for _, c := range in.Choices {
		if c.Label != in.AnswerLabel {
			want[c.Label] = true
		}
	}
	if len(e.Wrong) != len(want) {
		return fmt.Errorf("%w: wrong count %d, want %d", ErrInvalidOutput, len(e.Wrong), len(want))
	}
	for _, w := range e.Wrong {
		if !want[w.Label] {
			return fmt.Errorf("%w: unexpected label %q", ErrInvalidOutput, w.Label)
		}
		if strings.TrimSpace(w.Reason) == "" {
			return fmt.Errorf("%w: empty reason for %q", ErrInvalidOutput, w.Label)
		}
		delete(want, w.Label)
	}
	return nil
}

// EstimateTokens は文字数から入力トークン数を大まかに見積もる（日本語は1文字 ≒ 1トークンとして多めに見る）。
func EstimateTokens(in Input) int {
	n := len([]rune(in.Lead)) + len([]rune(in.Body))
	for _, c := range in.Choices {
		n += len([]rune(c.Label)) + len([]rune(c.Body))
	}
	return n
}
