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

// DefaultModel は既定のモデル（費用の安い Haiku クラス）。ANTHROPIC_MODEL で切り替える。
const DefaultModel = "claude-haiku-5-5"

const (
	defaultBaseURL   = "https://api.anthropic.com/v1"
	anthropicVersion = "2023-06-01"
	toolName         = "submit_explanation"
	maxResponseBytes = 1 << 20
	maxTokens        = 2000
	maxAttempts      = 2
)

//go:embed prompt.md
var systemPrompt string

// ErrUpstream は Claude API の呼び出し自体の失敗（通信エラー・HTTP エラー）を表す。
var ErrUpstream = errors.New("explain: upstream error")

// Anthropic は Claude の Messages API で解説を作る Explainer。
type Anthropic struct {
	APIKey  string
	Model   string
	BaseURL string // 空なら本番の API。テストで差し替える
	Client  *http.Client
}

// NewAnthropic は Claude の Explainer を作る。model が空なら DefaultModel。
func NewAnthropic(apiKey, model string) *Anthropic {
	if model == "" {
		model = DefaultModel
	}
	return &Anthropic{
		APIKey:  apiKey,
		Model:   model,
		BaseURL: defaultBaseURL,
		Client:  &http.Client{Timeout: 60 * time.Second},
	}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model      string         `json:"model"`
	MaxTokens  int            `json:"max_tokens"`
	System     string         `json:"system"`
	Messages   []message      `json:"messages"`
	Tools      []any          `json:"tools"`
	ToolChoice map[string]any `json:"tool_choice"`
}

type response struct {
	Content []struct {
		Type  string          `json:"type"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type toolInput struct {
	Reason string `json:"reason"`
	Wrong  []struct {
		Label  string `json:"label"`
		Reason string `json:"reason"`
	} `json:"wrong"`
}

// Explain は解説を作る。出力が不正なら1回だけ再試行し、それでもだめなら ErrInvalidOutput。
func (a *Anthropic) Explain(ctx context.Context, in Input) (Output, error) {
	var lastErr error
	for range maxAttempts {
		out, err := a.call(ctx, in)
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

func (a *Anthropic) call(ctx context.Context, in Input) (Output, error) {
	body, err := json.Marshal(request{
		Model:     a.Model,
		MaxTokens: maxTokens,
		System:    systemPrompt,
		Messages:  []message{{Role: "user", Content: buildUserMessage(in)}},
		Tools:     []any{tool()},
		ToolChoice: map[string]any{
			"type": "tool",
			"name": toolName,
		},
	})
	if err != nil {
		return Output{}, fmt.Errorf("explain: marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(a.BaseURL, "/")+"/messages", bytes.NewReader(body))
	if err != nil {
		return Output{}, fmt.Errorf("explain: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", a.APIKey)
	req.Header.Set("anthropic-version", anthropicVersion)

	resp, err := a.Client.Do(req)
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
	var parsed response
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Output{}, fmt.Errorf("%w: parse response: %v", ErrInvalidOutput, err)
	}
	for _, c := range parsed.Content {
		if c.Type != "tool_use" || c.Name != toolName {
			continue
		}
		var ti toolInput
		if err := json.Unmarshal(c.Input, &ti); err != nil {
			return Output{}, fmt.Errorf("%w: parse tool input: %v", ErrInvalidOutput, err)
		}
		e := Explanation{Reason: ti.Reason}
		for _, w := range ti.Wrong {
			e.Wrong = append(e.Wrong, WrongReason{Label: w.Label, Reason: w.Reason})
		}
		return Output{
			Explanation:  e,
			Model:        a.Model,
			InputTokens:  parsed.Usage.InputTokens,
			OutputTokens: parsed.Usage.OutputTokens,
		}, nil
	}
	return Output{}, fmt.Errorf("%w: no tool_use", ErrInvalidOutput)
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

func tool() map[string]any {
	return map[string]any{
		"name":        toolName,
		"description": "問題の解説を提出する",
		"input_schema": map[string]any{
			"type":     "object",
			"required": []string{"reason", "wrong"},
			"properties": map[string]any{
				"reason": map[string]any{"type": "string", "description": "正解の理由"},
				"wrong": map[string]any{
					"type":        "array",
					"description": "正解以外の各選択肢がなぜ誤りか",
					"items": map[string]any{
						"type":     "object",
						"required": []string{"label", "reason"},
						"properties": map[string]any{
							"label":  map[string]any{"type": "string", "description": "選択肢の記号"},
							"reason": map[string]any{"type": "string"},
						},
					},
				},
			},
		},
	}
}
