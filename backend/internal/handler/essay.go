package handler

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/scoring"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const (
	guestCookieName = "guest_id"
	guestCookieAge  = 365 * 24 * 60 * 60
	// リクエストボディの上限。制限字数の2倍（数百字）に対して十分大きく、巨大なボディは拒否する。
	maxEssayBodyBytes = 16 << 10
	// 採点は AI の応答待ちがあるため、DB 用のタイムアウトとは別にする。
	scoringTimeout = 55 * time.Second
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// EssayStore は2次の採点でハンドラが必要とするデータアクセスの操作。
type EssayStore interface {
	GetCaseQuestion(ctx context.Context, id string) (store.CaseQuestion, error)
	CreateEssayAnswer(ctx context.Context, ownerID, caseQuestionID, body string, perGuest, global int, now time.Time) (string, error)
	TodayUsage(ctx context.Context, ownerID string, now time.Time) (store.Usage, error)
	SaveScoring(ctx context.Context, essayAnswerID, model, promptVersion string, score, maxScore int, feedback []byte) error
}

// Limits は1日の採点回数の上限。
type Limits struct {
	PerGuest int
	Global   int
}

// Essay は2次の記述採点に必要な依存。Scorer が nil なら採点は 503 を返す（API キー未設定時）。
type Essay struct {
	Store  EssayStore
	Scorer scoring.Scorer
	Limits Limits
	// Now は現在時刻。nil なら time.Now。テストで差し替える。
	Now func() time.Time
}

func (e Essay) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

type createEssayRequest struct {
	CaseQuestionID string `json:"caseQuestionId"`
	Body           string `json:"body"`
}

type usageJSON struct {
	RemainingToday int `json:"remainingToday"`
	LimitPerDay    int `json:"limitPerDay"`
}

// guestIDFromCookie は Cookie からゲストID を取り出す。なければ・形式が不正なら空文字。
func guestIDFromCookie(r *http.Request) string {
	c, err := r.Cookie(guestCookieName)
	if err != nil || !uuidPattern.MatchString(c.Value) {
		return ""
	}
	return c.Value
}

// newUUID はランダムな UUID（v4）を作る。
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func isSecure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func setGuestCookie(w http.ResponseWriter, r *http.Request, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     guestCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   guestCookieAge,
		HttpOnly: true,
		Secure:   isSecure(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// sameOrigin は Origin ヘッダーがあるとき、リクエスト先と同じホストか確認する（CSRF 対策）。
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return u.Host == r.Host
}

func isJSON(r *http.Request) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mt == "application/json"
}

// createEssayAnswer は解答を保存して AI で採点し、結果を返す。
func (h *handlers) createEssayAnswer(w http.ResponseWriter, r *http.Request) {
	e := h.essay
	if !sameOrigin(r) {
		writeError(w, http.StatusForbidden, "forbidden", "このリクエストは許可されていません")
		return
	}
	if !isJSON(r) {
		writeError(w, http.StatusBadRequest, "invalid_request", "Content-Type は application/json にしてください")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxEssayBodyBytes)
	var req createEssayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "リクエストが大きすぎます")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_request", "リクエストの形式が不正です")
		return
	}
	if !uuidPattern.MatchString(strings.ToLower(req.CaseQuestionID)) {
		writeError(w, http.StatusBadRequest, "invalid_request", "設問の指定が不正です")
		return
	}
	req.CaseQuestionID = strings.ToLower(req.CaseQuestionID)
	if strings.TrimSpace(req.Body) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "解答を入力してください")
		return
	}
	if !utf8.ValidString(req.Body) {
		writeError(w, http.StatusBadRequest, "invalid_request", "解答の文字コードが不正です")
		return
	}
	if e.Scorer == nil {
		writeError(w, http.StatusServiceUnavailable, "scoring_unavailable", "現在、採点を利用できません")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), scoringTimeout)
	defer cancel()

	q, err := e.Store.GetCaseQuestion(ctx, req.CaseQuestionID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された設問は存在しません")
		return
	}
	if err != nil {
		h.logger.Error("get case question failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	if utf8.RuneCountInString(req.Body) > q.CharLimit*2 {
		writeError(w, http.StatusBadRequest, "invalid_request",
			fmt.Sprintf("解答が長すぎます（制限字数 %d 字の2倍まで）", q.CharLimit))
		return
	}

	// ゲストID は Cookie からだけ取り出す。なければ新しく発行する
	guestID := guestIDFromCookie(r)
	if guestID == "" {
		if guestID, err = newUUID(); err != nil {
			h.logger.Error("new guest id failed", "error", err)
			writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
			return
		}
	}
	setGuestCookie(w, r, guestID)

	// 回数の確認と保存を同時に行う。失敗した採点も回数に含める（費用の暴走を防ぐため）
	answerID, err := e.Store.CreateEssayAnswer(ctx, guestID, q.ID, req.Body, e.Limits.PerGuest, e.Limits.Global, e.now())
	switch {
	case errors.Is(err, store.ErrGuestLimit):
		writeError(w, http.StatusTooManyRequests, "rate_limited", "本日の採点回数の上限に達しました。明日またお試しください")
		return
	case errors.Is(err, store.ErrGlobalLimit):
		writeError(w, http.StatusTooManyRequests, "rate_limited", "本日、アプリ全体の採点回数の上限に達しました。明日またお試しください")
		return
	case err != nil:
		h.logger.Error("create essay answer failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}

	out, err := e.Scorer.Score(ctx, scoring.Input{
		CaseTitle:    q.CaseTitle,
		CaseBody:     q.CaseBody,
		Intent:       q.Intent,
		QuestionBody: q.Body,
		CharLimit:    q.CharLimit,
		Points:       q.Points,
		Answer:       req.Body,
	})
	if err != nil {
		// 解答・与件文・API キーはログに出さない
		h.logger.Error("scoring failed", "error", err)
		writeError(w, http.StatusBadGateway, "scoring_failed", "採点に失敗しました。しばらくしてからもう一度お試しください")
		return
	}

	feedback, err := json.Marshal(struct {
		Criteria []scoring.Criterion `json:"criteria"`
		Comment  string              `json:"comment"`
		Hints    []string            `json:"hints"`
	}{out.Result.Criteria, out.Result.Comment, out.Result.Hints})
	if err == nil {
		err = e.Store.SaveScoring(ctx, answerID, out.Model, out.PromptVersion, out.Result.Score, out.Result.MaxScore, feedback)
	}
	if err != nil {
		h.logger.Error("save scoring failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	writeJSON(w, http.StatusCreated, out.Result)
}

// getMyUsage は本日の残り採点回数を返す。
func (h *handlers) getMyUsage(w http.ResponseWriter, r *http.Request) {
	e := h.essay
	ctx, cancel := queryContext(r)
	defer cancel()

	guestID := guestIDFromCookie(r)
	if guestID == "" {
		// まだゲストID がない利用者は、全体の回数だけ数える
		guestID = "00000000-0000-0000-0000-000000000000"
	}
	u, err := e.Store.TodayUsage(ctx, guestID, e.now())
	if err != nil {
		h.logger.Error("today usage failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	writeJSON(w, http.StatusOK, usageJSON{
		RemainingToday: remaining(e.Limits, u),
		LimitPerDay:    e.Limits.PerGuest,
	})
}

func remaining(l Limits, u store.Usage) int {
	return max(0, min(l.PerGuest-u.Guest, l.Global-u.Global))
}
