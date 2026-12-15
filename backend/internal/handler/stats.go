package handler

import (
	"errors"
	"net/http"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type subjectStatsJSON struct {
	SubjectID int    `json:"subject_id"`
	Name      string `json:"name"`
	Answered  int    `json:"answered"`
	Correct   int    `json:"correct"`
}

// readGuestID は Cookie からゲストID を取り出す。読むだけで、発行はしない。
func readGuestID(r *http.Request) (string, bool) {
	c, err := r.Cookie(guestCookieName)
	if err != nil || !isUUID(c.Value) {
		return "", false
	}
	return c.Value, true
}

func (h *handlers) getStats(w http.ResponseWriter, r *http.Request) {
	out := []subjectStatsJSON{}
	if ownerID, ok := readGuestID(r); ok {
		ctx, cancel := queryContext(r)
		defer cancel()
		stats, err := h.store.GetSubjectStats(ctx, ownerID)
		if err != nil {
			h.fail(w, "get subject stats", err)
			return
		}
		for _, s := range stats {
			out = append(out, subjectStatsJSON{SubjectID: s.SubjectID, Name: s.Name, Answered: s.Answered, Correct: s.Correct})
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Subjects []subjectStatsJSON `json:"subjects"`
	}{out})
}

func (h *handlers) listReview(w http.ResponseWriter, r *http.Request) {
	subjectID, ok := parsePositiveInt(r.URL.Query().Get("subjectId"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "科目の指定が不正です")
		return
	}
	questions := []store.Question{}
	if ownerID, ok := readGuestID(r); ok {
		ctx, cancel := queryContext(r)
		defer cancel()
		var err error
		questions, err = h.store.ListReviewQuestions(ctx, ownerID, subjectID)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "指定された科目は存在しません")
			return
		}
		if err != nil {
			h.fail(w, "list review questions", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Questions []questionJSON `json:"questions"`
	}{toQuestionsJSON(questions)})
}
