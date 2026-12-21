package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/importer"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type fakeStore struct {
	figs      []store.ImportFigure
	called    int
	subjectID int
	year      int
	qs        []store.ImportQuestion
}

func (f *fakeStore) UpsertQuestions(_ context.Context, subjectID, year int, _ string, qs []store.ImportQuestion) error {
	f.called++
	f.subjectID, f.year, f.qs = subjectID, year, qs
	return nil
}

const fakeQ = `
第１問
架空の本文。
ア  甲
イ  乙
ウ  丙
エ  丁
第２問
架空の本文その二。
ア  甲
イ  乙
`

const fakeA = `
問題   設問   正解   配点
第１問  -      イ     2
`

func newDeps(fs *fakeStore, out *bytes.Buffer) deps {
	return deps{
		extract: func(_ context.Context, path string) (string, error) {
			if path == "q.pdf" {
				return fakeQ, nil
			}
			return fakeA, nil
		},
		openStore: func() (questionStore, func(), error) { return fs, func() {}, nil },
		out:       out,
	}
}

var baseArgs = []string{"--subject", "C", "--year", "2026", "--questions", "q.pdf", "--answers", "a.pdf", "--source-url", "https://example.com/q.pdf"}

func TestRunImports(t *testing.T) {
	fs, out := &fakeStore{}, &bytes.Buffer{}
	if err := run(context.Background(), baseArgs, newDeps(fs, out)); err != nil {
		t.Fatal(err)
	}
	if fs.called != 1 || fs.subjectID != 3 || fs.year != 2026 || len(fs.qs) != 1 {
		t.Fatalf("store = %+v", fs)
	}
	q := fs.qs[0]
	if q.AnswerLabel != "イ" || q.Points != 2 || !q.Choices[1].IsCorrect || q.Choices[0].IsCorrect {
		t.Errorf("q = %+v", q)
	}
	rep := out.String()
	if !strings.Contains(rep, "NG 第2問 小問なし") {
		t.Errorf("レポートに NG が出ていない: %s", rep)
	}
	// 本文はレポートに出さない
	if strings.Contains(rep, "架空の本文") || strings.Contains(rep, "甲") {
		t.Errorf("レポートに本文が出ている: %s", rep)
	}
}

// 正解が「－」・配点が「-」の問題は、全選択肢を正解・all_correct として配点 0 で取り込む
func TestRunImportsAllCorrect(t *testing.T) {
	fs, out := &fakeStore{}, &bytes.Buffer{}
	d := newDeps(fs, out)
	d.extract = func(_ context.Context, path string) (string, error) {
		if path == "q.pdf" {
			return fakeQ, nil
		}
		return "問題   設問   正解   配点\n第１問  -      －     -\n第２問  -      ア     3\n", nil
	}
	if err := run(context.Background(), baseArgs, d); err != nil {
		t.Fatal(err)
	}
	if len(fs.qs) != 1 {
		t.Fatalf("qs = %+v", fs.qs)
	}
	q := fs.qs[0]
	if !q.AllCorrect || q.Points != 0 || len(q.Choices) != 4 {
		t.Fatalf("q = %+v", q)
	}
	for _, c := range q.Choices {
		if !c.IsCorrect {
			t.Errorf("全選択肢が正解になっていない: %+v", q.Choices)
		}
	}
	rep := out.String()
	if !strings.Contains(rep, "全員正解として取り込み（1 件）: 第1問") || strings.Contains(rep, "NG 第1問") {
		t.Errorf("レポート: %s", rep)
	}
	if strings.Contains(rep, "架空の本文") {
		t.Errorf("レポートに本文が出ている: %s", rep)
	}
}

func (f *fakeStore) ReplaceFigures(_ context.Context, _, _ int, figs []store.ImportFigure) error {
	f.figs = figs
	return nil
}

const figQ = `
第１問
下の図を見て答えよ。
ア  甲
イ  乙
ウ  丙
エ  丁
第２問
グラフを選べ。
ア
イ
ウ
エ
`

