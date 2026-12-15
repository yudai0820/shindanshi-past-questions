package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const (
	otherGuestID  = "33333333-3333-4333-8333-333333333333"
	myAnswerID    = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	myOlderID     = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	otherAnswerID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
)

type fakeHistory struct {
	owner string
	store.EssayHistoryDetail
}

func historyFixture() *fakeEssayStore {
	sub := 2
	mk := func(owner, id string, at time.Time, body string) fakeHistory {
		return fakeHistory{owner: owner, EssayHistoryDetail: store.EssayHistoryDetail{
			EssayHistoryItem: store.EssayHistoryItem{
				ID: id, Year: 2025, CaseNumber: 1, CaseTitle: "架空の事例", QuestionNum: 1, SubNumber: &sub,
				Score: 12, MaxScore: 20, SubmittedAt: at,
			},
			QuestionBody: "設問", CharLimit: 100, Body: body,
			Feedback: []byte(`{"criteria":[{"key":"intent","label":"題意への対応","rating":"good","comment":"a"}],"comment":"講評","hints":["ヒント"]}`),
		}}
	}
	return &fakeEssayStore{history: []fakeHistory{
		mk(testGuestID, myAnswerID, time.Date(2026, 12, 15, 1, 0, 0, 0, time.UTC), "自分の解答"),
		mk(testGuestID, myOlderID, time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC), "古い解答"),
		mk(otherGuestID, otherAnswerID, time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC), "他人の解答"),
	}}
}

func getHistory(st EssayStore, path string, cookie string) *httptest.ResponseRecorder {
	router := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), fakeStore{}, BasicAuth{}, Essay{Store: st})
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: guestCookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestListMyEssayAnswers_OnlyOwn(t *testing.T) {
	st := historyFixture()
	rec := getHistory(st, "/api/me/essay-answers", testGuestID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if st.historyOwner != testGuestID {
		t.Errorf("owner = %q, Cookie のゲストID で絞り込むこと", st.historyOwner)
	}
	var got struct {
		Answers []essayAnswerSummaryJSON `json:"answers"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Answers) != 2 || got.Answers[0].ID != myAnswerID {
		t.Fatalf("answers = %+v", got.Answers)
	}
	if strings.Contains(rec.Body.String(), otherAnswerID) {
		t.Error("他人の解答が含まれている")
	}
	a := got.Answers[0]
	if a.CaseNumber != 1 || a.QuestionSubNumber == nil || *a.QuestionSubNumber != 2 || a.Score != 12 || a.MaxScore != 20 ||
		a.SubmittedAt != "2026-12-15T01:00:00Z" {
		t.Errorf("summary = %+v", a)
	}
}

func TestListMyEssayAnswers_NoCookieIsEmpty(t *testing.T) {
	st := historyFixture()
	for _, cookie := range []string{"", "not-a-uuid"} {
		rec := getHistory(st, "/api/me/essay-answers", cookie)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"answers":[]`) {
			t.Errorf("cookie=%q: status=%d body=%s", cookie, rec.Code, rec.Body)
		}
	}
}

func TestListMyEssayAnswers_StoreError(t *testing.T) {
	st := historyFixture()
	st.historyErr = errors.New("db down")
	rec := getHistory(st, "/api/me/essay-answers", testGuestID)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "db down") {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body)
	}
}

func TestGetMyEssayAnswer_Own(t *testing.T) {
	rec := getHistory(historyFixture(), "/api/me/essay-answers/"+myAnswerID, testGuestID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body)
	}
	var got essayAnswerDetailJSON
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Body != "自分の解答" || got.QuestionBody != "設問" || got.CharLimit != 100 {
		t.Errorf("detail = %+v", got)
	}
	if got.Result.Score != 12 || got.Result.MaxScore != 20 || got.Result.Comment != "講評" ||
		!strings.Contains(string(got.Result.Criteria), "題意への対応") || !strings.Contains(string(got.Result.Hints), "ヒント") {
		t.Errorf("result = %+v", got.Result)
	}
}

func TestGetMyEssayAnswer_OthersIsNotFound(t *testing.T) {
	st := historyFixture()
	// 他人の解答の ID を指定しても見られない
	rec := getHistory(st, "/api/me/essay-answers/"+otherAnswerID, testGuestID)
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "他人の解答") {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body)
	}
	// Cookie がない・不正なら 404
	for _, cookie := range []string{"", "not-a-uuid"} {
		rec := getHistory(st, "/api/me/essay-answers/"+myAnswerID, cookie)
		if rec.Code != http.StatusNotFound {
			t.Errorf("cookie=%q: status = %d", cookie, rec.Code)
		}
	}
	// 存在しない ID
	rec = getHistory(st, "/api/me/essay-answers/dddddddd-dddd-4ddd-8ddd-dddddddddddd", testGuestID)
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing: status = %d", rec.Code)
	}
}

func TestGetMyEssayAnswer_InvalidID(t *testing.T) {
	rec := getHistory(historyFixture(), "/api/me/essay-answers/abc", testGuestID)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d", rec.Code)
	}
}
