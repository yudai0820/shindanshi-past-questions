// Package config は環境変数からアプリケーションの設定を読み込む。
package config

import (
	"errors"
	"os"
)

// Config はアプリケーションの設定。
type Config struct {
	// Port は HTTP サーバーが待ち受けるポート。Vercel は PORT 環境変数で指定する。
	Port string
	// DatabaseURL は Postgres の接続文字列。
	DatabaseURL string
	// BasicAuthUser・BasicAuthPassword は Basic 認証の ID とパスワード。
	// 両方が設定されているときだけ認証を有効にする。
	BasicAuthUser     string
	BasicAuthPassword string
}

// Load は環境変数から設定を読み込む。
func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),

		BasicAuthUser:     os.Getenv("BASIC_AUTH_USER"),
		BasicAuthPassword: os.Getenv("BASIC_AUTH_PASSWORD"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is not set")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
