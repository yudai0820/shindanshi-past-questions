-- 1次試験の解答履歴。owner_id は Phase 1 ではゲストID（Cookie）、後でユーザーIDへ引き継ぐ
CREATE TABLE answers (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id     UUID        NOT NULL,
    question_id  UUID        NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    choice_label TEXT        NOT NULL,               -- 選んだ選択肢の記号（ア〜オ）
    is_correct   BOOLEAN     NOT NULL,
    answered_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX answers_owner_answered_at_idx ON answers (owner_id, answered_at);

-- Supabase の Data API から読まれないようにする
ALTER TABLE answers ENABLE ROW LEVEL SECURITY;
