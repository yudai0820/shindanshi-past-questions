package config

import "testing"

func TestLoad(t *testing.T) {
	t.Run("DATABASE_URL が未設定ならエラー", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		if _, err := Load(); err == nil {
			t.Fatal("want error, got nil")
		}
	})

	t.Run("Basic 認証の環境変数を読み込む", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("BASIC_AUTH_USER", "u")
		t.Setenv("BASIC_AUTH_PASSWORD", "p")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.BasicAuthUser != "u" || cfg.BasicAuthPassword != "p" {
			t.Errorf("BasicAuth = %q/%q", cfg.BasicAuthUser, cfg.BasicAuthPassword)
		}
	})

	t.Run("PORT が未設定なら 8080", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("PORT", "")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.Port != "8080" {
			t.Errorf("Port = %q, want %q", cfg.Port, "8080")
		}
	})
}
