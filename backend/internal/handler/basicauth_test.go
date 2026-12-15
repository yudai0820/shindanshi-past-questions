package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBasicAuth(t *testing.T) {
	enabled := BasicAuth{User: "owner", Password: "secret"}

	tests := []struct {
		name       string
		auth       BasicAuth
		path       string
		user, pass string
		withAuth   bool
		wantStatus int
	}{
		{"認証あり・正しい", enabled, "/api/health", "owner", "secret", true, http.StatusOK},
		{"認証なし・保護対象", enabled, "/api/unknown", "", "", false, http.StatusUnauthorized},
		{"認証が誤り（パスワード）", enabled, "/api/unknown", "owner", "wrong", true, http.StatusUnauthorized},
		{"認証が誤り（ID）", enabled, "/api/unknown", "other", "secret", true, http.StatusUnauthorized},
		{"認証あり・正しい（保護対象）", enabled, "/api/unknown", "owner", "secret", true, http.StatusNotFound},
		{"/api/health は認証なしで 200", enabled, "/api/health", "", "", false, http.StatusOK},
		{"環境変数が未設定なら認証なし", BasicAuth{}, "/api/unknown", "", "", false, http.StatusNotFound},
		{"ID だけ設定なら認証なし", BasicAuth{User: "owner"}, "/api/unknown", "", "", false, http.StatusNotFound},
		{"パスワードだけ設定なら認証なし", BasicAuth{Password: "secret"}, "/api/unknown", "", "", false, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), fakeStore{}, tt.auth, Essay{})
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.withAuth {
				req.SetBasicAuth(tt.user, tt.pass)
			}

			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusUnauthorized {
				return
			}
			if rec.Header().Get("WWW-Authenticate") == "" {
				t.Error("WWW-Authenticate ヘッダーがない")
			}
			var got errorBody
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if got.Error.Code != "unauthorized" || got.Error.Message == "" {
				t.Errorf("error = %+v", got.Error)
			}
		})
	}
}
