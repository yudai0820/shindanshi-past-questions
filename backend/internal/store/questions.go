package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// ImportChoice は取り込む選択肢。
type ImportChoice struct {
	Label     string
	Body      string
	IsCorrect bool
}

// ImportQuestion は取り込む問題。
type ImportQuestion struct {
	Number      int
	SubNumber   int // 小問なしは 0（DB には NULL で入る）
	Lead        string
	Body        string
	Points      int
	AnswerLabel string
	HasFigure   bool
	AllCorrect  bool // 全員正解（すべての選択肢が正解）
	Choices     []ImportChoice
}

const upsertQuestionSQL = `
INSERT INTO questions (subject_id, year, number, sub_number, lead, body, points, answer_label, has_figure, all_correct, source_url)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (subject_id, year, number, (COALESCE(sub_number, 0))) DO UPDATE SET
    lead = EXCLUDED.lead,
    body = EXCLUDED.body,
    points = EXCLUDED.points,
    answer_label = EXCLUDED.answer_label,
    has_figure = EXCLUDED.has_figure,
    all_correct = EXCLUDED.all_correct,
    source_url = EXCLUDED.source_url,
    imported_at = now()
RETURNING id`

const upsertChoiceSQL = `
INSERT INTO choices (question_id, label, body, is_correct)
VALUES ($1, $2, $3, $4)
ON CONFLICT (question_id, label) DO UPDATE SET
    body = EXCLUDED.body,
    is_correct = EXCLUDED.is_correct`

// UpsertQuestions は1科目・1年度分の問題と選択肢を1つのトランザクションで投入する。
// 同じキー（科目・年度・問題番号・小問）は上書きする。
func (s *Store) UpsertQuestions(ctx context.Context, subjectID, year int, sourceURL string, qs []ImportQuestion) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, q := range qs {
		var sub any
		if q.SubNumber > 0 {
			sub = q.SubNumber
		}
		var id string
		err := tx.QueryRowContext(ctx, upsertQuestionSQL, subjectID, year, q.Number, sub,
			q.Lead, q.Body, q.Points, q.AnswerLabel, q.HasFigure, q.AllCorrect, sourceURL).Scan(&id)
		if err != nil {
			return fmt.Errorf("store: upsert question %d-%d: %w", q.Number, q.SubNumber, err)
		}
		for _, c := range q.Choices {
			if _, err := tx.ExecContext(ctx, upsertChoiceSQL, id, c.Label, c.Body, c.IsCorrect); err != nil {
				return fmt.Errorf("store: upsert choice %d-%d %s: %w", q.Number, q.SubNumber, c.Label, err)
			}
		}
		if err := deleteStaleChoices(ctx, tx, id, q.Choices); err != nil {
			return fmt.Errorf("store: question %d-%d: %w", q.Number, q.SubNumber, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	return nil
}

// deleteStaleChoices は、再取り込みで無くなった選択肢を消す。
func deleteStaleChoices(ctx context.Context, tx *sql.Tx, questionID string, keep []ImportChoice) error {
	args := []any{questionID}
	holders := make([]string, 0, len(keep))
	for i, c := range keep {
		args = append(args, c.Label)
		holders = append(holders, fmt.Sprintf("$%d", i+2))
	}
	query := `DELETE FROM choices WHERE question_id = $1`
	if len(holders) > 0 {
		query += ` AND label NOT IN (` + strings.Join(holders, ", ") + `)`
	}
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("delete stale choices: %w", err)
	}
	return nil
}
