// Package handler は HTTP ハンドラを提供する。
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// Store はハンドラが必要とするデータアクセスの操作。
type Store interface {
	CountSubjects(ctx context.Context) (int, error)
	ListSubjects(ctx context.Context) ([]store.Subject, error)
	ListYears(ctx context.Context, subjectID int) ([]store.YearSummary, error)
	ListQuestions(ctx context.Context, subjectID, year int) ([]store.Question, error)
	GetQuestionKey(ctx context.Context, questionID string) (store.QuestionKey, error)
	SaveAnswer(ctx context.Context, ownerID, questionID, choiceLabel string, isCorrect bool) error
	GetSubjectStats(ctx context.Context, ownerID string) ([]store.SubjectStats, error)
	ListReviewQuestions(ctx context.Context, ownerID string, subjectID int) ([]store.Question, error)
	ListCases(ctx context.Context) ([]store.CaseSummary, error)
	GetCase(ctx context.Context, id string) (store.CaseDetail, error)
	GetFigure(ctx context.Context, questionID string, seq int) ([]byte, error)
}

// NewRouter は API のルーティングを組み立てる。
// 本番では Vercel が /api/* をこのサービスに転送し、パスはそのまま（/api/...）届く。
// auth が有効なら、/api/health 以外の /api/* に Basic 認証をかける。
func NewRouter(logger *slog.Logger, store Store, auth BasicAuth, essay Essay) http.Handler {
	h := &handlers{logger: logger, store: store, essay: essay}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/subjects", h.listSubjects)
	mux.HandleFunc("GET /api/subjects/{subjectId}/years", h.listYears)
	mux.HandleFunc("GET /api/subjects/{subjectId}/years/{year}/questions", h.listQuestions)
	mux.HandleFunc("GET /api/exam1/questions/{questionId}/figures/{seq}", h.getFigure)
	mux.HandleFunc("POST /api/answers", h.postAnswer)
	mux.HandleFunc("GET /api/me/stats", h.getStats)
	mux.HandleFunc("GET /api/me/review", h.listReview)
	mux.HandleFunc("GET /api/cases", h.listCases)
	mux.HandleFunc("GET /api/cases/{caseId}", h.getCase)
	mux.HandleFunc("POST /api/essay-answers", h.createEssayAnswer)
	mux.HandleFunc("GET /api/me/usage", h.getMyUsage)
	mux.HandleFunc("GET /api/me/essay-answers", h.listMyEssayAnswers)
	mux.HandleFunc("GET /api/me/essay-answers/{id}", h.getMyEssayAnswer)
	mux.HandleFunc("/", h.notFound)

	return logRequests(logger, requireBasicAuth(auth, mux))
}

type handlers struct {
	logger *slog.Logger
	store  Store
	essay  Essay
}

func (h *handlers) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "指定された API は存在しません")
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
