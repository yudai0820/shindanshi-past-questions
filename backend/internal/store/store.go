// Package store はデータベースへのアクセスを担う。
package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// Open は Postgres への接続プールを作成する。
//
// 本番は Supabase の接続プーラー（トランザクションモード、ポート 6543）を経由するため、
// プリペアドステートメントを使わないシンプルプロトコルで接続する。
func Open(databaseURL string) (*sql.DB, error) {
	cfg, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("store: parse database url: %w", err)
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	db := stdlib.OpenDB(*cfg)
	// サーバーレス環境ではインスタンスが増減するため、1インスタンスあたりの接続数は小さく保つ
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxIdleTime(30 * time.Second)
	return db, nil
}

// Store はリポジトリ層。
type Store struct {
	db *sql.DB
}

// New は Store を作成する。
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// CountSubjects は登録されている科目数を返す。
// ヘルスチェックで「DB に接続でき、マイグレーションが適用済み」であることの確認にも使う。
func (s *Store) CountSubjects(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM subjects`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count subjects: %w", err)
	}
	return n, nil
}
