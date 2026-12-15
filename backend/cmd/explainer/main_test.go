package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/explain"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type fakeStore struct {
	todo  []store.UnexplainedQuestion
	saved map[string]string
	// 保存時にすでに解説があった扱いにする問題
	taken map[string]bool
}

func (f *fakeStore) ListUnexplained(_ context.Context, _, _ int) ([]store.UnexplainedQuestion, error) {
	var out []store.UnexplainedQuestion
	for _, q := range f.todo {
		if _, done := f.saved[q.ID]; !done {
			out = append(out, q)
		}
	}
	return out, nil
}

func (f *fakeStore) SaveExplanation(_ context.Context, id, text, _ string) (bool, error) {
	if f.taken[id] {
		return false, nil
	}
	if f.saved == nil {
		f.saved = map[string]string{}
	}
	f.saved[id] = text
	return true, nil
}

type fakeExplainer struct {
	calls int
	fail  map[string]bool // Body が一致したら失敗
	// upstream が true なら、すべての呼び出しを API の呼び出し失敗にする
	upstream bool
}

func (f *fakeExplainer) Explain(_ context.Context, in explain.Input) (explain.Output, error) {
	f.calls++
	if f.upstream {
		return explain.Output{}, explain.ErrUpstream
	}
	if f.fail[in.Body] {
		return explain.Output{}, errors.New("boom")
	}
	e := explain.Explanation{Reason: "理由"}
	for _, c := range in.Choices {
		if c.Label != in.AnswerLabel {
			e.Wrong = append(e.Wrong, explain.WrongReason{Label: c.Label, Reason: "誤り"})
		}
	}
	return explain.Output{Explanation: e, Model: "fake", InputTokens: 10, OutputTokens: 5}, nil
}

func question(id, body string) store.UnexplainedQuestion {
	return store.UnexplainedQuestion{
		ID: id, Year: 2026, Number: 1, Body: body, AnswerLabel: "ア",
		Choices: []store.Choice{{Label: "ア", Body: "a"}, {Label: "イ", Body: "b"}},
	}
}

func newDeps(st *fakeStore, ex *fakeExplainer, out *bytes.Buffer) deps {
	return deps{
		openStore:    func() (questionStore, func(), error) { return st, func() {}, nil },
		newExplainer: func() (explain.Explainer, error) { return ex, nil },
		out:          out,
	}
}

func TestRunSavesAndIsRerunnable(t *testing.T) {
	st := &fakeStore{todo: []store.UnexplainedQuestion{question("q1", "x"), question("q2", "y")}}
	ex := &fakeExplainer{}
	var out bytes.Buffer
	if err := run(context.Background(), nil, newDeps(st, ex, &out)); err != nil {
		t.Fatal(err)
	}
	if len(st.saved) != 2 || ex.calls != 2 {
		t.Fatalf("saved=%d calls=%d", len(st.saved), ex.calls)
	}
	if !strings.Contains(out.String(), "見積もり") {
		t.Errorf("見積もりが表示されていない: %s", out.String())
	}
	if !strings.Contains(st.saved["q1"], "【正解の理由】") || !strings.Contains(st.saved["q1"], "イ：誤り") {
		t.Errorf("保存された解説の形式が違う: %q", st.saved["q1"])
	}

	// 再実行：解説がある問題はスキップされ、API を呼ばない
	ex.calls = 0
	out.Reset()
	if err := run(context.Background(), nil, newDeps(st, ex, &out)); err != nil {
		t.Fatal(err)
	}
	if ex.calls != 0 {
		t.Errorf("再実行で API を呼んだ: %d", ex.calls)
	}
}

func TestRunDryRunDoesNotCall(t *testing.T) {
	st := &fakeStore{todo: []store.UnexplainedQuestion{question("q1", "x")}}
	ex := &fakeExplainer{}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"--dry-run"}, newDeps(st, ex, &out)); err != nil {
		t.Fatal(err)
	}
	if ex.calls != 0 || len(st.saved) != 0 {
		t.Errorf("dry-run で API・保存が走った")
	}
	if !strings.Contains(out.String(), "対象 1 件") {
		t.Errorf("件数が出ていない: %s", out.String())
	}
}

func TestRunLimit(t *testing.T) {
	st := &fakeStore{todo: []store.UnexplainedQuestion{question("q1", "x"), question("q2", "y"), question("q3", "z")}}
	ex := &fakeExplainer{}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"--limit", "2"}, newDeps(st, ex, &out)); err != nil {
		t.Fatal(err)
	}
	if ex.calls != 2 {
		t.Errorf("calls = %d, want 2", ex.calls)
	}
}

func TestRunContinuesAfterFailureAndReportsError(t *testing.T) {
	st := &fakeStore{todo: []store.UnexplainedQuestion{question("q1", "bad"), question("q2", "ok")}}
	ex := &fakeExplainer{fail: map[string]bool{"bad": true}}
	var out bytes.Buffer
	err := run(context.Background(), nil, newDeps(st, ex, &out))
	if err == nil {
		t.Fatal("失敗があるのにエラーにならない")
	}
	if _, ok := st.saved["q2"]; !ok {
		t.Error("失敗した問題の後ろが処理されていない")
	}
	if strings.Contains(out.String(), "bad") {
		t.Error("問題文をログに出している")
	}
}

func TestRunSkipsWhenAlreadyTaken(t *testing.T) {
	st := &fakeStore{todo: []store.UnexplainedQuestion{question("q1", "x")}, taken: map[string]bool{"q1": true}}
	var out bytes.Buffer
	if err := run(context.Background(), nil, newDeps(st, &fakeExplainer{}, &out)); err != nil {
		t.Fatal(err)
	}
	if len(st.saved) != 0 || !strings.Contains(out.String(), "スキップ 1 件") {
		t.Errorf("上書きしてしまった: %s", out.String())
	}
}

func TestRunRejectsBadFlags(t *testing.T) {
	for _, args := range [][]string{{"--subject", "Z"}, {"--year", "5"}, {"--limit", "-1"}} {
		var out bytes.Buffer
		if err := run(context.Background(), args, newDeps(&fakeStore{}, &fakeExplainer{}, &out)); err == nil {
			t.Errorf("%v がエラーにならない", args)
		}
	}
}

func TestRunStopsAfterConsecutiveUpstreamErrors(t *testing.T) {
	var todo []store.UnexplainedQuestion
	for _, id := range []string{"q1", "q2", "q3", "q4", "q5"} {
		todo = append(todo, question(id, id))
	}
	st := &fakeStore{todo: todo}
	ex := &fakeExplainer{upstream: true}
	err := run(context.Background(), nil, newDeps(st, ex, &bytes.Buffer{}))
	if !errors.Is(err, explain.ErrUpstream) {
		t.Fatalf("err = %v", err)
	}
	if ex.calls != maxUpstreamStreak {
		t.Errorf("calls = %d, want %d", ex.calls, maxUpstreamStreak)
	}
}
