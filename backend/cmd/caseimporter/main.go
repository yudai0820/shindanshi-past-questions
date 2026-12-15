// Command caseimporter は公式の2次試験（筆記）の問題 PDF を読み取り、事例の与件文と設問を DB に取り込む。
//
// 使い方:
//
//	caseimporter --case A --year 2026 --pdf A2JI2026.pdf --source-url https://... [--dry-run]
//
// pdftotext（poppler-utils）が必要。DB の接続先は環境変数 DATABASE_URL。
// 標準出力には件数・制限字数・配点・取り込めない設問の番号と理由だけを出し、与件文・設問の本文は出さない。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/importer"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// caseStore は投入先。テストではフェイクに差し替える。
type caseStore interface {
	UpsertCase(ctx context.Context, year, number int, title, body, sourceURL string, qs []store.ImportCaseQuestion) error
}

type deps struct {
	extract   func(ctx context.Context, pdfPath string) (string, error)
	openStore func() (caseStore, func(), error) // --dry-run のときは呼ばれない
	out       io.Writer
}

// cases は事例の記号（公式 PDF のファイル名の先頭）と、事例番号・タイトルの対応。
var cases = map[string]struct {
	number int
	title  string
}{
	"A": {1, "事例Ⅰ 組織・人事"},
	"B": {2, "事例Ⅱ マーケティング・流通"},
	"C": {3, "事例Ⅲ 生産・技術"},
	"D": {4, "事例Ⅳ 財務・会計"},
}

func main() {
	d := deps{
		extract: pdftotext,
		openStore: func() (caseStore, func(), error) {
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

func run(ctx context.Context, args []string, d deps) error {
	fs := flag.NewFlagSet("caseimporter", flag.ContinueOnError)
	caseKey := fs.String("case", "", "事例の記号（A〜D）")
	year := fs.Int("year", 0, "年度（西暦）")
	pdf := fs.String("pdf", "", "問題 PDF のパス")
	sourceURL := fs.String("source-url", "", "取り込み元の問題 PDF の URL")
	dryRun := fs.Bool("dry-run", false, "DB に書かずにレポートだけ出す")
	if err := fs.Parse(args); err != nil {
		return err
	}
	meta, ok := cases[*caseKey]
	if !ok {
		return fmt.Errorf("--case は A〜D で指定する: %q", *caseKey)
	}
	if *year < 1990 || *year > 2100 {
		return fmt.Errorf("--year は西暦で指定する: %d", *year)
	}
	if *pdf == "" || *sourceURL == "" {
		return errors.New("--pdf と --source-url は必須")
	}

	text, err := d.extract(ctx, *pdf)
	if err != nil {
		return fmt.Errorf("問題 PDF の読み取り: %w", err)
	}
	c, err := importer.ParseCase(text)
	if err != nil {
		return err
	}
	valid, issues, warnings, err := importer.ValidateCase(c)
	if err != nil {
		return err
	}

	fmt.Fprintf(d.out, "%s / %d 年度\n", meta.title, *year)
	fmt.Fprintf(d.out, "与件文: %d 字・%d 段落 / 設問: %d（取り込み対象 %d）\n", len([]rune(c.Body)), strings.Count(c.Body, "\n")+1, len(c.Questions), len(valid))
	for _, q := range c.Questions {
		sub := "-"
		if q.SubNumber > 0 {
			sub = fmt.Sprint(q.SubNumber)
		}
		fmt.Fprintf(d.out, "  第%d問 小問%s 制限字数 %d 配点 %d\n", q.Number, sub, q.CharLimit, q.Points)
	}
	for _, is := range issues {
		fmt.Fprintf(d.out, "NG 第%d問 小問%d: %s\n", is.Number, is.SubNumber, is.Reason)
	}
	for _, w := range warnings {
		fmt.Fprintf(d.out, "警告: %s\n", w)
	}
	if len(valid) == 0 {
		return errors.New("取り込める設問がない")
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
	qs := make([]store.ImportCaseQuestion, 0, len(valid))
	for _, q := range valid {
		qs = append(qs, store.ImportCaseQuestion{Number: q.Number, SubNumber: q.SubNumber, Body: q.Body, CharLimit: q.CharLimit, Points: q.Points})
	}
	if err := st.UpsertCase(ctx, *year, meta.number, meta.title, c.Body, *sourceURL, qs); err != nil {
		return fmt.Errorf("DB への投入: %w", err)
	}
	fmt.Fprintf(d.out, "投入完了: 設問 %d 件\n", len(qs))
	return nil
}
