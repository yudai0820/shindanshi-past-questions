package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/scoring"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

const (
	testQuestionID = "11111111-1111-4111-8111-111111111111"
	testGuestID    = "22222222-2222-4222-8222-222222222222"
)

type fakeEssayStore struct {
	question    store.CaseQuestion
	questionErr error
	createErr   error
	usage       store.Usage

	history      []fakeHistory
	historyErr   error
	historyOwner string

	createdOwner string
	createdBody  string
	created      int
	savedModel   string
	savedVersion string
	savedScore   int
	savedFeed    []byte
	saved        int
}

func (f *fakeEssayStore) GetCaseQuestion(context.Context, string) (store.CaseQuestion, error) {
	return f.question, f.questionErr
}

func (f *fakeEssayStore) CreateEssayAnswer(_ context.Context, owner, _, body string, _, _ int, _ time.Time) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	f.created++
	f.createdOwner, f.createdBody = owner, body
	return "answer-1", nil
}

// 採点履歴。ownerID が一致するものだけを返す（他人の解答を返さないことの確認用）。
func (f *fakeEssayStore) ListEssayHistory(_ context.Context, owner string) ([]store.EssayHistoryItem, error) {
	if f.historyErr != nil {
		return nil, f.historyErr
	}
	f.historyOwner = owner
	var out []store.EssayHistoryItem
	for _, d := range f.history {
		if d.owner == owner {
			out = append(out, d.EssayHistoryItem)
		}
	}
	return out, nil
}

func (f *fakeEssayStore) GetEssayHistory(_ context.Context, owner, id string) (store.EssayHistoryDetail, error) {
	if f.historyErr != nil {
		return store.EssayHistoryDetail{}, f.historyErr
	}
	for _, d := range f.history {
		if d.owner == owner && d.ID == id {
			return d.EssayHistoryDetail, nil
		}
	}
	return store.EssayHistoryDetail{}, store.ErrNotFound
}

func (f *fakeEssayStore) TodayUsage(context.Context, string, time.Time) (store.Usage, error) {
	return f.usage, nil
}

func (f *fakeEssayStore) SaveScoring(_ context.Context, _, model, version string, score, _ int, feedback []byte) error {
	f.saved++
	f.savedModel, f.savedVersion, f.savedScore, f.savedFeed = model, version, score, feedback
	return nil
}

type fakeScorer struct {
	err   error
	calls int
	in    scoring.Input
}

func (f *fakeScorer) Score(_ context.Context, in scoring.Input) (scoring.Output, error) {
	f.calls++
	f.in = in
	if f.err != nil {
		return scoring.Output{}, f.err
	}
	return scoring.Output{
		Model:         "fake-model",
		PromptVersion: "v1",
		Result: scoring.Result{
			Score: 12, MaxScore: in.Points,
			Criteria: []scoring.Criterion{
				{Key: "intent", Label: "題意への対応", Rating: "good", Comment: "a"},
				{Key: "evidence", Label: "与件文の根拠", Rating: "fair", Comment: "b"},
				{Key: "logic", Label: "因果・論理", Rating: "poor", Comment: "c"},
				{Key: "expression", Label: "表現・字数", Rating: "fair", Comment: "d"},
			},
			Comment: "講評",
			Hints:   []string{"ヒント"},
		},
	}, nil
}

func essayFixture() (*fakeEssayStore, *fakeScorer) {
	st := &fakeEssayStore{question: store.CaseQuestion{
		ID: testQuestionID, CaseTitle: "架空の事例", CaseBody: "架空の与件文", Intent: "趣旨",
		Body: "設問", CharLimit: 10, Points: 20,
	}}
	return st, &fakeScorer{}
}

func postEssay(t *testing.T, st EssayStore, sc scoring.Scorer, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	router := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), fakeStore{}, BasicAuth{},
		Essay{Store: st, Scorer: sc, Limits: Limits{PerGuest: 5, Global: 100}})
	req := httptest.NewRequest(http.MethodPost, "/api/essay-answers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func essayJSON(answer string) string {
	b, _ := json.Marshal(createEssayRequest{CaseQuestionID: testQuestionID, Body: answer})
	return string(b)
}

