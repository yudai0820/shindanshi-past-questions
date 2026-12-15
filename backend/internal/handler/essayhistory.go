package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type essayAnswerSummaryJSON struct {
	ID                string `json:"id"`
	Year              int    `json:"year"`
	CaseNumber        int    `json:"caseNumber"`
	CaseTitle         string `json:"caseTitle"`
	QuestionNumber    int    `json:"questionNumber"`
	QuestionSubNumber *int   `json:"questionSubNumber"`
	Score             int    `json:"score"`
	MaxScore          int    `json:"maxScore"`
	SubmittedAt       string `json:"submittedAt"`
}

type essayAnswerDetailJSON struct {
	essayAnswerSummaryJSON
	QuestionBody string          `json:"questionBody"`
	CharLimit    int             `json:"charLimit"`
	Body         string          `json:"body"`
	Result       scoringResultJS `json:"result"`
}

// scoringResultJS は保存済みの採点結果（feedback の JSON に得点を加えたもの）。
type scoringResultJS struct {
	Score    int             `json:"score"`
	MaxScore int             `json:"maxScore"`
	Criteria json.RawMessage `json:"criteria"`
	Comment  string          `json:"comment"`
	Hints    json.RawMessage `json:"hints"`
}

func toEssaySummaryJSON(it store.EssayHistoryItem) essayAnswerSummaryJSON {
	return essayAnswerSummaryJSON{
		ID: it.ID, Year: it.Year, CaseNumber: it.CaseNumber, CaseTitle: it.CaseTitle,
		QuestionNumber: it.QuestionNum, QuestionSubNumber: it.SubNumber,
		Score: it.Score, MaxScore: it.MaxScore,
		SubmittedAt: it.SubmittedAt.UTC().Format(time.RFC3339),
	}
}

// listMyEssayAnswers は自分の採点履歴を新しい順に返す。ゲストID は Cookie からだけ取り出す。
func (h *handlers) listMyEssayAnswers(w http.ResponseWriter, r *http.Request) {
	out := []essayAnswerSummaryJSON{}
	if ownerID := guestIDFromCookie(r); ownerID != "" {
		ctx, cancel := queryContext(r)
		defer cancel()
		items, err := h.essay.Store.ListEssayHistory(ctx, ownerID)
		if err != nil {
			h.fail(w, "list essay history", err)
			return
		}
		for _, it := range items {
			out = append(out, toEssaySummaryJSON(it))
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Answers []essayAnswerSummaryJSON `json:"answers"`
	}{out})
}

// getMyEssayAnswer は自分の解答1件と採点結果を返す。他人のものは 404。
func (h *handlers) getMyEssayAnswer(w http.ResponseWriter, r *http.Request) {
	id := strings.ToLower(r.PathValue("id"))
	if !isUUID(id) {
		writeError(w, http.StatusBadRequest, "invalid_request", "解答の指定が不正です")
		return
	}
	ownerID := guestIDFromCookie(r)
	if ownerID == "" {
		writeError(w, http.StatusNotFound, "not_found", "指定された解答は存在しません")
		return
	}
	ctx, cancel := queryContext(r)
	defer cancel()
	d, err := h.essay.Store.GetEssayHistory(ctx, ownerID, id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された解答は存在しません")
		return
	}
	if err != nil {
		h.fail(w, "get essay history", err)
		return
	}
	var fb struct {
		Criteria json.RawMessage `json:"criteria"`
		Comment  string          `json:"comment"`
		Hints    json.RawMessage `json:"hints"`
	}
	if err := json.Unmarshal(d.Feedback, &fb); err != nil {
		h.fail(w, "decode essay feedback", err)
		return
	}
	writeJSON(w, http.StatusOK, essayAnswerDetailJSON{
		essayAnswerSummaryJSON: toEssaySummaryJSON(d.EssayHistoryItem),
		QuestionBody:           d.QuestionBody,
		CharLimit:              d.CharLimit,
		Body:                   d.Body,
		Result: scoringResultJS{
			Score: d.Score, MaxScore: d.MaxScore,
			Criteria: fb.Criteria, Comment: fb.Comment, Hints: fb.Hints,
		},
	})
}
