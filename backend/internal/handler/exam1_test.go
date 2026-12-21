package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

func get(t *testing.T, s Store, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	newTestRouter(s).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestListSubjects(t *testing.T) {
	rec := get(t, fakeStore{subjectList: []store.Subject{{ID: 1, Name: "経済学・経済政策", SortOrder: 1}}}, "/api/subjects")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Subjects []subjectJSON `json:"subjects"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Subjects) != 1 || got.Subjects[0].Name != "経済学・経済政策" || got.Subjects[0].SortOrder != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestListYears(t *testing.T) {
	ok := fakeStore{yearList: []store.YearSummary{{Year: 2026, QuestionCount: 40}}}
	rec := get(t, ok, "/api/subjects/3/years")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"question_count":40`) {
		t.Errorf("status=%d body=%s", rec.Code, rec.Body)
	}
	if rec := get(t, fakeStore{err: store.ErrNotFound}, "/api/subjects/99/years"); rec.Code != http.StatusNotFound {
		t.Errorf("not found: status = %d", rec.Code)
	}
	if rec := get(t, ok, "/api/subjects/abc/years"); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid: status = %d", rec.Code)
	}
	rec = get(t, fakeStore{err: errors.New("db down")}, "/api/subjects/3/years")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "db down") {
		t.Errorf("internal: status=%d body=%s", rec.Code, rec.Body)
	}
}

func TestGetFigure(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	rec := get(t, fakeStore{figure: []byte("PNGDATA")}, "/api/exam1/questions/"+id+"/figures/1")
	if rec.Code != http.StatusOK || rec.Body.String() != "PNGDATA" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("content-type = %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, max-age=86400" {
		t.Errorf("cache-control = %q", cc)
	}
	// SMALLINT の範囲外は DB に問い合わせず 404（上限ちょうどは store まで通る）
	for _, seq := range []string{"32768", "40000", "1048576"} {
		if rec := get(t, fakeStore{figure: []byte("x")}, "/api/exam1/questions/"+id+"/figures/"+seq); rec.Code != http.StatusNotFound {
			t.Errorf("seq=%s: status = %d", seq, rec.Code)
		}
	}
	if rec := get(t, fakeStore{figure: []byte("x")}, "/api/exam1/questions/"+id+"/figures/32767"); rec.Code != http.StatusOK {
		t.Errorf("seq=32767: status = %d", rec.Code)
	}
	for _, path := range []string{
		"/api/exam1/questions/not-a-uuid/figures/1",
		"/api/exam1/questions/" + id + "/figures/0",
		"/api/exam1/questions/" + id + "/figures/x",
	} {
		if rec := get(t, fakeStore{}, path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", path, rec.Code)
		}
	}
	if rec := get(t, fakeStore{err: store.ErrNotFound}, "/api/exam1/questions/"+id+"/figures/9"); rec.Code != http.StatusNotFound {
		t.Errorf("not found: status = %d", rec.Code)
	}
	rec = get(t, fakeStore{err: errors.New("db down")}, "/api/exam1/questions/"+id+"/figures/1")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "db down") {
		t.Errorf("internal: status=%d body=%s", rec.Code, rec.Body)
	}
}

func TestListQuestions(t *testing.T) {
	sub := 2
	s := fakeStore{questions: []store.Question{
		{
			ID: "q1", Number: 1, SubNumber: &sub, Lead: "リード", Body: "設問", Points: 2,
			Choices: []store.Choice{
				{Label: "ア", Body: "a"}, {Label: "イ", Body: "b"}, {Label: "ウ", Body: "c"},
				{Label: "エ", Body: "d"}, {Label: "オ", Body: "e"},
			},
			AnswerLabel: "オ", HasFigure: true, FigureCount: 2, Explanation: "【正解の理由】\n理由",
		},
		{ID: "q2", Number: 2, Body: "小問なし", Points: 3, Choices: []store.Choice{{Label: "ア", Body: "a"}}, AnswerLabel: "ア"},
		{ID: "q3", Number: 3, Body: "全員正解", Choices: []store.Choice{{Label: "ア", Body: "a"}}, AnswerLabel: "-", AllCorrect: true},
	}}
	rec := get(t, s, "/api/subjects/3/years/2026/questions")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Questions []questionJSON `json:"questions"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Questions) != 3 {
		t.Fatalf("got %d questions", len(got.Questions))
	}
	if got.Questions[0].AllCorrect || got.Questions[1].AllCorrect || !got.Questions[2].AllCorrect {
		t.Errorf("all_correct = %v %v %v", got.Questions[0].AllCorrect, got.Questions[1].AllCorrect, got.Questions[2].AllCorrect)
	}
	q := got.Questions[0]
	if q.SubNumber == nil || *q.SubNumber != 2 || len(q.Choices) != 5 || q.AnswerLabel != "オ" || !q.HasFigure || q.FigureCount != 2 {
		t.Errorf("q1 = %+v", q)
	}
	if q.Explanation == nil || !strings.Contains(*q.Explanation, "理由") {
		t.Errorf("q1 explanation = %v", q.Explanation)
	}
	if got.Questions[1].Explanation != nil {
		t.Errorf("q2 explanation should be null")
	}
	if got.Questions[1].SubNumber != nil {
		t.Errorf("q2 sub_number should be null")
	}

	for _, path := range []string{
		"/api/subjects/3/years/0/questions",
		"/api/subjects/x/years/2026/questions",
	} {
		if rec := get(t, s, path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", path, rec.Code)
		}
	}
	if rec := get(t, fakeStore{err: store.ErrNotFound}, "/api/subjects/3/years/1999/questions"); rec.Code != http.StatusNotFound {
		t.Errorf("not found: status = %d", rec.Code)
	}
}
