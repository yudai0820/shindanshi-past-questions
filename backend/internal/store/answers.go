package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// QuestionKey は解答の検証に必要な、問題の正解と選択肢の記号。
type QuestionKey struct {
	AnswerLabel  string
	AllCorrect   bool // 全員正解の問題はどの選択肢でも正解
	ChoiceLabels []string
}

// GetQuestionKey は問題の正解と選択肢の記号を返す。問題がなければ ErrNotFound。
func (s *Store) GetQuestionKey(ctx context.Context, questionID string) (QuestionKey, error) {
	var key QuestionKey
	err := s.db.QueryRowContext(ctx, `SELECT answer_label, all_correct FROM questions WHERE id = $1`, questionID).Scan(&key.AnswerLabel, &key.AllCorrect)
	if errors.Is(err, sql.ErrNoRows) {
		return QuestionKey{}, ErrNotFound
	}
	if err != nil {
		return QuestionKey{}, fmt.Errorf("store: get question: %w", err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT label FROM choices WHERE question_id = $1`, questionID)
	if err != nil {
		return QuestionKey{}, fmt.Errorf("store: list choice labels: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return QuestionKey{}, fmt.Errorf("store: scan choice label: %w", err)
		}
		key.ChoiceLabels = append(key.ChoiceLabels, label)
	}
	if err := rows.Err(); err != nil {
		return QuestionKey{}, fmt.Errorf("store: list choice labels: %w", err)
	}
	return key, nil
}

// SaveAnswer は解答を履歴に保存する。
func (s *Store) SaveAnswer(ctx context.Context, ownerID, questionID, choiceLabel string, isCorrect bool) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO answers (owner_id, question_id, choice_label, is_correct) VALUES ($1, $2, $3, $4)`,
		ownerID, questionID, choiceLabel, isCorrect)
	if err != nil {
		return fmt.Errorf("store: save answer: %w", err)
	}
	return nil
}
