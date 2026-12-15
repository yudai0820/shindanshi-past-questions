package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const testGuest = "11111111-2222-4333-8444-555555555555"

func getWithCookie(s Store, path string, withCookie bool) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if withCookie {
		req.AddCookie(&http.Cookie{Name: guestCookieName, Value: testGuest})
	}
	newTestRouter(s).ServeHTTP(rec, req)
	return rec
}

func TestGetStats(t *testing.T) {
	s := fakeStore{stats: []store.SubjectStats{{SubjectID: 1, Name: "経済学・経済政策", Answered: 5, Correct: 3}}}
	rec := getWithCookie(s, "/api/me/stats", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Subjects []subjectStatsJSON `json:"subjects"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Subjects) != 1 || got.Subjects[0] != (subjectStatsJSON{SubjectID: 1, Name: "経済学・経済政策", Answered: 5, Correct: 3}) {
		t.Errorf("got %+v", got)
	}
}

func TestGetStatsNoCookie(t *testing.T) {
	// Cookie がなければ空の結果。ゲストID は発行しない
	rec := getWithCookie(fakeStore{stats: []store.SubjectStats{{SubjectID: 1}}}, "/api/me/stats", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if body := rec.Body.String(); body != "{\"subjects\":[]}\n" && body != "{\"subjects\":[]}" {
		t.Errorf("body = %q", body)
	}
	if rec.Header().Get("Set-Cookie") != "" {
		t.Error("GET で Cookie を発行してはいけない")
	}
}

func TestGetStatsError(t *testing.T) {
	rec := getWithCookie(fakeStore{err: errors.New("db down")}, "/api/me/stats", true)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestListReview(t *testing.T) {
	s := fakeStore{questions: []store.Question{{
		ID: "q1", Number: 3, Body: "本文", Points: 2, AnswerLabel: "イ",
		Choices: []store.Choice{{Label: "ア", Body: "a"}, {Label: "イ", Body: "b"}},
	}}}
	rec := getWithCookie(s, "/api/me/review?subjectId=1", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Questions []questionJSON `json:"questions"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Questions) != 1 || got.Questions[0].ID != "q1" || got.Questions[0].AnswerLabel != "イ" || len(got.Questions[0].Choices) != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestListReviewEmptyAndErrors(t *testing.T) {
	tests := []struct {
		name   string
		store  fakeStore
		path   string
		cookie bool
		want   int
	}{
		{"Cookie がなければ空", fakeStore{}, "/api/me/review?subjectId=1", false, http.StatusOK},
		{"該当なしは空", fakeStore{}, "/api/me/review?subjectId=1", true, http.StatusOK},
		{"subjectId がない", fakeStore{}, "/api/me/review", true, http.StatusBadRequest},
		{"subjectId が不正", fakeStore{}, "/api/me/review?subjectId=x", true, http.StatusBadRequest},
		{"科目が存在しない", fakeStore{err: store.ErrNotFound}, "/api/me/review?subjectId=99", true, http.StatusNotFound},
		{"DB エラー", fakeStore{err: errors.New("db down")}, "/api/me/review?subjectId=1", true, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := getWithCookie(tt.store, tt.path, tt.cookie)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusOK {
				var got struct {
					Questions []questionJSON `json:"questions"`
				}
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.Questions == nil || len(got.Questions) != 0 {
					t.Errorf("questions = %+v, want empty array", got.Questions)
				}
			}
		})
	}
}
