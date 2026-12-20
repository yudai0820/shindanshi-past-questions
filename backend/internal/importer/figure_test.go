package importer

import (
	"fmt"
	"strings"
	"testing"
)

func bboxLine(text string, y float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<line xMin="50" yMin="%.1f" xMax="500" yMax="%.1f">`, y, y+10)
	for i, w := range strings.Fields(text) {
		fmt.Fprintf(&b, `<word xMin="%d" yMin="%.1f" xMax="%d" yMax="%.1f">%s</word>`, 50+i*40, y, 80+i*40, y+10, w)
	}
	b.WriteString("</line>")
	return b.String()
}

func bboxPage(lines ...string) string {
	return `<page width="600" height="800"><flow><block>` + strings.Join(lines, "") + `</block></flow></page>`
}

func TestFigureRegions(t *testing.T) {
	xml := `<?xml version="1.0"?><!DOCTYPE html><html><body><doc>` +
		bboxPage(bboxLine("第１問", 100), bboxLine("共通の本文", 120),
			bboxLine("（設問１）", 200), bboxLine("本文", 220),
			bboxLine("（設問２）", 400), bboxLine("本文", 420),
			bboxLine("12", 780)) +
		bboxPage(bboxLine("続き", 60), bboxLine("第２問", 300), bboxLine("本文", 320)) +
		`</doc></body></html>`
	pages, err := ParseLayout(xml)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || len(pages[0].Lines) != 7 {
		t.Fatalf("pages = %+v", pages)
	}
	regs := FigureRegions(pages)

	// 最初の小問は「第1問」の見出しから（共通の本文を含める）
	r := regs[QuestionKey{1, 1}]
	if len(r) != 1 || r[0].Page != 1 || r[0].Top > 100 || r[0].Bottom < 395 || r[0].Bottom > 400 {
		t.Errorf("1-1 = %+v", r)
	}
	// 2つ目の小問は次ページにまたがる。ページ番号の行は含めない
	r = regs[QuestionKey{1, 2}]
	if len(r) != 2 || r[0].Page != 1 || r[1].Page != 2 || r[0].Top > 400 || r[0].Bottom > 440 || r[1].Top > 60 || r[1].Bottom < 295 || r[1].Bottom > 300 {
		t.Errorf("1-2 = %+v", r)
	}
	// 最後の問題は本文の終わりまで
	r = regs[QuestionKey{2, 0}]
	if len(r) != 1 || r[0].Page != 2 || r[0].Top > 300 || r[0].Bottom < 330 {
		t.Errorf("2 = %+v", r)
	}
	if _, ok := regs[QuestionKey{1, 0}]; ok {
		t.Errorf("小問がある問題の見出しだけの範囲は作らない")
	}
}

func TestFillFigureChoices(t *testing.T) {
	xml := `<doc>` + bboxPage(bboxLine("第１問", 100), bboxLine("ア イ", 200), bboxLine("ウ エ", 300), bboxLine("第２問", 500)) + `</doc>`
	pages, err := ParseLayout(xml)
	if err != nil {
		t.Fatal(err)
	}
	regs := FigureRegions(pages)
	qs := []Question{{Number: 1, Body: "本文"}, {Number: 2, Choices: []Choice{{Label: "ア", Body: "a"}, {Label: "イ", Body: "b"}, {Label: "ウ", Body: "c"}, {Label: "エ", Body: "d"}}}}
	got, filled := FillFigureChoices(qs, pages, regs)
	if !filled[QuestionKey{1, 0}] || filled[QuestionKey{2, 0}] {
		t.Errorf("補った問題の集合 = %v", filled)
	}
	if len(got[0].Choices) != 4 || got[0].Choices[3].Label != "エ" || got[0].Choices[0].Body != "" {
		t.Errorf("補った選択肢 = %+v", got[0].Choices)
	}
	if len(qs[0].Choices) != 0 {
		t.Errorf("元の問題を変更している")
	}
	if len(got[1].Choices) != 4 || got[1].Choices[0].Body != "a" {
		t.Errorf("読み取れた選択肢を変更している = %+v", got[1].Choices)
	}
}

func TestValidateWithFigures(t *testing.T) {
	qs := []Question{{Number: 1, Choices: []Choice{{Label: "ア"}, {Label: "イ"}, {Label: "ウ"}, {Label: "エ"}}}}
	as := []Answer{{Number: 1, Label: "イ", Points: 2}}
	if r := Validate(qs, as); len(r.Valid) != 0 {
		t.Errorf("図なしでは選択肢の本文が空の問題は NG: %+v", r)
	}
	r := ValidateWithFigures(qs, as, func(n, _ int) bool { return n == 1 })
	if len(r.Valid) != 1 || !r.Valid[0].EmptyChoices() {
		t.Errorf("r = %+v", r)
	}
}

func TestParseLayoutControlChars(t *testing.T) {
	text := "<doc><page width=\"600\" height=\"800\"><flow><block>" +
		"<line xMin=\"50\" yMin=\"100\" xMax=\"300\" yMax=\"110\"><word xMin=\"50\" yMin=\"100\" xMax=\"80\" yMax=\"110\">第１問\a\b</word></line>" +
		"</block></flow></page></doc>"
	pages, err := ParseLayout(text)
	if err != nil {
		t.Fatalf("制御文字を含むレイアウトでエラー: %v", err)
	}
	if len(pages) != 1 || len(pages[0].Lines) != 1 {
		t.Fatalf("pages = %+v", pages)
	}
}
