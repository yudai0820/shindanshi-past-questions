// Command server は過去問アプリの API サーバーを起動する。
// ローカルでは docker-compose（air）から、本番では Vercel Services の Go ランタイムから起動される。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/config"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/handler"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/scoring"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	st := store.New(db)
	essay := handler.Essay{
		Store:  st,
		Limits: handler.Limits{PerGuest: cfg.ScoringLimitPerGuest, Global: cfg.ScoringLimitGlobal},

		Disabled: cfg.ScoringDisabled,
	}
	if problem := config.APIKeyProblem(cfg.OpenAIAPIKey); problem != "" {
		// キーの中身は出さない。設定し直すまで採点は使えない（503）
		logger.Error("OPENAI_API_KEY is invalid; essay scoring is disabled", "problem", problem)
	} else if cfg.OpenAIAPIKey != "" {
		essay.Scorer = scoring.NewOpenAI(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	} else {
		logger.Warn("OPENAI_API_KEY is not set; essay scoring is disabled")
	}

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: handler.NewRouter(logger, st, handler.BasicAuth{
			User:     cfg.BasicAuthUser,
			Password: cfg.BasicAuthPassword,
		}, essay),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server listening", "port", cfg.Port)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
