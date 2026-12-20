package config

import (
	"strings"
	"testing"
)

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

	t.Run("BASIC_AUTH_DISABLED=true なら Basic 認証を無効にする", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("BASIC_AUTH_USER", "u")
		t.Setenv("BASIC_AUTH_PASSWORD", "p")
		t.Setenv("BASIC_AUTH_DISABLED", " TRUE ")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.BasicAuthUser != "" || cfg.BasicAuthPassword != "" {
			t.Errorf("BasicAuth = %q/%q, want empty", cfg.BasicAuthUser, cfg.BasicAuthPassword)
		}
	})

	t.Run("採点の設定の既定値と上書き", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ScoringLimitPerGuest != 5 || cfg.ScoringLimitGlobal != 100 || cfg.OpenAIAPIKey != "" {
			t.Errorf("defaults = %+v", cfg)
		}
		t.Setenv("SCORING_DAILY_LIMIT_PER_GUEST", "3")
		t.Setenv("SCORING_DAILY_LIMIT_GLOBAL", "20")
		t.Setenv("OPENAI_API_KEY", "k")
		t.Setenv("OPENAI_MODEL", "m")
		cfg, err = Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.ScoringLimitPerGuest != 3 || cfg.ScoringLimitGlobal != 20 || cfg.OpenAIAPIKey != "k" || cfg.OpenAIModel != "m" {
			t.Errorf("overrides = %+v", cfg)
		}
	})

	t.Run("SCORING_DISABLED は true（大文字小文字・空白は問わない）のときだけ有効", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		for v, want := range map[string]bool{"": false, "false": false, "1": false, "true": true, " TRUE ": true} {
			t.Setenv("SCORING_DISABLED", v)
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ScoringDisabled != want {
				t.Errorf("SCORING_DISABLED=%q: got %v, want %v", v, cfg.ScoringDisabled, want)
			}
		}
	})

	t.Run("上限が数値でなければエラー", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("SCORING_DAILY_LIMIT_GLOBAL", "abc")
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

	t.Run("OpenAI の API キーとモデルの前後の空白・改行を除く", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://example")
		t.Setenv("OPENAI_API_KEY", " sk-test\n")
		t.Setenv("OPENAI_MODEL", "gpt-5.4-mini\r\n")
		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.OpenAIAPIKey != "sk-test" || cfg.OpenAIModel != "gpt-5.4-mini" {
			t.Errorf("key=%q model=%q", cfg.OpenAIAPIKey, cfg.OpenAIModel)
		}
	})
}

func TestAPIKeyProblem(t *testing.T) {
	if p := APIKeyProblem("sk-abc123"); p != "" {
		t.Errorf("正常なキーで問題あり: %s", p)
	}
	if p := APIKeyProblem(""); p != "" {
		t.Errorf("空で問題あり: %s", p)
	}
	for _, k := range []string{"sk-abc\n123", "sk-abc 123", "sk-ａｂｃ"} {
		p := APIKeyProblem(k)
		if p == "" {
			t.Errorf("%q で問題なしになった", k)
		}
		if strings.Contains(p, "abc") {
			t.Errorf("メッセージにキーの中身が入っている: %s", p)
		}
	}
}
