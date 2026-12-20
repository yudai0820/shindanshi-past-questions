package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type fakeStore struct {
	subjects int
	err      error

	subjectList []store.Subject
	yearList    []store.YearSummary
	questions   []store.Question
	stats       []store.SubjectStats
	caseList    []store.CaseSummary
	caseDetail  store.CaseDetail
	figure      []byte

	key     store.QuestionKey
	saved   *[]savedAnswer
	saveErr error
}

type savedAnswer struct {
	owner, question, label string
	correct                bool
}

func (f fakeStore) ListSubjects(context.Context) ([]store.Subject, error) {
	return f.subjectList, f.err
}

func (f fakeStore) ListYears(context.Context, int) ([]store.YearSummary, error) {
	return f.yearList, f.err
}

func (f fakeStore) ListQuestions(context.Context, int, int) ([]store.Question, error) {
	return f.questions, f.err
}

func (f fakeStore) GetQuestionKey(context.Context, string) (store.QuestionKey, error) {
	return f.key, f.err
}

func (f fakeStore) SaveAnswer(ctx context.Context, ownerID, questionID, label string, ok bool) error {
	if f.saved != nil {
		*f.saved = append(*f.saved, savedAnswer{ownerID, questionID, label, ok})
	}
	return f.saveErr
}

func (f fakeStore) GetSubjectStats(context.Context, string) ([]store.SubjectStats, error) {
	return f.stats, f.err
}

func (f fakeStore) ListReviewQuestions(context.Context, string, int) ([]store.Question, error) {
	return f.questions, f.err
}

func (f fakeStore) ListCases(context.Context) ([]store.CaseSummary, error) {
	return f.caseList, f.err
}

func (f fakeStore) GetCase(context.Context, string) (store.CaseDetail, error) {
	return f.caseDetail, f.err
}

func (f fakeStore) GetFigure(context.Context, string, int) ([]byte, error) {
	return f.figure, f.err
}

func (f fakeStore) CountSubjects(context.Context) (int, error) {
	return f.subjects, f.err
}

func newTestRouter(s Store) http.Handler {
	return NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), s, BasicAuth{}, Essay{})
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name       string
		store      fakeStore
		wantStatus int
		wantBody   healthResponse
	}{
		{
			name:       "DB に接続できれば 200",
			store:      fakeStore{subjects: 7},
			wantStatus: http.StatusOK,
			wantBody:   healthResponse{Status: "ok", Database: "ok", Subjects: 7},
		},
		{
			name:       "DB に接続できなければ 503",
			store:      fakeStore{err: errors.New("connection refused")},
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   healthResponse{Status: "degraded", Database: "unavailable"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/health", nil)

			newTestRouter(tt.store).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var got healthResponse
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if got != tt.wantBody {
				t.Errorf("body = %+v, want %+v", got, tt.wantBody)
			}
		})
	}
}

func TestNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)

	newTestRouter(fakeStore{}).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	var got errorBody
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if got.Error.Code != "not_found" {
		t.Errorf("error.code = %q, want %q", got.Error.Code, "not_found")
	}
}
