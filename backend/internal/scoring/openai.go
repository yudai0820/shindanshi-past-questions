package scoring

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PromptVersion は prompts/ 内の採点プロンプトのバージョン。プロンプトを変えたら上げる。
const PromptVersion = "v1"

// DefaultModel は既定のモデル（費用の安い mini クラス）。OPENAI_MODEL で切り替える。
const DefaultModel = "gpt-5.4-mini"

const (
	defaultBaseURL = "https://api.openai.com/v1"
	// 応答の最大サイズ。これを超える応答は不正とみなす。
	maxResponseBytes = 1 << 20
	// 出力トークンの上限。推論モデルは思考の分も含むため余裕を持たせる。
	maxCompletionTokens = 8000
	maxAttempts         = 2
)

//go:embed prompts/v1.md
var systemPrompt string

// ErrUpstream は OpenAI API の呼び出し自体の失敗（通信エラー・HTTP エラー）を表す。
var ErrUpstream = errors.New("scoring: upstream error")

// OpenAI は OpenAI の Chat Completions API で採点する Scorer。
type OpenAI struct {
	APIKey  string
	Model   string
	BaseURL string // 空なら本番の API。テストで差し替える
	Client  *http.Client
}

// NewOpenAI は OpenAI の Scorer を作る。model が空なら DefaultModel。
func NewOpenAI(apiKey, model string) *OpenAI {
	if model == "" {
		model = DefaultModel
	}
	return &OpenAI{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: defaultBaseURL,
		Client:  &http.Client{Timeout: 50 * time.Second},
	}
}

// Score は解答を採点する。出力の形式が崩れていたら1回だけ再試行し、それでもだめなら ErrInvalidOutput。
func (o *OpenAI) Score(ctx context.Context, in Input) (Output, error) {
	var lastErr error
	for range maxAttempts {
		content, err := o.complete(ctx, in)
		if errors.Is(err, ErrInvalidOutput) {
			lastErr = err
			continue
		}
		if err != nil {
			return Output{}, err
		}
		var parsed aiOutput
		if err := json.Unmarshal([]byte(content), &parsed); err != nil {
			lastErr = fmt.Errorf("%w: parse json: %v", ErrInvalidOutput, err)
			continue
		}
		res, err := buildResult(parsed, in.Points)
		if err != nil {
			lastErr = err
			continue
		}
		return Output{Result: res, Model: o.Model, PromptVersion: PromptVersion}, nil
	}
	return Output{}, lastErr
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model               string         `json:"model"`
	Messages            []chatMessage  `json:"messages"`
	ResponseFormat      map[string]any `json:"response_format"`
	MaxCompletionTokens int            `json:"max_completion_tokens"`
}

type chatResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
}

// complete は OpenAI を1回呼び、メッセージ本文（JSON 文字列）を返す。
// 拒否・途中打ち切り・空の応答は ErrInvalidOutput（再試行の対象）にする。
func (o *OpenAI) complete(ctx context.Context, in Input) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model: o.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: buildUserMessage(in)},
		},
		ResponseFormat:      responseFormat(),
		MaxCompletionTokens: maxCompletionTokens,
	})
	if err != nil {
		return "", fmt.Errorf("scoring: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(o.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("scoring: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.APIKey)

	resp, err := o.Client.Do(req)
	if err != nil {
		// url.Error には URL しか入らず、キーは含まれない。ただし念のためメッセージは作り直す
		return "", fmt.Errorf("%w: request failed: %v", ErrUpstream, errors.Unwrap(err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", fmt.Errorf("%w: read response: %v", ErrUpstream, err)
	}
	if resp.StatusCode != http.StatusOK {
		// 応答本文はログに出さない（ステータスだけ）
		return "", fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("%w: parse response: %v", ErrInvalidOutput, err)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("%w: no choices", ErrInvalidOutput)
	}
	c := parsed.Choices[0]
	if c.Message.Refusal != "" || c.FinishReason != "stop" || c.Message.Content == "" {
		return "", fmt.Errorf("%w: finish_reason %q", ErrInvalidOutput, c.FinishReason)
	}
	return c.Message.Content, nil
}

// buildUserMessage は、与件文・設問・解答を区切りタグ付きで並べる。
// 解答はタグの中のデータとして扱わせる（プロンプトインジェクション対策、プロンプトの「入力の扱い」を参照）。
func buildUserMessage(in Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<case_title>%s</case_title>\n", in.CaseTitle)
	fmt.Fprintf(&b, "<case_body>\n%s\n</case_body>\n", in.CaseBody)
	if in.Intent != "" {
		fmt.Fprintf(&b, "<intent>\n%s\n</intent>\n", in.Intent)
	}
	fmt.Fprintf(&b, "<question>\n%s\n</question>\n", in.QuestionBody)
	fmt.Fprintf(&b, "<char_limit>%d</char_limit>\n", in.CharLimit)
	fmt.Fprintf(&b, "<points>%d</points>\n", in.Points)
	fmt.Fprintf(&b, "<answer>\n%s\n</answer>\n", in.Answer)
	return b.String()
}

// responseFormat は Structured Outputs の JSON Schema 指定。
func responseFormat() map[string]any {
	keys := make([]string, len(criteria))
	for i, c := range criteria {
		keys[i] = c.Key
	}
	return map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   "essay_scoring",
			"strict": true,
			"schema": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"score", "criteria", "comment", "hints"},
				"properties": map[string]any{
					"score": map[string]any{"type": "integer"},
					"criteria": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type":                 "object",
							"additionalProperties": false,
							"required":             []string{"key", "rating", "comment"},
							"properties": map[string]any{
								"key":     map[string]any{"type": "string", "enum": keys},
								"rating":  map[string]any{"type": "string", "enum": []string{RatingGood, RatingFair, RatingPoor}},
								"comment": map[string]any{"type": "string"},
							},
						},
					},
					"comment": map[string]any{"type": "string"},
					"hints": map[string]any{
						"type":  "array",
						"items": map[string]any{"type": "string"},
					},
				},
			},
		},
	}
}
