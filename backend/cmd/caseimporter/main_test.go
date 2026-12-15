package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type fakeCaseStore struct {
	calls int
	qs    []store.ImportCaseQuestion
	num   int
}

func (f *fakeCaseStore) UpsertCase(_ context.Context, _, number int, _, _, _ string, qs []store.ImportCaseQuestion) error {
	f.calls++
	f.num = number
	f.qs = qs
	return nil
}

// テスト用の架空の事例（実際の過去問の文章ではない）
const text = `注意事項
X.indd 1 
 Ａ社は架空の会社である。
第 １ 問（配点 40 点）
 強みを 60 字以内で述べよ。
第 ２ 問（配点 60 点）
 戦略を 100 字以内で述べよ。
`

func TestRun(t *testing.T) {
	fs := &fakeCaseStore{}
	var out bytes.Buffer
	d := deps{
		extract:   func(context.Context, string) (string, error) { return text, nil },
		openStore: func() (caseStore, func(), error) { return fs, func() {}, nil },
		out:       &out,
	}
	if err := run(context.Background(), []string{"--case", "B", "--year", "2026", "--pdf", "x.pdf", "--source-url", "https://example.com/x.pdf"}, d); err != nil {
		t.Fatal(err)
	}
	if fs.calls != 1 || fs.num != 2 || len(fs.qs) != 2 {
		t.Fatalf("calls=%d num=%d qs=%d", fs.calls, fs.num, len(fs.qs))
	}
	if strings.Contains(out.String(), "架空の会社") {
		t.Error("レポートに与件文の本文が出ている")
	}
}

func TestRunDryRunAndErrors(t *testing.T) {
	fs := &fakeCaseStore{}
	d := deps{
		extract:   func(context.Context, string) (string, error) { return text, nil },
		openStore: func() (caseStore, func(), error) { return fs, func() {}, nil },
		out:       &bytes.Buffer{},
	}
	if err := run(context.Background(), []string{"--case", "A", "--year", "2026", "--pdf", "x", "--source-url", "u", "--dry-run"}, d); err != nil {
		t.Fatal(err)
	}
	if fs.calls != 0 {
		t.Error("--dry-run なのに DB に書いた")
	}
	if err := run(context.Background(), []string{"--case", "E", "--year", "2026", "--pdf", "x", "--source-url", "u"}, d); err == nil {
		t.Error("--case E でエラーにならない")
	}
}
