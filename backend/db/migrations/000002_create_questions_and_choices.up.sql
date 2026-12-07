-- 1次試験の問題と選択肢（過去問の取り込みツールが投入する）
-- 解説・分野・レベルは後続のマイグレーションで追加する
CREATE TABLE questions (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id    SMALLINT    NOT NULL REFERENCES subjects (id),
    year          SMALLINT    NOT NULL,                -- 西暦
    number        SMALLINT    NOT NULL,                -- 第N問
    sub_number    SMALLINT,                            -- 設問N（小問なしは NULL）
    lead          TEXT        NOT NULL DEFAULT '',     -- 小問に共通の本文
    body          TEXT        NOT NULL,
    points        SMALLINT    NOT NULL,
    answer_label  TEXT        NOT NULL,                -- 正解の記号（ア〜オ）
    has_figure    BOOLEAN     NOT NULL DEFAULT FALSE,  -- 図表を含む可能性
    source_url    TEXT        NOT NULL,                -- 取り込み元の問題 PDF の URL
    imported_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 小問なし（sub_number が NULL）も一意になるように COALESCE で 0 に寄せる
CREATE UNIQUE INDEX questions_key_idx
    ON questions (subject_id, year, number, (COALESCE(sub_number, 0)));

CREATE TABLE choices (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID    NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    label       TEXT    NOT NULL,
    body        TEXT    NOT NULL,
    is_correct  BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (question_id, label)
);

-- Supabase の Data API から読まれないようにする
ALTER TABLE questions ENABLE ROW LEVEL SECURITY;
ALTER TABLE choices ENABLE ROW LEVEL SECURITY;
