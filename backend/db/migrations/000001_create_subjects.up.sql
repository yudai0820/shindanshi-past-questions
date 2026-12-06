-- 1次試験の科目マスタ
CREATE TABLE subjects (
    id         SMALLINT PRIMARY KEY,
    name       TEXT     NOT NULL UNIQUE,
    sort_order SMALLINT NOT NULL
);

INSERT INTO subjects (id, name, sort_order) VALUES
    (1, '経済学・経済政策',   1),
    (2, '財務・会計',         2),
    (3, '企業経営理論',       3),
    (4, '運営管理',           4),
    (5, '経営法務',           5),
    (6, '経営情報システム',   6),
    (7, '中小企業経営・政策', 7);

-- Supabase の Data API（anon キーで使える REST API）からテーブルを読めないようにする。
-- アプリはテーブル所有者のロールで接続するため、RLS の影響を受けない。
ALTER TABLE subjects ENABLE ROW LEVEL SECURITY;
