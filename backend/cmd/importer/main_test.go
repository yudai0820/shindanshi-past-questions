package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

type fakeStore struct {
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
