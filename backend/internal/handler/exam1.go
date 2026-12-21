package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const queryTimeout = 5 * time.Second

type subjectJSON struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

type yearJSON struct {
	Year          int `json:"year"`
	QuestionCount int `json:"question_count"`
}

type choiceJSON struct {
	Label string `json:"label"`
	Body  string `json:"body"`
}

type questionJSON struct {
	ID          string       `json:"id"`
	Number      int          `json:"number"`
	SubNumber   *int         `json:"sub_number"`
	Lead        string       `json:"lead"`
	Body        string       `json:"body"`
	Points      int          `json:"points"`
	Choices     []choiceJSON `json:"choices"`
	AnswerLabel string       `json:"answer_label"`
	HasFigure   bool         `json:"has_figure"`
	AllCorrect  bool         `json:"all_correct"`
	FigureCount int          `json:"figure_count"`
	Explanation *string      `json:"explanation"`
}

// parsePositiveInt は 1 以上の整数だけを受け付ける。
func parsePositiveInt(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 1<<20 {
		return 0, false
	}
	return n, true
}

func queryContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), queryTimeout)
}

// fail は store のエラーを HTTP の応答に変換する。問題文はログに出さない。
func (h *handlers) fail(w http.ResponseWriter, what string, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された科目・年度は存在しません")
		return
	}
	h.logger.Error(what+" failed", "error", err)
	writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
}

func (h *handlers) listSubjects(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := queryContext(r)
	defer cancel()
	subjects, err := h.store.ListSubjects(ctx)
	if err != nil {
		h.fail(w, "list subjects", err)
		return
	}
	out := make([]subjectJSON, len(subjects))
	for i, s := range subjects {
		out[i] = subjectJSON{ID: s.ID, Name: s.Name, SortOrder: s.SortOrder}
	}
	writeJSON(w, http.StatusOK, struct {
		Subjects []subjectJSON `json:"subjects"`
	}{out})
}

func (h *handlers) listYears(w http.ResponseWriter, r *http.Request) {
	subjectID, ok := parsePositiveInt(r.PathValue("subjectId"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "科目の指定が不正です")
		return
	}
	ctx, cancel := queryContext(r)
	defer cancel()
	years, err := h.store.ListYears(ctx, subjectID)
	if err != nil {
		h.fail(w, "list years", err)
		return
	}
	out := make([]yearJSON, len(years))
	for i, y := range years {
		out[i] = yearJSON{Year: y.Year, QuestionCount: y.QuestionCount}
	}
	writeJSON(w, http.StatusOK, struct {
		Years []yearJSON `json:"years"`
	}{out})
}

func (h *handlers) listQuestions(w http.ResponseWriter, r *http.Request) {
	subjectID, ok1 := parsePositiveInt(r.PathValue("subjectId"))
	year, ok2 := parsePositiveInt(r.PathValue("year"))
	if !ok1 || !ok2 {
		writeError(w, http.StatusBadRequest, "invalid_request", "科目・年度の指定が不正です")
		return
	}
	ctx, cancel := queryContext(r)
	defer cancel()
	questions, err := h.store.ListQuestions(ctx, subjectID, year)
	if err != nil {
		h.fail(w, "list questions", err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Questions []questionJSON `json:"questions"`
	}{toQuestionsJSON(questions)})
}

// maxFigureSeq は図表の画像の番号の上限（DB の SMALLINT の最大値）。
const maxFigureSeq = 32767

// getFigure は問題の図表の画像（PNG）を返す。画像は再取り込みまで変わらないので長めにキャッシュする。
// 公式 PDF の利用条件の確認中のため、共有キャッシュには載せない（private）。
func (h *handlers) getFigure(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("questionId")
	seq, ok := parsePositiveInt(r.PathValue("seq"))
	if !isUUID(id) || !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "問題・画像の指定が不正です")
		return
	}
	// question_figures.seq は SMALLINT。範囲外は DB に問い合わせず 404 にする
	if seq > maxFigureSeq {
		writeError(w, http.StatusNotFound, "not_found", "指定された画像は存在しません")
		return
	}
	ctx, cancel := queryContext(r)
	defer cancel()
	png, err := h.store.GetFigure(ctx, id, seq)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された画像は存在しません")
		return
	}
	if err != nil {
		h.fail(w, "get figure", err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(png)
}

func toQuestionsJSON(questions []store.Question) []questionJSON {
	out := make([]questionJSON, len(questions))
	for i, q := range questions {
		choices := make([]choiceJSON, len(q.Choices))
		for j, c := range q.Choices {
			choices[j] = choiceJSON{Label: c.Label, Body: c.Body}
		}
		var expl *string
		if q.Explanation != "" {
			e := q.Explanation
			expl = &e
		}
		out[i] = questionJSON{
			ID: q.ID, Number: q.Number, SubNumber: q.SubNumber, Lead: q.Lead, Body: q.Body,
			Points: q.Points, Choices: choices, AnswerLabel: q.AnswerLabel, HasFigure: q.HasFigure, AllCorrect: q.AllCorrect, FigureCount: q.FigureCount,
			Explanation: expl,
		}
	}
	return out
}
