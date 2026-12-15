package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type caseSummaryJSON struct {
	ID     string `json:"id"`
	Year   int    `json:"year"`
	Number int    `json:"number"`
	Title  string `json:"title"`
}

type caseQuestionJSON struct {
	ID        string `json:"id"`
	Number    int    `json:"number"`
	SubNumber *int   `json:"sub_number"`
	Body      string `json:"body"`
	CharLimit int    `json:"char_limit"`
	Points    int    `json:"points"`
}

type caseDetailJSON struct {
	caseSummaryJSON
	Body      string             `json:"body"`
	Questions []caseQuestionJSON `json:"questions"`
}

func (h *handlers) listCases(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := queryContext(r)
	defer cancel()
	cases, err := h.store.ListCases(ctx)
	if err != nil {
		h.fail(w, "list cases", err)
		return
	}
	out := make([]caseSummaryJSON, len(cases))
	for i, c := range cases {
		out[i] = caseSummaryJSON{ID: c.ID, Year: c.Year, Number: c.Number, Title: c.Title}
	}
	writeJSON(w, http.StatusOK, struct {
		Cases []caseSummaryJSON `json:"cases"`
	}{out})
}

func (h *handlers) getCase(w http.ResponseWriter, r *http.Request) {
	id := strings.ToLower(r.PathValue("caseId"))
	if !isUUID(id) {
		writeError(w, http.StatusBadRequest, "invalid_request", "事例の指定が不正です")
		return
	}
	ctx, cancel := queryContext(r)
	defer cancel()
	c, err := h.store.GetCase(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された事例は存在しません")
		return
	}
	if err != nil {
		h.fail(w, "get case", err)
		return
	}
	qs := make([]caseQuestionJSON, len(c.Questions))
	for i, q := range c.Questions {
		qs[i] = caseQuestionJSON{ID: q.ID, Number: q.Number, SubNumber: q.SubNumber, Body: q.Body, CharLimit: q.CharLimit, Points: q.Points}
	}
	writeJSON(w, http.StatusOK, caseDetailJSON{
		caseSummaryJSON: caseSummaryJSON{ID: c.ID, Year: c.Year, Number: c.Number, Title: c.Title},
		Body:            c.Body,
		Questions:       qs,
	})
}
