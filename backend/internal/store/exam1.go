package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound は指定した科目・年度が存在しないことを表す。
var ErrNotFound = errors.New("store: not found")

// Subject は科目。
type Subject struct {
	ID        int
	Name      string
	SortOrder int
}

// YearSummary は年度ごとの問題数。
type YearSummary struct {
	Year          int
	QuestionCount int
}

// Choice は選択肢。
type Choice struct {
	Label string
	Body  string
}

// Question は演習用の問題。
type Question struct {
	ID          string
	Number      int
	SubNumber   *int
	Lead        string
	Body        string
	Points      int
	Choices     []Choice
	AnswerLabel string
	HasFigure   bool
	// AllCorrect は全員正解の問題（どの選択肢を選んでも正解）。AnswerLabel は「-」。
	AllCorrect bool
	// FigureCount は問題 PDF から切り出した画像の枚数。
	FigureCount int
	// Explanation は AI が作成した解説。未作成は空文字。
	Explanation string
}

// ListSubjects は科目を表示順に返す。
func (s *Store) ListSubjects(ctx context.Context) ([]Subject, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, sort_order FROM subjects ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("store: list subjects: %w", err)
	}
	defer rows.Close()
	subjects := []Subject{}
	for rows.Next() {
		var sub Subject
		if err := rows.Scan(&sub.ID, &sub.Name, &sub.SortOrder); err != nil {
			return nil, fmt.Errorf("store: scan subject: %w", err)
		}
		subjects = append(subjects, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list subjects: %w", err)
	}
	return subjects, nil
}

// ListYears は科目で問題がある年度と問題数を新しい年度から返す。科目がなければ ErrNotFound。
func (s *Store) ListYears(ctx context.Context, subjectID int) ([]YearSummary, error) {
	var exists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM subjects WHERE id = $1)`, subjectID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("store: check subject: %w", err)
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT year, COUNT(*) FROM questions WHERE subject_id = $1 GROUP BY year ORDER BY year DESC`, subjectID)
	if err != nil {
		return nil, fmt.Errorf("store: list years: %w", err)
	}
	defer rows.Close()
	years := []YearSummary{}
	for rows.Next() {
		var y YearSummary
		if err := rows.Scan(&y.Year, &y.QuestionCount); err != nil {
			return nil, fmt.Errorf("store: scan year: %w", err)
		}
		years = append(years, y)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list years: %w", err)
	}
	return years, nil
}

// ListQuestions は科目・年度の問題を番号・小問の順に返す。問題がなければ ErrNotFound。
func (s *Store) ListQuestions(ctx context.Context, subjectID, year int) ([]Question, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT q.id, q.number, q.sub_number, q.lead, q.body, q.points, q.answer_label, q.has_figure, q.all_correct, q.explanation,
       (SELECT COUNT(*) FROM question_figures f WHERE f.question_id = q.id),
       c.label, c.body
FROM questions q
LEFT JOIN choices c ON c.question_id = q.id
WHERE q.subject_id = $1 AND q.year = $2
ORDER BY q.number, COALESCE(q.sub_number, 0), q.id,
         array_position(ARRAY['ア','イ','ウ','エ','オ'], c.label), c.label`, subjectID, year)
	if err != nil {
		return nil, fmt.Errorf("store: list questions: %w", err)
	}
	defer rows.Close()

	questions, err := scanQuestions(rows)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, ErrNotFound
	}
	return questions, nil
}

// scanQuestions は「問題 × 選択肢」の行（問題ごとに連続して並んでいること）を問題の一覧にまとめる。
func scanQuestions(rows *sql.Rows) ([]Question, error) {
	questions := []Question{}
	for rows.Next() {
		var (
			q          Question
			sub        sql.NullInt64
			expl       sql.NullString
			label, txt sql.NullString
		)
		if err := rows.Scan(&q.ID, &q.Number, &sub, &q.Lead, &q.Body, &q.Points, &q.AnswerLabel, &q.HasFigure, &q.AllCorrect, &expl, &q.FigureCount, &label, &txt); err != nil {
			return nil, fmt.Errorf("store: scan question: %w", err)
		}
		if n := len(questions); n == 0 || questions[n-1].ID != q.ID {
			if sub.Valid {
				v := int(sub.Int64)
				q.SubNumber = &v
			}
			q.Explanation = expl.String
			q.Choices = []Choice{}
			questions = append(questions, q)
		}
		if label.Valid {
			last := &questions[len(questions)-1]
			last.Choices = append(last.Choices, Choice{Label: label.String, Body: txt.String})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list questions: %w", err)
	}
	return questions, nil
}
