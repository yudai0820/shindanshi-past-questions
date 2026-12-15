package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// CaseSummary は事例の一覧用の情報。
type CaseSummary struct {
	ID     string
	Year   int
	Number int
	Title  string
}

// CaseQuestionItem は事例に含まれる設問。
type CaseQuestionItem struct {
	ID        string
	Number    int
	SubNumber *int
	Body      string
	CharLimit int
	Points    int
}

// CaseDetail は与件文と設問を含む事例。出題の趣旨（採点用）は含めない。
type CaseDetail struct {
	CaseSummary
	Body      string
	Questions []CaseQuestionItem
}

// ListCases は事例を新しい年度から、事例番号順に返す。
func (s *Store) ListCases(ctx context.Context) ([]CaseSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, year, number, title FROM cases ORDER BY year DESC, number`)
	if err != nil {
		return nil, fmt.Errorf("store: list cases: %w", err)
	}
	defer rows.Close()
	out := []CaseSummary{}
	for rows.Next() {
		var c CaseSummary
		if err := rows.Scan(&c.ID, &c.Year, &c.Number, &c.Title); err != nil {
			return nil, fmt.Errorf("store: scan case: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list cases: %w", err)
	}
	return out, nil
}

// GetCase は事例の与件文と設問（設問番号・小問の順）を返す。なければ ErrNotFound。
func (s *Store) GetCase(ctx context.Context, id string) (CaseDetail, error) {
	var c CaseDetail
	err := s.db.QueryRowContext(ctx, `SELECT id, year, number, title, body FROM cases WHERE id = $1::uuid`, id).
		Scan(&c.ID, &c.Year, &c.Number, &c.Title, &c.Body)
	if errors.Is(err, sql.ErrNoRows) {
		return CaseDetail{}, ErrNotFound
	}
	if err != nil {
		return CaseDetail{}, fmt.Errorf("store: get case: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, number, sub_number, body, char_limit, points
FROM case_questions WHERE case_id = $1::uuid
ORDER BY number, COALESCE(sub_number, 0)`, id)
	if err != nil {
		return CaseDetail{}, fmt.Errorf("store: get case questions: %w", err)
	}
	defer rows.Close()
	c.Questions = []CaseQuestionItem{}
	for rows.Next() {
		var (
			q   CaseQuestionItem
			sub sql.NullInt64
		)
		if err := rows.Scan(&q.ID, &q.Number, &sub, &q.Body, &q.CharLimit, &q.Points); err != nil {
			return CaseDetail{}, fmt.Errorf("store: scan case question: %w", err)
		}
		if sub.Valid {
			v := int(sub.Int64)
			q.SubNumber = &v
		}
		c.Questions = append(c.Questions, q)
	}
	if err := rows.Err(); err != nil {
		return CaseDetail{}, fmt.Errorf("store: get case questions: %w", err)
	}
	return c, nil
}
