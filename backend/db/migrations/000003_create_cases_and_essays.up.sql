-- 2次試験の事例と設問（データは別 Issue で投入する）
CREATE TABLE cases (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    year       SMALLINT    NOT NULL,                -- 西暦
    number     SMALLINT    NOT NULL,                -- 事例I〜IV
    title      TEXT        NOT NULL,
    body       TEXT        NOT NULL,                -- 与件文
    intent     TEXT        NOT NULL DEFAULT '',     -- 出題の趣旨
    source_url TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (year, number)
);

CREATE TABLE case_questions (
    id         UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id    UUID     NOT NULL REFERENCES cases (id) ON DELETE CASCADE,
    number     SMALLINT NOT NULL,                   -- 第N問
    sub_number SMALLINT,                            -- 設問N（小問なしは NULL）
    body       TEXT     NOT NULL,
    char_limit SMALLINT NOT NULL,                   -- 制限字数
    points     SMALLINT NOT NULL                    -- 配点
);

CREATE UNIQUE INDEX case_questions_key_idx
    ON case_questions (case_id, number, (COALESCE(sub_number, 0)));

-- 記述解答。owner_id はゲストID（Cookie から取り出した値）
CREATE TABLE essay_answers (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id         UUID        NOT NULL,
    case_question_id UUID        NOT NULL REFERENCES case_questions (id),
    body             TEXT        NOT NULL,
    submitted_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 1日の利用回数を数えるためのインデックス
CREATE INDEX essay_answers_owner_idx ON essay_answers (owner_id, submitted_at);
CREATE INDEX essay_answers_submitted_idx ON essay_answers (submitted_at);

CREATE TABLE scorings (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    essay_answer_id UUID        NOT NULL UNIQUE REFERENCES essay_answers (id) ON DELETE CASCADE,
    model           TEXT        NOT NULL,
    prompt_version  TEXT        NOT NULL,
    score           SMALLINT    NOT NULL,
    max_score       SMALLINT    NOT NULL,
    feedback        JSONB       NOT NULL,           -- 観点別評価・講評・改善のヒント
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Supabase の Data API から読まれないようにする
ALTER TABLE cases ENABLE ROW LEVEL SECURITY;
ALTER TABLE case_questions ENABLE ROW LEVEL SECURITY;
ALTER TABLE essay_answers ENABLE ROW LEVEL SECURITY;
ALTER TABLE scorings ENABLE ROW LEVEL SECURITY;
