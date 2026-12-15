package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// 利用上限を超えたことを表す。
var (
	ErrGuestLimit  = errors.New("store: guest daily limit reached")
	ErrGlobalLimit = errors.New("store: global daily limit reached")
)

// jst は「1日」の区切りに使うタイムゾーン（日本時間）。tzdata に依存しない固定オフセット。
var jst = time.FixedZone("JST", 9*60*60)

// DayStart は now を含む日本時間の1日の開始時刻を返す。
func DayStart(now time.Time) time.Time {
	t := now.In(jst)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, jst)
}

// CaseQuestion は採点に必要な設問と事例の情報。
type CaseQuestion struct {
	ID        string
	CaseTitle string
	CaseBody  string
	Intent    string
	Body      string
	CharLimit int
	Points    int
}

// Usage は今日（日本時間）の採点回数。
type Usage struct {
	Guest  int
	Global int
}

// GetCaseQuestion は設問を事例の情報つきで返す。なければ ErrNotFound。
func (s *Store) GetCaseQuestion(ctx context.Context, id string) (CaseQuestion, error) {
	var q CaseQuestion
	err := s.db.QueryRowContext(ctx, `
SELECT cq.id, c.title, c.body, c.intent, cq.body, cq.char_limit, cq.points
FROM case_questions cq
JOIN cases c ON c.id = cq.case_id
WHERE cq.id = $1::uuid`, id).Scan(&q.ID, &q.CaseTitle, &q.CaseBody, &q.Intent, &q.Body, &q.CharLimit, &q.Points)
	if errors.Is(err, sql.ErrNoRows) {
		return CaseQuestion{}, ErrNotFound
	}
	if err != nil {
		return CaseQuestion{}, fmt.Errorf("store: get case question: %w", err)
	}
	return q, nil
}

// CreateEssayAnswer は利用上限の範囲内であれば解答を保存して ID を返す。
// 回数の確認と保存を1つの文で行い、同時に来たリクエストで上限を超えないようにする。
// 上限を超えていれば ErrGuestLimit / ErrGlobalLimit。
func (s *Store) CreateEssayAnswer(ctx context.Context, ownerID, caseQuestionID, body string, perGuest, global int, now time.Time) (string, error) {
	since := DayStart(now)
	var id string
	err := s.db.QueryRowContext(ctx, `
INSERT INTO essay_answers (owner_id, case_question_id, body)
SELECT $1::uuid, $2::uuid, $3::text
WHERE (SELECT COUNT(*) FROM essay_answers WHERE owner_id = $1::uuid AND submitted_at >= $4::timestamptz) < $5::int
  AND (SELECT COUNT(*) FROM essay_answers WHERE submitted_at >= $4::timestamptz) < $6::int
RETURNING id`, ownerID, caseQuestionID, body, since, perGuest, global).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("store: create essay answer: %w", err)
	}
	u, err := s.TodayUsage(ctx, ownerID, now)
	if err != nil {
		return "", err
	}
	if u.Guest >= perGuest {
		return "", ErrGuestLimit
	}
	return "", ErrGlobalLimit
}

// TodayUsage は今日の採点回数（ゲストID分と全体）を返す。
func (s *Store) TodayUsage(ctx context.Context, ownerID string, now time.Time) (Usage, error) {
	since := DayStart(now)
	var u Usage
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FILTER (WHERE owner_id = $1::uuid), COUNT(*)
FROM essay_answers WHERE submitted_at >= $2::timestamptz`, ownerID, since).Scan(&u.Guest, &u.Global)
	if err != nil {
		return Usage{}, fmt.Errorf("store: today usage: %w", err)
	}
	return u, nil
}

// SaveScoring は採点結果を保存する。feedback は観点別評価・講評・ヒントの JSON。
func (s *Store) SaveScoring(ctx context.Context, essayAnswerID, model, promptVersion string, score, maxScore int, feedback []byte) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO scorings (essay_answer_id, model, prompt_version, score, max_score, feedback)
VALUES ($1::uuid, $2, $3, $4, $5, $6::jsonb)`, essayAnswerID, model, promptVersion, score, maxScore, string(feedback))
	if err != nil {
		return fmt.Errorf("store: save scoring: %w", err)
	}
	return nil
}

// EssayHistoryItem は採点履歴の1件。
type EssayHistoryItem struct {
	ID          string
	Year        int
	CaseNumber  int
	CaseTitle   string
	QuestionNum int
	SubNumber   *int
	Score       int
	MaxScore    int
	SubmittedAt time.Time
}

// EssayHistoryDetail は採点履歴の詳細。Feedback は観点別評価・講評・ヒントの JSON。
type EssayHistoryDetail struct {
	EssayHistoryItem
	QuestionBody string
	CharLimit    int
	Body         string
	Feedback     []byte
}

const essayHistorySelect = `
SELECT ea.id, c.year, c.number, c.title, cq.number, cq.sub_number, sc.score, sc.max_score, ea.submitted_at`

const essayHistoryFrom = `
FROM essay_answers ea
JOIN scorings sc ON sc.essay_answer_id = ea.id
JOIN case_questions cq ON cq.id = ea.case_question_id
JOIN cases c ON c.id = cq.case_id`

func scanEssayHistoryItem(sc interface{ Scan(...any) error }, extra ...any) (EssayHistoryItem, error) {
	var it EssayHistoryItem
	var sub sql.NullInt64
	dest := append([]any{&it.ID, &it.Year, &it.CaseNumber, &it.CaseTitle, &it.QuestionNum, &sub, &it.Score, &it.MaxScore, &it.SubmittedAt}, extra...)
	if err := sc.Scan(dest...); err != nil {
		return EssayHistoryItem{}, err
	}
	if sub.Valid {
		v := int(sub.Int64)
		it.SubNumber = &v
	}
	return it, nil
}

// ListEssayHistory は ownerID の採点済みの解答を新しい順に返す。
func (s *Store) ListEssayHistory(ctx context.Context, ownerID string) ([]EssayHistoryItem, error) {
	rows, err := s.db.QueryContext(ctx, essayHistorySelect+essayHistoryFrom+`
WHERE ea.owner_id = $1::uuid
ORDER BY ea.submitted_at DESC, ea.id`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("store: list essay history: %w", err)
	}
	defer rows.Close()
	items := []EssayHistoryItem{}
	for rows.Next() {
		it, err := scanEssayHistoryItem(rows)
		if err != nil {
			return nil, fmt.Errorf("store: scan essay history: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list essay history: %w", err)
	}
	return items, nil
}

// GetEssayHistory は ownerID の解答1件を返す。他人のもの・存在しないものは ErrNotFound。
func (s *Store) GetEssayHistory(ctx context.Context, ownerID, id string) (EssayHistoryDetail, error) {
	var d EssayHistoryDetail
	row := s.db.QueryRowContext(ctx, essayHistorySelect+`, cq.body, cq.char_limit, ea.body, sc.feedback`+essayHistoryFrom+`
WHERE ea.id = $1::uuid AND ea.owner_id = $2::uuid`, id, ownerID)
	it, err := scanEssayHistoryItem(row, &d.QuestionBody, &d.CharLimit, &d.Body, &d.Feedback)
	if errors.Is(err, sql.ErrNoRows) {
		return EssayHistoryDetail{}, ErrNotFound
	}
	if err != nil {
		return EssayHistoryDetail{}, fmt.Errorf("store: get essay history: %w", err)
	}
	d.EssayHistoryItem = it
	return d, nil
}
