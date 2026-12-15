package explain

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var testInput = Input{
	Body:        "問題",
	AnswerLabel: "イ",
	Choices:     []Choice{{Label: "ア", Body: "a"}, {Label: "イ", Body: "b"}, {Label: "ウ", Body: "c"}},
}

// toolResponse は Chat Completions の応答を作る（content は JSON 文字列）。
func toolResponse(input string) string {
	b, _ := json.Marshal(input)
	return `{"choices":[{"finish_reason":"stop","message":{"content":` + string(b) + `}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}`
}

const goodInput = `{"reason":"Bが正しい","wrong":[{"label":"ア","reason":"Aは誤り"},{"label":"ウ","reason":"Cは誤り"}]}`

func newServer(t *testing.T, bodies ...string) (*OpenAI, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer key" || r.URL.Path != "/chat/completions" {
			t.Errorf("ヘッダーが不正")
		}
		i := min(calls, len(bodies)-1)
		calls++
		if strings.HasPrefix(bodies[i], "STATUS ") {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte(bodies[i]))
	}))
	t.Cleanup(srv.Close)
	a := NewOpenAI("key", "")
	a.BaseURL = srv.URL
	return a, &calls
}

func TestExplainOK(t *testing.T) {
	a, _ := newServer(t, toolResponse(goodInput))
	out, err := a.Explain(context.Background(), testInput)
	if err != nil {
		t.Fatal(err)
	}
	if out.Model != DefaultModel || out.InputTokens != 100 || out.OutputTokens != 50 {
		t.Errorf("out = %+v", out)
	}
	got := Format(out.Explanation)
	if !strings.Contains(got, "【正解の理由】\nBが正しい") || !strings.Contains(got, "ア：Aは誤り") {
		t.Errorf("format = %q", got)
	}
}

func TestExplainRetriesOnInvalid(t *testing.T) {
	// 1回目は ウ の理由が欠けている → 2回目で成功
	a, calls := newServer(t, toolResponse(`{"reason":"r","wrong":[{"label":"ア","reason":"x"}]}`), toolResponse(goodInput))
	if _, err := a.Explain(context.Background(), testInput); err != nil {
		t.Fatal(err)
	}
	if *calls != 2 {
		t.Errorf("calls = %d", *calls)
	}
}

func TestExplainInvalidTwice(t *testing.T) {
	a, calls := newServer(t, `{"choices":[{"finish_reason":"length","message":{"content":""}}]}`)
	_, err := a.Explain(context.Background(), testInput)
	if !errors.Is(err, ErrInvalidOutput) || *calls != 2 {
		t.Errorf("err=%v calls=%d", err, *calls)
	}
}

func TestExplainUpstreamError(t *testing.T) {
	a, calls := newServer(t, "STATUS 500")
	_, err := a.Explain(context.Background(), testInput)
	if !errors.Is(err, ErrUpstream) || *calls != 1 {
		t.Errorf("err=%v calls=%d", err, *calls)
	}
}

func TestValidate(t *testing.T) {
	ok := Explanation{Reason: "r", Wrong: []WrongReason{{"ア", "x"}, {"ウ", "y"}}}
	if err := Validate(testInput, ok); err != nil {
		t.Errorf("正常なのにエラー: %v", err)
	}
	bad := []Explanation{
		{Reason: " ", Wrong: ok.Wrong},
		{Reason: "r", Wrong: []WrongReason{{"ア", "x"}, {"イ", "y"}}}, // 正解の記号が含まれる
		{Reason: "r", Wrong: []WrongReason{{"ア", "x"}, {"ア", "y"}}}, // 重複
		{Reason: "r", Wrong: []WrongReason{{"ア", "x"}, {"ウ", " "}}}, // 理由が空
	}
	for i, e := range bad {
		if err := Validate(testInput, e); !errors.Is(err, ErrInvalidOutput) {
			t.Errorf("bad[%d] がエラーにならない", i)
		}
	}
}
