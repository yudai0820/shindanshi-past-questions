-- 1次の解説（AI が作成し、人が確認する）
ALTER TABLE questions ADD COLUMN explanation TEXT;                                    -- 解説（未作成は NULL）
ALTER TABLE questions ADD COLUMN explanation_model TEXT;                              -- 作成したモデル
ALTER TABLE questions ADD COLUMN explanation_reviewed BOOLEAN NOT NULL DEFAULT FALSE; -- 人の確認済みか
