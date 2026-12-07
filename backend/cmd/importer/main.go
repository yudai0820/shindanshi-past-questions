// Command importer は公式の問題 PDF・正解 PDF を読み取り、1次試験の過去問を DB に取り込む。
//
// 使い方:
//
//	importer --subject A --year 2026 --questions q.pdf --answers a.pdf --source-url https://... [--dry-run]
//
// pdftotext（poppler-utils）が必要。DB の接続先は環境変数 DATABASE_URL。
// 標準出力には件数・照合結果・NG の問題番号と理由だけを出し、問題文・選択肢の本文は出さない。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/importer"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// questionStore は投入先。テストではフェイクに差し替える。
type questionStore interface {
	UpsertQuestions(ctx context.Context, subjectID, year int, sourceURL string, qs []store.ImportQuestion) error
}

type deps struct {
	extract func(ctx context.Context, pdfPath string) (string, error)
	// openStore は DB に接続する。--dry-run のときは呼ばれない。
	openStore func() (questionStore, func(), error)
	out       io.Writer
}

func main() {
	d := deps{
		extract: pdftotext,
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
		out: os.Stdout,
	}
	if err := run(context.Background(), os.Args[1:], d); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func pdftotext(ctx context.Context, pdfPath string) (string, error) {
	out, err := exec.CommandContext(ctx, "pdftotext", "-layout", pdfPath, "-").Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext %s: %w", pdfPath, err)
	}
	return string(out), nil
}

// subjectIDs は科目記号（A〜G）と subjects.id の対応。
var subjectIDs = map[string]int{"A": 1, "B": 2, "C": 3, "D": 4, "E": 5, "F": 6, "G": 7}

func run(ctx context.Context, args []string, d deps) error {
	fs := flag.NewFlagSet("importer", flag.ContinueOnError)
	subject := fs.String("subject", "", "科目記号（A〜G）")
	year := fs.Int("year", 0, "年度（西暦）")
	qpdf := fs.String("questions", "", "問題 PDF のパス")
	apdf := fs.String("answers", "", "正解 PDF のパス")
	sourceURL := fs.String("source-url", "", "取り込み元の問題 PDF の URL")
	dryRun := fs.Bool("dry-run", false, "DB に書かずにレポートだけ出す")
	if err := fs.Parse(args); err != nil {
		return err
	}
	subjectID, ok := subjectIDs[*subject]
	if !ok {
		return fmt.Errorf("--subject は A〜G で指定する: %q", *subject)
	}
	if *year < 1990 || *year > 2100 {
		return fmt.Errorf("--year は西暦で指定する: %d", *year)
	}
	if *qpdf == "" || *apdf == "" {
		return errors.New("--questions と --answers は必須")
	}
	if *sourceURL == "" {
		return errors.New("--source-url は必須")
	}

	qtext, err := d.extract(ctx, *qpdf)
	if err != nil {
		return fmt.Errorf("問題 PDF の読み取り: %w", err)
	}
	atext, err := d.extract(ctx, *apdf)
	if err != nil {
		return fmt.Errorf("正解 PDF の読み取り: %w", err)
	}

	res := importer.Validate(importer.ParseQuestions(qtext), importer.ParseAnswers(atext))
	report(d.out, *subject, *year, res)

	if len(res.Valid) == 0 {
		return errors.New("取り込める問題がない")
	}
	if *dryRun {
		fmt.Fprintln(d.out, "--dry-run のため DB には書き込まない")
		return nil
	}

	st, closeFn, err := d.openStore()
	if err != nil {
		return fmt.Errorf("DB への接続: %w", err)
	}
	defer closeFn()
	if err := st.UpsertQuestions(ctx, subjectID, *year, *sourceURL, toImport(res.Valid)); err != nil {
		return fmt.Errorf("DB への投入: %w", err)
	}
	fmt.Fprintf(d.out, "投入完了: %d 件\n", len(res.Valid))
	return nil
}

func toImport(vs []importer.Valid) []store.ImportQuestion {
	out := make([]store.ImportQuestion, 0, len(vs))
	for _, v := range vs {
		q := store.ImportQuestion{
			Number: v.Number, SubNumber: v.SubNumber, Lead: v.Lead, Body: v.Body,
			Points: v.Points, AnswerLabel: v.AnswerLabel, HasFigure: v.HasFigure(),
		}
		for _, c := range v.Choices {
			q.Choices = append(q.Choices, store.ImportChoice{Label: c.Label, Body: c.Body, IsCorrect: c.Label == v.AnswerLabel})
		}
		out = append(out, q)
	}
	return out
}

// report は件数・照合結果・NG の問題番号と理由だけを出す。本文は出さない。
func report(w io.Writer, subject string, year int, res importer.Result) {
	fmt.Fprintf(w, "科目 %s / %d 年度\n", subject, year)
	fmt.Fprintf(w, "読み取った問題（小問含む）: %d / 正解表の行: %d / 配点合計: %d\n", res.QuestionRows, res.AnswerRows, res.TotalPoints)
	fmt.Fprintf(w, "検証 OK: %d / %d\n", len(res.Valid), res.QuestionRows)
	for _, i := range res.Issues {
		fmt.Fprintf(w, "NG 第%d問 %s: %s\n", i.Number, subLabel(i.SubNumber), i.Reason)
	}
	for _, i := range res.UnmatchedAnswers {
		fmt.Fprintf(w, "照合 第%d問 %s: %s\n", i.Number, subLabel(i.SubNumber), i.Reason)
	}
}

func subLabel(n int) string {
	if n == 0 {
		return "小問なし"
	}
	return fmt.Sprintf("設問%d", n)
}
