package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

// BasicAuth は Basic 認証の ID とパスワード。
// User・Password の両方が設定されているときだけ認証を有効にする。
type BasicAuth struct {
	User     string
	Password string
}

// Enabled は認証が有効かどうかを返す。
func (a BasicAuth) Enabled() bool {
	return a.User != "" && a.Password != ""
}

// basicAuthExemptPaths は認証なしで呼べるパス（死活監視用）。
var basicAuthExemptPaths = map[string]bool{
	"/api/health": true,
}

// requireBasicAuth は /api/health 以外の /api/* に Basic 認証をかける。
// 認証が無効（未設定）のときは何もしない。
func requireBasicAuth(auth BasicAuth, next http.Handler) http.Handler {
	if !auth.Enabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if !strings.HasPrefix(p, "/api/") && p != "/api" || basicAuthExemptPaths[p] {
			next.ServeHTTP(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || !auth.matches(user, pass) {
			w.Header().Set("WWW-Authenticate", `Basic realm="shindanshi", charset="UTF-8"`)
			writeError(w, http.StatusUnauthorized, "unauthorized", "認証が必要です")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// matches は ID とパスワードを定数時間で比較する。
// ハッシュ化して長さをそろえてから比較し、長さの違いも漏らさない。
func (a BasicAuth) matches(user, pass string) bool {
	userOK := secureEqual(user, a.User)
	passOK := secureEqual(pass, a.Password)
	return userOK && passOK
}

func secureEqual(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}
