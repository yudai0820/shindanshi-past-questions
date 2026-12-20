// Package config は環境変数からアプリケーションの設定を読み込む。
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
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

	// OpenAIAPIKey は採点に使う OpenAI の API キー。未設定なら採点は 503 を返す。ログ・レスポンスに出さない。
	OpenAIAPIKey string
	// OpenAIModel は採点に使うモデル。空なら scoring.DefaultModel。
	OpenAIModel string
	// ScoringLimitPerGuest・ScoringLimitGlobal は1日の採点回数の上限（ゲストIDごと・アプリ全体）。
	ScoringLimitPerGuest int
	ScoringLimitGlobal   int
	// ScoringDisabled は SCORING_DISABLED=true のとき true。採点 API は OpenAI を呼ばず 503（scoring_not_released）を返す。
	ScoringDisabled bool
}

// Load は環境変数から設定を読み込む。
func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),

		BasicAuthUser:     os.Getenv("BASIC_AUTH_USER"),
		BasicAuthPassword: os.Getenv("BASIC_AUTH_PASSWORD"),

		// 環境変数の設定時に紛れ込んだ前後の空白・改行を除く（改行が残ると Authorization ヘッダーが不正になる）
		OpenAIAPIKey: strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		OpenAIModel:  strings.TrimSpace(os.Getenv("OPENAI_MODEL")),

		ScoringDisabled: isTrue(os.Getenv("SCORING_DISABLED")),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is not set")
	}
	// BASIC_AUTH_DISABLED=true なら、ID・パスワードが設定されていても認証をかけない。
	// ビルドは公開中の本番 API から取得するため、認証を解除するデプロイでは
	// ID・パスワードを残したまま（ビルドが旧デプロイに認証付きで取得できるように）この値で解除する
	if isTrue(os.Getenv("BASIC_AUTH_DISABLED")) {
		cfg.BasicAuthUser = ""
		cfg.BasicAuthPassword = ""
	}
	var err error
	if cfg.ScoringLimitPerGuest, err = getenvInt("SCORING_DAILY_LIMIT_PER_GUEST", 5); err != nil {
		return Config{}, err
	}
	if cfg.ScoringLimitGlobal, err = getenvInt("SCORING_DAILY_LIMIT_GLOBAL", 100); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// getenvInt は 0 以上の整数の環境変数を読む。未設定なら fallback。
func getenvInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("config: %s must be a non-negative integer", key)
	}
	return n, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// APIKeyProblem は、API キーを HTTP ヘッダーに使えない理由を返す（問題なければ空文字）。
// キーの中身は返さず、文字数と不正な文字の数・位置だけを返す（ログに出すため）。
func APIKeyProblem(key string) string {
	if key == "" {
		return ""
	}
	bad, first := 0, -1
	for i, r := range key {
		if r < 0x21 || r == 0x7f || r > 0x7e {
			bad++
			if first < 0 {
				first = i
			}
		}
	}
	if bad == 0 {
		return ""
	}
	return fmt.Sprintf("API キーに使えない文字（空白・改行・全角文字など）が %d 個ある（最初は %d バイト目、キーは %d バイト）", bad, first+1, len(key))
}

// isTrue は環境変数の値が "true"（大文字小文字・前後の空白は問わない）か。
func isTrue(v string) bool {
	return strings.EqualFold(strings.TrimSpace(v), "true")
}
