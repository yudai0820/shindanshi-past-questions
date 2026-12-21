package store

import (
	"context"
	"fmt"
)

// SubjectStats は科目ごとの解答数・正答数。同じ問題を複数回解いた場合は直近の解答で数える。
type SubjectStats struct {
	SubjectID int
	Name      string
	Answered  int
	Correct   int
}

// 問題ごとの直近の解答（answered_at が同じなら id の大きい方）
const latestAnswers = `
WITH latest AS (
    SELECT DISTINCT ON (question_id) question_id, is_correct
    FROM answers
    WHERE owner_id = $1
    ORDER BY question_id, answered_at DESC, id DESC
)`

// GetSubjectStats は科目ごとの解答数・正答数を科目の表示順に返す。解答がない科目は 0。
func (s *Store) GetSubjectStats(ctx context.Context, ownerID string) ([]SubjectStats, error) {
	rows, err := s.db.QueryContext(ctx, latestAnswers+`
SELECT s.id, s.name, COUNT(l.question_id), COUNT(*) FILTER (WHERE l.is_correct)
FROM subjects s
LEFT JOIN questions q ON q.subject_id = s.id
LEFT JOIN latest l ON l.question_id = q.id
GROUP BY s.id, s.name, s.sort_order
ORDER BY s.sort_order, s.id`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("store: subject stats: %w", err)
	}
	defer rows.Close()
	stats := []SubjectStats{}
	for rows.Next() {
		var st SubjectStats
		if err := rows.Scan(&st.SubjectID, &st.Name, &st.Answered, &st.Correct); err != nil {
			return nil, fmt.Errorf("store: scan subject stats: %w", err)
		}
		stats = append(stats, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: subject stats: %w", err)
	}
	return stats, nil
}

// ListReviewQuestions は科目で直近の解答が不正解の問題を、年度の新しい順・番号順に返す。
// 科目がなければ ErrNotFound。該当がなければ空。
func (s *Store) ListReviewQuestions(ctx context.Context, ownerID string, subjectID int) ([]Question, error) {
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM subjects WHERE id = $1)`, subjectID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("store: check subject: %w", err)
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := s.db.QueryContext(ctx, latestAnswers+`
SELECT q.id, q.number, q.sub_number, q.lead, q.body, q.points, q.answer_label, q.has_figure, q.all_correct, q.explanation,
       (SELECT COUNT(*) FROM question_figures f WHERE f.question_id = q.id),
       c.label, c.body
FROM questions q
JOIN latest l ON l.question_id = q.id AND NOT l.is_correct
LEFT JOIN choices c ON c.question_id = q.id
WHERE q.subject_id = $2
ORDER BY q.year DESC, q.number, COALESCE(q.sub_number, 0), q.id,
         array_position(ARRAY['ア','イ','ウ','エ','オ'], c.label), c.label`, ownerID, subjectID)
	if err != nil {
		return nil, fmt.Errorf("store: list review questions: %w", err)
	}
	defer rows.Close()
	return scanQuestions(rows)
}
