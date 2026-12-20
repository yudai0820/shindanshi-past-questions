package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ImportFigure は取り込む図表の画像（1問につき複数枚）。
type ImportFigure struct {
	Number    int
	SubNumber int // 小問なしは 0
	PNG       [][]byte
	Widths    []int
	Heights   []int
}

// ReplaceFigures は1科目・1年度分の図表の画像を置き換える。
// 対象の問題の画像を消してから入れ直す（再取り込みで枚数が減っても古い画像が残らない）。
// 問題が DB に無いものは件数だけ数えて飛ばさず、エラーにする。
func (s *Store) ReplaceFigures(ctx context.Context, subjectID, year int, figs []ImportFigure) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, f := range figs {
		var id string
		err := tx.QueryRowContext(ctx,
			`SELECT id FROM questions WHERE subject_id = $1 AND year = $2 AND number = $3 AND COALESCE(sub_number, 0) = $4`,
			subjectID, year, f.Number, f.SubNumber).Scan(&id)
		if err != nil {
			return fmt.Errorf("store: find question %d-%d: %w", f.Number, f.SubNumber, err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM question_figures WHERE question_id = $1`, id); err != nil {
			return fmt.Errorf("store: delete figures %d-%d: %w", f.Number, f.SubNumber, err)
		}
		for i, png := range f.PNG {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO question_figures (question_id, seq, png, width, height) VALUES ($1, $2, $3, $4, $5)`,
				id, i+1, png, f.Widths[i], f.Heights[i]); err != nil {
				return fmt.Errorf("store: insert figure %d-%d: %w", f.Number, f.SubNumber, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: commit: %w", err)
	}
	return nil
}

// GetFigure は問題の図表の画像（PNG）を返す。なければ ErrNotFound。
func (s *Store) GetFigure(ctx context.Context, questionID string, seq int) ([]byte, error) {
	var png []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT png FROM question_figures WHERE question_id = $1 AND seq = $2`, questionID, seq).Scan(&png)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: get figure: %w", err)
	}
	return png, nil
}
