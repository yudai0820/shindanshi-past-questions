package store

import (
	"context"
	"fmt"
)

// UnexplainedQuestion は解説が未作成の問題。
type UnexplainedQuestion struct {
	ID          string
	Year        int
	Number      int
	SubNumber   int // 小問なしは 0
	Lead        string
	Body        string
	AnswerLabel string
	Choices     []Choice
}

// ListUnexplained は解説が未作成の問題を返す。subjectID・year が 0 なら絞り込まない。
func (s *Store) ListUnexplained(ctx context.Context, subjectID, year int) ([]UnexplainedQuestion, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT q.id, q.year, q.number, COALESCE(q.sub_number, 0), q.lead, q.body, q.answer_label, c.label, c.body
FROM questions q
JOIN choices c ON c.question_id = q.id
WHERE q.explanation IS NULL
  AND NOT q.all_correct
  AND ($1 = 0 OR q.subject_id = $1)
  AND ($2 = 0 OR q.year = $2)
ORDER BY q.subject_id, q.year, q.number, COALESCE(q.sub_number, 0), q.id,
         array_position(ARRAY['ア','イ','ウ','エ','オ'], c.label), c.label`, subjectID, year)
	if err != nil {
		return nil, fmt.Errorf("store: list unexplained: %w", err)
	}
	defer rows.Close()
	out := []UnexplainedQuestion{}
	for rows.Next() {
		var q UnexplainedQuestion
		var c Choice
		if err := rows.Scan(&q.ID, &q.Year, &q.Number, &q.SubNumber, &q.Lead, &q.Body, &q.AnswerLabel, &c.Label, &c.Body); err != nil {
			return nil, fmt.Errorf("store: scan unexplained: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].ID != q.ID {
			out = append(out, q)
		}
		last := &out[len(out)-1]
		last.Choices = append(last.Choices, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list unexplained: %w", err)
	}
	return out, nil
}

// SaveExplanation は解説を保存する。すでに解説がある問題は上書きしない（再実行・並行実行で消さないため）。
// 保存したら true を返す。
func (s *Store) SaveExplanation(ctx context.Context, questionID, text, model string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
UPDATE questions SET explanation = $2, explanation_model = $3, explanation_reviewed = FALSE
WHERE id = $1 AND explanation IS NULL`, questionID, text, model)
	if err != nil {
		return false, fmt.Errorf("store: save explanation: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("store: save explanation: %w", err)
	}
	return n > 0, nil
}
