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

const testCaseID = "11111111-1111-4111-8111-111111111111"

func TestListCases(t *testing.T) {
	s := fakeStore{caseList: []store.CaseSummary{{ID: testCaseID, Year: 2025, Number: 1, Title: "事例Ⅰ"}}}
	rec := httptest.NewRecorder()
	newTestRouter(s).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/cases", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got struct {
		Cases []caseSummaryJSON `json:"cases"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 || got.Cases[0].Year != 2025 || got.Cases[0].Title != "事例Ⅰ" {
		t.Errorf("cases = %+v", got.Cases)
	}
}

func TestListCasesError(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestRouter(fakeStore{err: errors.New("db down")}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/cases", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestGetCase(t *testing.T) {
	sub := 2
	s := fakeStore{caseDetail: store.CaseDetail{
		CaseSummary: store.CaseSummary{ID: testCaseID, Year: 2025, Number: 4, Title: "事例Ⅳ"},
		Body:        "与件文",
		Questions: []store.CaseQuestionItem{
			{ID: "q1", Number: 1, SubNumber: &sub, Body: "設問", CharLimit: 80, Points: 20},
		},
	}}
	tests := []struct {
		name   string
		store  fakeStore
		path   string
		status int
	}{
		{"正常", s, "/api/cases/" + testCaseID, http.StatusOK},
		{"ID が不正", s, "/api/cases/abc", http.StatusBadRequest},
		{"存在しない", fakeStore{err: store.ErrNotFound}, "/api/cases/" + testCaseID, http.StatusNotFound},
		{"DB エラー", fakeStore{err: errors.New("db down")}, "/api/cases/" + testCaseID, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newTestRouter(tt.store).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if tt.status != http.StatusOK {
				return
			}
			var got caseDetailJSON
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Body != "与件文" || len(got.Questions) != 1 || got.Questions[0].CharLimit != 80 || *got.Questions[0].SubNumber != 2 {
				t.Errorf("detail = %+v", got)
			}
			if strings.Contains(rec.Body.String(), "intent") {
				t.Error("出題の趣旨を返してはいけない")
			}
		})
	}
}
