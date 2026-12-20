-- 1次の問題の図表の画像（問題 PDF の問題の範囲を PNG にしたもの）。取り込みツールが投入する
CREATE TABLE question_figures (
    question_id UUID     NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    seq         SMALLINT NOT NULL,  -- 1 から。問題がページをまたぐときはページ順
    png         BYTEA    NOT NULL,
    width       INTEGER  NOT NULL,
    height      INTEGER  NOT NULL,
    PRIMARY KEY (question_id, seq)
);

-- Supabase の Data API から読まれないようにする
ALTER TABLE question_figures ENABLE ROW LEVEL SECURITY;
