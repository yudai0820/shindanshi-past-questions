package explain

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

// DefaultModel は既定のモデル（2次の AI 採点と同じ mini クラス）。OPENAI_MODEL で切り替える。
const DefaultModel = "gpt-5.4-mini"

const (
	defaultBaseURL   = "https://api.openai.com/v1"
	maxResponseBytes = 1 << 20
	// 出力トークンの上限。推論モデルは思考の分も含むため余裕を持たせる。
	maxCompletionTokens = 8000
	maxAttempts         = 2
)

//go:embed prompt.md
var systemPrompt string

// ErrUpstream は OpenAI API の呼び出し自体の失敗（通信エラー・HTTP エラー）を表す。
var ErrUpstream = errors.New("explain: upstream error")

// OpenAI は OpenAI の Chat Completions API（Structured Outputs）で解説を作る Explainer。
type OpenAI struct {
	APIKey  string
	Model   string
	BaseURL string // 空なら本番の API。テストで差し替える
	Client  *http.Client
}

// NewOpenAI は OpenAI の Explainer を作る。model が空なら DefaultModel。
func NewOpenAI(apiKey, model string) *OpenAI {
	if model == "" {
		model = DefaultModel
	}
	return &OpenAI{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: defaultBaseURL,
		Client:  &http.Client{Timeout: 90 * time.Second},
	}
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
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

type aiOutput struct {
	Reason string `json:"reason"`
	Wrong  []struct {
		Label  string `json:"label"`
		Reason string `json:"reason"`
	} `json:"wrong"`
}

// Explain は解説を作る。出力が不正なら1回だけ再試行し、それでもだめなら ErrInvalidOutput。
func (o *OpenAI) Explain(ctx context.Context, in Input) (Output, error) {
	var lastErr error
	for range maxAttempts {
		out, err := o.call(ctx, in)
		if errors.Is(err, ErrInvalidOutput) {
			lastErr = err
			continue
		}
		if err != nil {
			return Output{}, err
		}
		if err := Validate(in, out.Explanation); err != nil {
			lastErr = err
			continue
		}
		return out, nil
	}
	return Output{}, lastErr
}

func (o *OpenAI) call(ctx context.Context, in Input) (Output, error) {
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
		return Output{}, fmt.Errorf("explain: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(o.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Output{}, fmt.Errorf("explain: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.APIKey)

	resp, err := o.Client.Do(req)
	if err != nil {
		return Output{}, fmt.Errorf("%w: request failed: %v", ErrUpstream, errors.Unwrap(err))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return Output{}, fmt.Errorf("%w: read response: %v", ErrUpstream, err)
	}
	if resp.StatusCode != http.StatusOK {
		// 応答本文はログに出さない（ステータスだけ）
		return Output{}, fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Output{}, fmt.Errorf("%w: parse response: %v", ErrInvalidOutput, err)
	}
	if len(parsed.Choices) == 0 {
		return Output{}, fmt.Errorf("%w: no choices", ErrInvalidOutput)
	}
	c := parsed.Choices[0]
	if c.Message.Refusal != "" || c.FinishReason != "stop" || c.Message.Content == "" {
		return Output{}, fmt.Errorf("%w: finish_reason %q", ErrInvalidOutput, c.FinishReason)
	}
	var ao aiOutput
	if err := json.Unmarshal([]byte(c.Message.Content), &ao); err != nil {
		return Output{}, fmt.Errorf("%w: parse json: %v", ErrInvalidOutput, err)
	}
	e := Explanation{Reason: ao.Reason}
	for _, w := range ao.Wrong {
		e.Wrong = append(e.Wrong, WrongReason{Label: w.Label, Reason: w.Reason})
	}
	return Output{
		Explanation:  e,
		Model:        o.Model,
		InputTokens:  parsed.Usage.PromptTokens,
		OutputTokens: parsed.Usage.CompletionTokens,
	}, nil
}

// buildUserMessage は問題を区切りタグ付きで並べる。問題文はデータとして扱わせる。
func buildUserMessage(in Input) string {
	var b strings.Builder
	b.WriteString("<question>\n")
	if in.Lead != "" {
		fmt.Fprintf(&b, "%s\n\n", in.Lead)
	}
	fmt.Fprintf(&b, "%s\n\n", in.Body)
	for _, c := range in.Choices {
		fmt.Fprintf(&b, "%s %s\n", c.Label, c.Body)
	}
	b.WriteString("</question>\n")
	fmt.Fprintf(&b, "<answer>%s</answer>\n", in.AnswerLabel)
	return b.String()
}

// responseFormat は Structured Outputs の JSON Schema 指定。
func responseFormat() map[string]any {
	return map[string]any{
		"type": "json_schema",
		"json_schema": map[string]any{
			"name":   "question_explanation",
			"strict": true,
			"schema": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"reason", "wrong"},
				"properties": map[string]any{
					"reason": map[string]any{"type": "string", "description": "正解の理由"},
					"wrong": map[string]any{
						"type":        "array",
						"description": "正解以外の各選択肢がなぜ誤りか",
						"items": map[string]any{
							"type":                 "object",
							"additionalProperties": false,
							"required":             []string{"label", "reason"},
							"properties": map[string]any{
								"label":  map[string]any{"type": "string", "description": "選択肢の記号"},
								"reason": map[string]any{"type": "string"},
							},
						},
					},
				},
			},
		},
	}
}
