-- 全員正解（出題の不備で、どの選択肢を選んでも正解とされた問題）
ALTER TABLE questions ADD COLUMN all_correct BOOLEAN NOT NULL DEFAULT FALSE;