func TestCreateEssayAnswer_Success(t *testing.T) {
	st, sc := essayFixture()
	rec := postEssay(t, st, sc, essayJSON("解答です"), func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: guestCookieName, Value: testGuestID})
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var got scoring.Result
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Score != 12 || got.MaxScore != 20 || len(got.Criteria) != 4 || got.Comment != "講評" {
		t.Errorf("got %+v", got)
	}
	if st.createdOwner != testGuestID {
		t.Errorf("owner = %q, want cookie の値", st.createdOwner)
	}
	if st.saved != 1 || st.savedModel != "fake-model" || st.savedVersion != "v1" || st.savedScore != 12 {
		t.Errorf("saved = %+v", st)
	}
	if sc.in.CaseBody != "架空の与件文" || sc.in.Answer != "解答です" || sc.in.Points != 20 {
		t.Errorf("scorer input = %+v", sc.in)
	}
	if !strings.Contains(string(st.savedFeed), `"hints"`) {
		t.Errorf("feedback = %s", st.savedFeed)
	}
}

func TestCreateEssayAnswer_Disabled(t *testing.T) {
	st, sc := essayFixture()
	router := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), fakeStore{}, BasicAuth{},
		Essay{Store: st, Scorer: sc, Limits: Limits{PerGuest: 5, Global: 100}, Disabled: true})
	req := httptest.NewRequest(http.MethodPost, "/api/essay-answers", strings.NewReader(essayJSON("解答です")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	var got struct {
		Error struct{ Code, Message string }
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Error.Code != "scoring_not_released" || got.Error.Message != "AI 採点は 1/5 リリース予定です" {
		t.Errorf("error = %+v", got.Error)
	}
	if sc.calls != 0 {
		t.Errorf("Scorer が %d 回呼ばれた", sc.calls)
	}
	if st.created != 0 || st.saved != 0 {
		t.Errorf("採点回数を消費した: created=%d saved=%d", st.created, st.saved)
	}
}

func TestCreateEssayAnswer_IssuesGuestCookie(t *testing.T) {
	st, sc := essayFixture()
	rec := postEssay(t, st, sc, essayJSON("解答"), func(r *http.Request) {
		r.Header.Set("X-Forwarded-Proto", "https")
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	var c *http.Cookie
	for _, x := range rec.Result().Cookies() {
		if x.Name == guestCookieName {
			c = x
		}
	}
	if c == nil || !uuidPattern.MatchString(c.Value) || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie = %+v", c)
	}
	if st.createdOwner != c.Value {
		t.Errorf("owner = %q, cookie = %q", st.createdOwner, c.Value)
	}
}

func TestCreateEssayAnswer_IgnoresIDInBody(t *testing.T) {
	st, sc := essayFixture()
	body := `{"caseQuestionId":"` + testQuestionID + `","body":"解答","ownerId":"33333333-3333-4333-8333-333333333333"}`
	postEssay(t, st, sc, body, func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: guestCookieName, Value: testGuestID})
	})
	if st.createdOwner != testGuestID {
		t.Errorf("owner = %q", st.createdOwner)
	}
}

func TestCreateEssayAnswer_InvalidCookieGetsNewID(t *testing.T) {
	st, sc := essayFixture()
	postEssay(t, st, sc, essayJSON("解答"), func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: guestCookieName, Value: "not-a-uuid"})
	})
	if !uuidPattern.MatchString(st.createdOwner) {
		t.Errorf("owner = %q", st.createdOwner)
	}
}

func TestCreateEssayAnswer_Validation(t *testing.T) {
	tests := []struct {
		name string
		body string
		mod  func(*http.Request)
		want int
	}{
		{"空", essayJSON(""), nil, http.StatusBadRequest},
		{"空白だけ", essayJSON(" \n　"), nil, http.StatusBadRequest},
		{"制限字数の2倍ちょうど（10字×2）", essayJSON(strings.Repeat("あ", 20)), nil, http.StatusCreated},
		{"制限字数の2倍超", essayJSON(strings.Repeat("あ", 21)), nil, http.StatusBadRequest},
		{"JSON でない", "{", nil, http.StatusBadRequest},
		{"設問IDが UUID でない", `{"caseQuestionId":"abc","body":"x"}`, nil, http.StatusBadRequest},
		{"ボディが大きすぎる", essayJSON(strings.Repeat("あ", maxEssayBodyBytes)), nil, http.StatusRequestEntityTooLarge},
		{"Content-Type が JSON でない", essayJSON("解答"), func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusBadRequest},
		{"Origin が別サイト", essayJSON("解答"), func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		{"Origin が同じサイト", essayJSON("解答"), func(r *http.Request) { r.Header.Set("Origin", "http://"+r.Host) }, http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, sc := essayFixture()
			rec := postEssay(t, st, sc, tt.body, tt.mod)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.want, rec.Body)
			}
			if tt.want != http.StatusCreated && (st.created != 0 || sc.calls != 0) {
				t.Errorf("検証エラーなのに保存・採点された: created=%d calls=%d", st.created, sc.calls)
			}
		})
	}
}

