package handler

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const (
	guestCookieName = "guest_id"
	guestCookieAge  = 365 * 24 * time.Hour
	maxAnswerBody   = 1 << 10
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// isUUID は小文字 8-4-4-4-12 形式の UUID かを返す。
func isUUID(s string) bool { return uuidPattern.MatchString(s) }

// newUUID はランダムな UUID（v4）を作る。
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

type answerRequest struct {
	QuestionID  string `json:"questionId"`
	ChoiceLabel string `json:"choiceLabel"`
}

type answerResponse struct {
	IsCorrect   bool   `json:"isCorrect"`
	AnswerLabel string `json:"answerLabel"`
}

// guestID は Cookie からゲストID を取り出す。なければ（または不正なら）新しく発行して Set-Cookie する。
// ボディやクエリの ID は使わない。
func guestID(w http.ResponseWriter, r *http.Request) (string, error) {
	if c, err := r.Cookie(guestCookieName); err == nil && isUUID(c.Value) {
		return c.Value, nil
	}
	id, err := newUUID()
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     guestCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   int(guestCookieAge / time.Second),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	return id, nil
}

func (h *handlers) postAnswer(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAnswerBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req answerRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "リクエストの形式が不正です")
		return
	}
	if !isUUID(req.QuestionID) || req.ChoiceLabel == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "questionId と choiceLabel を正しく指定してください")
		return
	}

	ctx, cancel := queryContext(r)
	defer cancel()
	key, err := h.store.GetQuestionKey(ctx, req.QuestionID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "指定された問題は存在しません")
		return
	}
	if err != nil {
		h.logger.Error("get question key failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	if !slices.Contains(key.ChoiceLabels, req.ChoiceLabel) {
		writeError(w, http.StatusBadRequest, "invalid_request", "choiceLabel がその問題の選択肢にありません")
		return
	}

	ownerID, err := guestID(w, r)
	if err != nil {
		h.logger.Error("issue guest id failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	correct := key.AllCorrect || req.ChoiceLabel == key.AnswerLabel
	if err := h.store.SaveAnswer(ctx, ownerID, req.QuestionID, req.ChoiceLabel, correct); err != nil {
		h.logger.Error("save answer failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "サーバーでエラーが発生しました")
		return
	}
	writeJSON(w, http.StatusOK, answerResponse{IsCorrect: correct, AnswerLabel: key.AnswerLabel})
}
