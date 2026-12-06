// Command server は過去問アプリの API サーバーを起動する。
// ローカルでは docker-compose（air）から、本番では Vercel Services の Go ランタイムから起動される。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/config"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/handler"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// databaseTarget は接続文字列からホスト名とDB名だけを取り出す。
// パスワードなどの秘密情報は含めない。解析できない場合は固定文字列を返す。
func databaseTarget(databaseURL string) string {
	u, err := url.Parse(databaseURL)
	if err != nil || u.Hostname() == "" {
		return "unknown"
	}
	return u.Hostname() + "/" + strings.TrimPrefix(u.Path, "/")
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
	logger.Info("database pool opened", "target", databaseTarget(cfg.DatabaseURL))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.NewRouter(logger, store.New(db)),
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