func TestCreateEssayAnswer_Errors(t *testing.T) {
	t.Run("設問がない", func(t *testing.T) {
		st, sc := essayFixture()
		st.questionErr = store.ErrNotFound
		if rec := postEssay(t, st, sc, essayJSON("解答"), nil); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d", rec.Code)
		}
	})
	t.Run("ゲストIDの上限", func(t *testing.T) {
		st, sc := essayFixture()
		st.createErr = store.ErrGuestLimit
		rec := postEssay(t, st, sc, essayJSON("解答"), nil)
		if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), `"code":"rate_limited"`) {
			t.Errorf("status = %d, body = %s", rec.Code, rec.Body)
		}
		if sc.calls != 0 {
			t.Error("上限超過なのに AI を呼んだ")
		}
	})
	t.Run("全体の上限", func(t *testing.T) {
		st, sc := essayFixture()
		st.createErr = store.ErrGlobalLimit
		if rec := postEssay(t, st, sc, essayJSON("解答"), nil); rec.Code != http.StatusTooManyRequests {
			t.Errorf("status = %d", rec.Code)
		}
	})
	t.Run("AI の出力が不正なら 502", func(t *testing.T) {
		st, sc := essayFixture()
		sc.err = scoring.ErrInvalidOutput
		rec := postEssay(t, st, sc, essayJSON("解答"), nil)
		if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), `"code":"scoring_failed"`) {
			t.Errorf("status = %d, body = %s", rec.Code, rec.Body)
		}
		if st.saved != 0 {
			t.Error("失敗したのに採点結果を保存した")
		}
	})
	t.Run("内部エラーの詳細は返さない", func(t *testing.T) {
		st, sc := essayFixture()
		sc.err = errors.New("secret-detail sk-xxxx")
		rec := postEssay(t, st, sc, essayJSON("解答"), nil)
		if rec.Code != http.StatusBadGateway || strings.Contains(rec.Body.String(), "secret-detail") {
			t.Errorf("status = %d, body = %s", rec.Code, rec.Body)
		}
	})
	t.Run("採点が未設定なら 503", func(t *testing.T) {
		st, _ := essayFixture()
		if rec := postEssay(t, st, nil, essayJSON("解答"), nil); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d", rec.Code)
		}
	})
}

func TestGetMyUsage(t *testing.T) {
	tests := []struct {
		name   string
		usage  store.Usage
		cookie bool
		want   int
	}{
		{"未使用", store.Usage{}, true, 5},
		{"3回使用", store.Usage{Guest: 3, Global: 3}, true, 2},
		{"全体の残りが少ない", store.Usage{Guest: 0, Global: 98}, true, 2},
		{"上限超過は0", store.Usage{Guest: 7, Global: 100}, true, 0},
		{"Cookie なし", store.Usage{}, false, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st, sc := essayFixture()
			st.usage = tt.usage
			router := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), fakeStore{}, BasicAuth{},
				Essay{Store: st, Scorer: sc, Limits: Limits{PerGuest: 5, Global: 100}})
			req := httptest.NewRequest(http.MethodGet, "/api/me/usage", nil)
			if tt.cookie {
				req.AddCookie(&http.Cookie{Name: guestCookieName, Value: testGuestID})
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			var got usageJSON
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || got.RemainingToday != tt.want || got.LimitPerDay != 5 {
				t.Errorf("status=%d got=%+v want remaining %d", rec.Code, got, tt.want)
			}
		})
	}
}
