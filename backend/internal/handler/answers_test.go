package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const (
	qid   = "11111111-2222-4333-8444-555555555555"
	guest = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"
)

func testKey() store.QuestionKey {
	return store.QuestionKey{AnswerLabel: "イ", ChoiceLabels: []string{"ア", "イ", "ウ", "エ"}}
}

func postAnswer(s Store, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/answers", strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	newTestRouter(s).ServeHTTP(rec, req)
	return rec
}

func TestPostAnswerIssuesGuestCookie(t *testing.T) {
	var saved []savedAnswer
	rec := postAnswer(fakeStore{key: testKey(), saved: &saved}, `{"questionId":"`+qid+`","choiceLabel":"ア"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "guest_id" {
		t.Fatalf("cookies = %v", cookies)
	}
	c := cookies[0]
	if !isUUID(c.Value) || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 365*24*3600 {
		t.Errorf("cookie = %+v", c)
	}
	if len(saved) != 1 || saved[0].owner != c.Value || saved[0].correct {
		t.Errorf("saved = %+v", saved)
	}
	if !strings.Contains(rec.Body.String(), `"isCorrect":false`) || !strings.Contains(rec.Body.String(), `"answerLabel":"イ"`) {
		t.Errorf("body = %s", rec.Body)
	}
}

// 全員正解の問題は、どの選択肢を選んでも正解になる
func TestPostAnswerAllCorrect(t *testing.T) {
	key := store.QuestionKey{AnswerLabel: "-", AllCorrect: true, ChoiceLabels: []string{"ア", "イ", "ウ", "エ"}}
	for _, label := range key.ChoiceLabels {
		var saved []savedAnswer
		rec := postAnswer(fakeStore{key: key, saved: &saved}, `{"questionId":"`+qid+`","choiceLabel":"`+label+`"}`, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body)
		}
		if len(saved) != 1 || !saved[0].correct || !strings.Contains(rec.Body.String(), `"isCorrect":true`) {
			t.Errorf("%s: saved = %+v body=%s", label, saved, rec.Body)
		}
	}
}

func TestPostAnswerReusesGuestCookie(t *testing.T) {
	var saved []savedAnswer
	rec := postAnswer(fakeStore{key: testKey(), saved: &saved},
		`{"questionId":"`+qid+`","choiceLabel":"イ"}`, &http.Cookie{Name: "guest_id", Value: guest})
	if rec.Code != http.StatusOK || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("status=%d cookies=%v", rec.Code, rec.Result().Cookies())
	}
	if len(saved) != 1 || saved[0].owner != guest || !saved[0].correct {
		t.Errorf("saved = %+v", saved)
	}
	if !strings.Contains(rec.Body.String(), `"isCorrect":true`) {
		t.Errorf("body = %s", rec.Body)
	}
}

func TestPostAnswerReissuesInvalidCookie(t *testing.T) {
	rec := postAnswer(fakeStore{key: testKey()}, `{"questionId":"`+qid+`","choiceLabel":"ア"}`,
		&http.Cookie{Name: "guest_id", Value: "not-a-uuid"})
	if rec.Code != http.StatusOK || len(rec.Result().Cookies()) != 1 {
		t.Errorf("status=%d cookies=%v", rec.Code, rec.Result().Cookies())
	}
}

func TestPostAnswerIgnoresIDsInBody(t *testing.T) {
	var saved []savedAnswer
	body := `{"questionId":"` + qid + `","choiceLabel":"ア","ownerId":"` + guest + `"}`
	rec := postAnswer(fakeStore{key: testKey(), saved: &saved}, body, nil)
	if rec.Code != http.StatusBadRequest || len(saved) != 0 {
		t.Errorf("status=%d saved=%v", rec.Code, saved)
	}
}

func TestPostAnswerValidation(t *testing.T) {
	tests := []struct {
		name  string
		store fakeStore
		body  string
		want  int
	}{
		{"JSON が不正", fakeStore{key: testKey()}, `{`, http.StatusBadRequest},
		{"questionId が UUID でない", fakeStore{key: testKey()}, `{"questionId":"x","choiceLabel":"ア"}`, http.StatusBadRequest},
		{"choiceLabel が空", fakeStore{key: testKey()}, `{"questionId":"` + qid + `","choiceLabel":""}`, http.StatusBadRequest},
		{"選択肢にない記号", fakeStore{key: testKey()}, `{"questionId":"` + qid + `","choiceLabel":"オ"}`, http.StatusBadRequest},
		{"問題が存在しない", fakeStore{err: store.ErrNotFound}, `{"questionId":"` + qid + `","choiceLabel":"ア"}`, http.StatusNotFound},
		{"ボディが大きすぎる", fakeStore{key: testKey()}, `{"questionId":"` + qid + `","choiceLabel":"` + strings.Repeat("ア", 2000) + `"}`, http.StatusBadRequest},
		{"DB エラー", fakeStore{err: errors.New("db down")}, `{"questionId":"` + qid + `","choiceLabel":"ア"}`, http.StatusInternalServerError},
		{"保存エラー", fakeStore{key: testKey(), saveErr: errors.New("db down")}, `{"questionId":"` + qid + `","choiceLabel":"ア"}`, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postAnswer(tt.store, tt.body, nil)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d body=%s", rec.Code, tt.want, rec.Body)
			}
			if strings.Contains(rec.Body.String(), "db down") {
				t.Errorf("内部エラーが漏れている: %s", rec.Body)
			}
			if tt.want < http.StatusInternalServerError && len(rec.Result().Cookies()) != 0 {
				t.Errorf("失敗時に Cookie を発行している")
			}
		})
	}
}

func TestNewUUID(t *testing.T) {
	a, err := newUUID()
	if err != nil || !isUUID(a) {
		t.Fatalf("uuid = %q err=%v", a, err)
	}
	if b, _ := newUUID(); a == b {
		t.Error("同じ UUID が返った")
	}
}