const figA = `
問題   設問   正解   配点
第１問  -      イ     2
第２問  -      ウ     3
`

func layoutLine(text string, y float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<line xMin="50" yMin="%.1f" xMax="300" yMax="%.1f">`, y, y+10)
	for i, w := range strings.Fields(text) {
		fmt.Fprintf(&b, `<word xMin="%d" yMin="%.1f" xMax="%d" yMax="%.1f">%s</word>`, 50+i*40, y, 80+i*40, y+10, w)
	}
	b.WriteString("</line>")
	return b.String()
}

func figLayout() string {
	return `<doc><page width="600" height="800"><flow><block>` +
		layoutLine("第１問", 100) + layoutLine("下の図を見て答えよ。", 120) + layoutLine("ア 甲", 300) +
		layoutLine("第２問", 400) + layoutLine("グラフを選べ。", 420) + layoutLine("ア イ", 450) + layoutLine("ウ エ", 600) +
		`</block></flow></page></doc>`
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRunFigures(t *testing.T) {
	fs, out := &fakeStore{}, &bytes.Buffer{}
	d := newDeps(fs, out)
	d.extract = func(_ context.Context, path string) (string, error) {
		if path == "q.pdf" {
			return figQ, nil
		}
		return figA, nil
	}
	d.layout = func(context.Context, string) (string, error) { return figLayout(), nil }
	img := testPNG(t)
	rendered := 0
	d.render = func(context.Context, string, importer.Region) ([]byte, error) { rendered++; return img, nil }

	// --figures なしでは、選択肢が空の第2問は NG のまま
	if err := run(context.Background(), baseArgs, d); err != nil {
		t.Fatal(err)
	}
	if len(fs.qs) != 1 || fs.figs != nil || rendered != 0 {
		t.Fatalf("--figures なしで画像を扱っている: %+v", fs)
	}

	out.Reset()
	if err := run(context.Background(), append([]string{"--figures"}, baseArgs...), d); err != nil {
		t.Fatal(err)
	}
	if len(fs.qs) != 2 || !fs.qs[0].HasFigure || !fs.qs[1].HasFigure {
		t.Fatalf("qs = %+v", fs.qs)
	}
	if len(fs.qs[1].Choices) != 4 || fs.qs[1].Choices[0].Body != "" || !fs.qs[1].Choices[2].IsCorrect {
		t.Errorf("図の選択肢 = %+v", fs.qs[1].Choices)
	}
	if len(fs.figs) != 2 || len(fs.figs[0].PNG) != 1 || fs.figs[0].Widths[0] != 4 || fs.figs[0].Heights[0] != 3 {
		t.Errorf("figs = %+v", fs.figs)
	}
	if strings.Contains(out.String(), "図を見て") || strings.Contains(out.String(), "グラフを選べ") {
		t.Errorf("レポートに本文が出ている: %s", out)
	}

	// --dry-run では画像を作らない
	rendered, fs.figs = 0, nil
	if err := run(context.Background(), append([]string{"--figures", "--dry-run"}, baseArgs...), d); err != nil {
		t.Fatal(err)
	}
	if rendered != 0 || fs.figs != nil {
		t.Errorf("--dry-run で画像を作っている")
	}
}

func TestRunDryRun(t *testing.T) {
	fs, out := &fakeStore{}, &bytes.Buffer{}
	if err := run(context.Background(), append([]string{"--dry-run"}, baseArgs...), newDeps(fs, out)); err != nil {
		t.Fatal(err)
	}
	if fs.called != 0 {
		t.Error("--dry-run で DB に書いている")
	}
}

func TestRunValidatesArgs(t *testing.T) {
	fs, out := &fakeStore{}, &bytes.Buffer{}
	err := run(context.Background(), []string{"--subject", "H", "--year", "2026"}, newDeps(fs, out))
	if err == nil {
		t.Error("科目が不正でもエラーにならない")
	}
}
