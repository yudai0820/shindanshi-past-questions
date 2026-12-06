package config

import "testing"

func TestLoad(t *testing.T) {
	t.Run("DATABASE_URL が未設定ならエラー", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		if _, err := Load(); err == nil {
			t.Fatal("want error, got nil")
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
