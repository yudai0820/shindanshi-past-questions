// Command importer は公式の問題 PDF・正解 PDF を読み取り、1次試験の過去問を DB に取り込む。
//
// 使い方:
//
//	importer --subject A --year 2026 --questions q.pdf --answers a.pdf --source-url https://... [--dry-run]
//
// --figures を付けると、図表の問題と選択肢が図の問題の範囲を画像（PNG）にして保存する（#29）。
// pdftotext・pdftoppm（poppler-utils）が必要。DB の接続先は環境変数 DATABASE_URL。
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
	"strings"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/importer"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// questionStore は投入先。テストではフェイクに差し替える。
type questionStore interface {
	UpsertQuestions(ctx context.Context, subjectID, year int, sourceURL string, qs []store.ImportQuestion) error
	ReplaceFigures(ctx context.Context, subjectID, year int, figs []store.ImportFigure) error
}

type deps struct {
	extract func(ctx context.Context, pdfPath string) (string, error)
	// layout は座標つきのレイアウト（--figures のときだけ使う）。
	layout func(ctx context.Context, pdfPath string) (string, error)
	// render は問題の範囲を PNG にする（--figures で --dry-run でないときだけ使う）。
	render func(ctx context.Context, pdfPath string, r importer.Region) ([]byte, error)
	// openStore は DB に接続する。--dry-run のときは呼ばれない。
	openStore func() (questionStore, func(), error)
	out       io.Writer
}

func main() {
	d := deps{
		extract: pdftotext,
		layout:  pdftotextLayout,
		render:  pdftoppm,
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
	figures := fs.Bool("figures", false, "図表の問題と、選択肢が図の問題の範囲を画像にして保存する（pdftoppm が必要）")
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

	qs := importer.ParseQuestions(qtext)
	var regions map[importer.QuestionKey][]importer.Region
	var figureOK func(number, sub int) bool
	var pages []importer.Page
	var filled map[importer.QuestionKey]bool
	if *figures {
		layout, err := d.layout(ctx, *qpdf)
		if err != nil {
			return fmt.Errorf("問題 PDF のレイアウトの読み取り: %w", err)
		}
		pages, err = importer.ParseLayout(layout)
		if err != nil {
			return fmt.Errorf("問題 PDF のレイアウトの読み取り: %w", err)
		}
		regions = importer.FigureRegions(pages)
		qs, filled = importer.FillFigureChoices(qs, pages, regions)
		// 本文の空を許すのは、記号を補った問題（選択肢が図の問題）だけ。通常の問題の選択肢のパース失敗は NG のまま
		figureOK = func(number, sub int) bool { return filled[importer.QuestionKey{Number: number, Sub: sub}] }
	}

	res := importer.ValidateWithFigures(qs, importer.ParseAnswers(atext), figureOK)
	report(d.out, *subject, *year, res)

	var figs []store.ImportFigure
	if *figures {
		targets := figureTargets(d.out, res.Valid, regions)
		if !*dryRun && len(res.Valid) > 0 {
			var st figureStats
			var err error
			if figs, st, err = renderFigures(ctx, d, *qpdf, targets, regions, pages, filled); err != nil {
				return fmt.Errorf("図表の画像の作成: %w", err)
			}
			fmt.Fprintf(d.out, "図の切り出し（科目 %s）: 図・表の部分だけ %d 問（図 %d 個） / 小さすぎて捨てた描画 %d 個 / 範囲全体にフォールバック %d 問\n", *subject, st.Cropped, st.Figures, st.Dropped, st.Whole)
		}
		n := 0
		for _, t := range targets {
			n += len(regions[t])
		}
		fmt.Fprintf(d.out, "図表の画像: 対象 %d 問 / 問題の範囲 %d ページ分\n", len(targets), n)
	}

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
	if *figures {
		if err := st.ReplaceFigures(ctx, subjectID, *year, figs); err != nil {
			return fmt.Errorf("図表の画像の投入: %w", err)
		}
		fmt.Fprintf(d.out, "図表の画像を投入: %d 問\n", len(figs))
	}
	return nil
}

// figureTargets は、画像にする問題（図表を含む可能性がある問題と、選択肢が図の問題）を返す。
// 範囲が見つからない問題は、問題番号だけを出力する。
func figureTargets(w io.Writer, vs []importer.Valid, regions map[importer.QuestionKey][]importer.Region) []importer.QuestionKey {
	var targets []importer.QuestionKey
	for _, v := range vs {
		if !v.HasFigure() && !v.EmptyChoices() {
			continue
		}
		k := importer.QuestionKey{Number: v.Number, Sub: v.SubNumber}
		if len(regions[k]) == 0 {
			fmt.Fprintf(w, "図 第%d問 %s: 画像にする範囲が見つからない\n", v.Number, subLabel(v.SubNumber))
			continue
		}
		targets = append(targets, k)
	}
	return targets
}

func toImport(vs []importer.Valid) []store.ImportQuestion {
	out := make([]store.ImportQuestion, 0, len(vs))
	for _, v := range vs {
		q := store.ImportQuestion{
			Number: v.Number, SubNumber: v.SubNumber, Lead: v.Lead, Body: v.Body,
			Points: v.Points, AnswerLabel: v.AnswerLabel, HasFigure: v.HasFigure() || v.EmptyChoices(), AllCorrect: v.AllCorrect,
		}
		for _, c := range v.Choices {
			q.Choices = append(q.Choices, store.ImportChoice{Label: c.Label, Body: c.Body, IsCorrect: v.AllCorrect || c.Label == v.AnswerLabel})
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
	if nums := allCorrectNumbers(res.Valid); len(nums) > 0 {
		fmt.Fprintf(w, "全員正解として取り込み（%d 件）: %s\n", len(nums), strings.Join(nums, "、"))
	}
	for _, i := range res.Issues {
		fmt.Fprintf(w, "NG 第%d問 %s: %s\n", i.Number, subLabel(i.SubNumber), i.Reason)
	}
	for _, i := range res.UnmatchedAnswers {
		fmt.Fprintf(w, "照合 第%d問 %s: %s\n", i.Number, subLabel(i.SubNumber), i.Reason)
	}
}

// allCorrectNumbers は全員正解の問題の番号（「第13問」「第22問 設問1」）を返す。本文は含めない。
func allCorrectNumbers(vs []importer.Valid) []string {
	var out []string
	for _, v := range vs {
		if !v.AllCorrect {
			continue
		}
		if v.SubNumber == 0 {
			out = append(out, fmt.Sprintf("第%d問", v.Number))
		} else {
			out = append(out, fmt.Sprintf("第%d問 %s", v.Number, subLabel(v.SubNumber)))
		}
	}
	return out
}

func subLabel(n int) string {
	if n == 0 {
		return "小問なし"
	}
	return fmt.Sprintf("設問%d", n)
}
