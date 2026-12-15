// Command explainer は解説が未作成の1次の問題について、AI（OpenAI API）で解説を作って DB に保存する。
//
// 使い方:
//
//	explainer [--subject A] [--year 2026] [--limit 10] [--dry-run]
//
// 解説がある問題はスキップするので、途中で止まっても再実行できる。
// 実行前に件数と費用の見積もりを表示する。--dry-run は見積もりだけ出して API を呼ばない。
// 環境変数：DATABASE_URL（必須）、OPENAI_API_KEY（--dry-run 以外で必須）、OPENAI_MODEL（任意）。
// 標準出力には件数・問題番号・エラーの理由だけを出し、問題文・解説の本文は出さない。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/explain"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// questionStore は解説の読み書き先。テストではフェイクに差し替える。
type questionStore interface {
	ListUnexplained(ctx context.Context, subjectID, year int) ([]store.UnexplainedQuestion, error)
	SaveExplanation(ctx context.Context, questionID, text, model string) (bool, error)
}

type deps struct {
	// openStore は DB に接続する。
	openStore func() (questionStore, func(), error)
	// newExplainer は AI の Explainer を作る。--dry-run のときは呼ばれない。
	newExplainer func() (explain.Explainer, error)
	out          io.Writer
}

func main() {
	d := deps{
		openStore: func() (questionStore, func(), error) {
			url := os.Getenv("DATABASE_URL")
			if url == "" {
				return nil, nil, errors.New("DATABASE_URL is not set")
			}
			db, err := store.Open(url)
			if err != nil {
				return nil, nil, err
			}
			return store.New(db), func() { _ = db.Close() }, nil
		},
		newExplainer: func() (explain.Explainer, error) {
			key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
			if key == "" {
				return nil, errors.New("OPENAI_API_KEY is not set")
			}
			return explain.NewOpenAI(key, strings.TrimSpace(os.Getenv("OPENAI_MODEL"))), nil
		},
		out: os.Stdout,
	}
	if err := run(context.Background(), os.Args[1:], d); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// subjectIDs は科目記号（A〜G）と subjects.id の対応。
var subjectIDs = map[string]int{"A": 1, "B": 2, "C": 3, "D": 4, "E": 5, "F": 6, "G": 7}

// 費用の見積もりに使う前提。実際の単価はモデルごとに違うので、フラグで上書きできる。
const (
	// promptOverheadTokens はシステムプロンプトとツール定義のおおよそのトークン数。
	promptOverheadTokens = 900
	// outputTokensPerQuestion は1問あたりの出力トークンの見込み。
	outputTokensPerQuestion = 700
	// maxUpstreamStreak は API の呼び出し失敗が何回続いたら打ち切るか。
	maxUpstreamStreak = 3
)

func run(ctx context.Context, args []string, d deps) error {
	fs := flag.NewFlagSet("explainer", flag.ContinueOnError)
	subject := fs.String("subject", "", "科目記号（A〜G）。省略するとすべて")
	year := fs.Int("year", 0, "年度（西暦）。省略するとすべて")
	limit := fs.Int("limit", 0, "作成する最大件数。省略するとすべて")
	dryRun := fs.Bool("dry-run", false, "費用の見積もりだけ出し、API を呼ばない")
	priceIn := fs.Float64("price-in", 0.75, "入力 100 万トークンあたりの単価（USD、見積もり用）")
	priceOut := fs.Float64("price-out", 4.5, "出力 100 万トークンあたりの単価（USD、見積もり用）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	subjectID := 0
	if *subject != "" {
		id, ok := subjectIDs[*subject]
		if !ok {
			return fmt.Errorf("--subject は A〜G で指定する: %q", *subject)
		}
		subjectID = id
	}
	if *year != 0 && (*year < 1990 || *year > 2100) {
		return fmt.Errorf("--year は西暦で指定する: %d", *year)
	}
	if *limit < 0 {
		return errors.New("--limit は 0 以上で指定する")
	}

	st, closeFn, err := d.openStore()
	if err != nil {
		return fmt.Errorf("DB への接続: %w", err)
	}
	defer closeFn()

	todo, err := st.ListUnexplained(ctx, subjectID, *year)
	if err != nil {
		return fmt.Errorf("未作成の問題の取得: %w", err)
	}
	if *limit > 0 && len(todo) > *limit {
		todo = todo[:*limit]
	}
	printEstimate(d.out, todo, *priceIn, *priceOut)
	if len(todo) == 0 {
		fmt.Fprintln(d.out, "解説が未作成の問題はない")
		return nil
	}
	if *dryRun {
		fmt.Fprintln(d.out, "--dry-run のため API は呼ばない")
		return nil
	}

	ex, err := d.newExplainer()
	if err != nil {
		return err
	}
	var saved, skipped, failed, upstreamStreak int
	var inTok, outTok int
	for _, q := range todo {
		in := explain.Input{Lead: q.Lead, Body: q.Body, AnswerLabel: q.AnswerLabel}
		for _, c := range q.Choices {
			in.Choices = append(in.Choices, explain.Choice{Label: c.Label, Body: c.Body})
		}
		out, err := ex.Explain(ctx, in)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failed++
			fmt.Fprintf(d.out, "NG %d年 第%d問%s：%v\n", q.Year, q.Number, subLabel(q.SubNumber), err)
			// API キーの誤り・残高不足などで呼び出し自体が続けて失敗するときは、無駄に呼ばずに打ち切る
			if errors.Is(err, explain.ErrUpstream) {
				upstreamStreak++
				if upstreamStreak >= maxUpstreamStreak {
					return fmt.Errorf("API の呼び出しが %d 回続けて失敗したため打ち切った（保存 %d 件）: %w", upstreamStreak, saved, err)
				}
			}
			continue
		}
		upstreamStreak = 0
		inTok += out.InputTokens
		outTok += out.OutputTokens
		ok, err := st.SaveExplanation(ctx, q.ID, explain.Format(out.Explanation), out.Model)
		if err != nil {
			return fmt.Errorf("解説の保存: %w", err)
		}
		if ok {
			saved++
		} else {
			skipped++ // 実行中に別の実行が先に保存した
		}
	}
	fmt.Fprintf(d.out, "保存 %d 件 / スキップ %d 件 / 失敗 %d 件（使用トークン：入力 %d・出力 %d）\n", saved, skipped, failed, inTok, outTok)
	if failed > 0 {
		return fmt.Errorf("%d 件の作成に失敗した（再実行すると失敗した問題だけやり直す）", failed)
	}
	return nil
}

func subLabel(sub int) string {
	if sub == 0 {
		return ""
	}
	return fmt.Sprintf(" 設問%d", sub)
}

// printEstimate は件数と、トークン数・費用の見積もりを表示する。
func printEstimate(w io.Writer, todo []store.UnexplainedQuestion, priceIn, priceOut float64) {
	inTok := 0
	for _, q := range todo {
		in := explain.Input{Lead: q.Lead, Body: q.Body}
		for _, c := range q.Choices {
			in.Choices = append(in.Choices, explain.Choice{Label: c.Label, Body: c.Body})
		}
		inTok += explain.EstimateTokens(in) + promptOverheadTokens
	}
	outTok := len(todo) * outputTokensPerQuestion
	cost := float64(inTok)/1e6*priceIn + float64(outTok)/1e6*priceOut
	fmt.Fprintf(w, "対象 %d 件 / 見積もり：入力 約%dトークン・出力 約%dトークン / 費用 約%.2f ドル（単価：入力 %.2f・出力 %.2f ドル/100万トークン）\n",
		len(todo), inTok, outTok, cost, priceIn, priceOut)
}
