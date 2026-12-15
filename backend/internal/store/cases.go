package store

import (
	"context"
	"fmt"
)

// ImportCaseQuestion は取り込む2次の設問。
type ImportCaseQuestion struct {
	Number    int
	SubNumber int // 小問なしは 0（DB には NULL で入る）
	Body      string
	CharLimit int
	Points    int
}

const upsertCaseSQL = `
INSERT INTO cases (year, number, title, body, source_url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (year, number) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    source_url = EXCLUDED.source_url
RETURNING id`

const upsertCaseQuestionSQL = `
INSERT INTO case_questions (case_id, number, sub_number, body, char_limit, points)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (case_id, number, (COALESCE(sub_number, 0))) DO UPDATE SET
    body = EXCLUDED.body,
    char_limit = EXCLUDED.char_limit,
    points = EXCLUDED.points`

// UpsertCase は1事例分の与件文と設問を1つのトランザクションで投入する。
// 同じキー（年度・事例番号、設問番号・小問）は上書きする。解答が紐づいている設問を消さないよう、削除はしない。
func (s *Store) UpsertCase(ctx context.Context, year, number int, title, body, sourceURL string, qs []ImportCaseQuestion) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("upsert case: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var caseID string
	if err := tx.QueryRowContext(ctx, upsertCaseSQL, year, number, title, body, sourceURL).Scan(&caseID); err != nil {
		return fmt.Errorf("upsert case: case: %w", err)
	}
	for _, q := range qs {
		var sub any
		if q.SubNumber > 0 {
			sub = q.SubNumber
		}
		if _, err := tx.ExecContext(ctx, upsertCaseQuestionSQL, caseID, q.Number, sub, q.Body, q.CharLimit, q.Points); err != nil {
			return fmt.Errorf("upsert case: question %d-%d: %w", q.Number, q.SubNumber, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("upsert case: commit: %w", err)
	}
	return nil
}
