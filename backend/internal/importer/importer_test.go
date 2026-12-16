package importer

import (
	"strings"
	"testing"
)

// 架空の問題テキスト。実際の過去問の文章は含めない。
const sampleQuestions = `
第１問
サンプル問題の本文その一。
下記のア〜エのうち正しいものを選べ。
〔解答群〕
ア  選択肢甲
イ  選択肢乙
ウ  選択肢丙
   続きの行
エ  選択肢丁
 3
sample_A.indd  12   2026/01/01 00:00
Ａ
第２問
（設問１）
サンプルの小問その一。図を参照せよ。
ア  甲
イ  乙
ウ  丙
エ  丁
オ  戊
（設問２）
サンプルの小問その二。本文中の
ア という語は選択肢ではない。
ア  いち
イ  に
ウ  さん
エ  よん
第１０問
共通の前置き文。
（設問１）
小問A。
ア  1つ目
イ  2つ目
ウ  3つ目
エ  4つ目
（設問２）
小問B。
ア  a
イ  b
`

const sampleAnswers = `
問題      設問   正解   配点          問題      設問   正解   配点
第１問    -      イ     2             第２問    1      ア     3
                                      　        2      エ     3
第１０問  設問1   ウ     2
`

func TestParseQuestions(t *testing.T) {
	qs := ParseQuestions(sampleQuestions)
	if len(qs) != 5 {
		t.Fatalf("問題数 = %d, want 5", len(qs))
	}

	q1 := qs[0]
	if q1.Number != 1 || q1.SubNumber != 0 || !q1.HasGroup {
		t.Errorf("第1問 = %+v", q1)
	}
	if len(q1.Choices) != 4 {
		t.Fatalf("第1問の選択肢数 = %d, want 4", len(q1.Choices))
	}
	if got := q1.Choices[2].Body; got != "選択肢丙続きの行" {
		t.Errorf("複数行の選択肢 = %q", got)
	}
	// ページ番号・フッター・科目記号は選択肢に混ざらない
	if got := q1.Choices[3].Body; got != "選択肢丁" {
		t.Errorf("フッター除去 = %q", got)
	}

	q2 := qs[1]
	if q2.Number != 2 || q2.SubNumber != 1 || len(q2.Choices) != 5 || !q2.HasFigure() {
		t.Errorf("第2問設問1 = %+v", q2)
	}
	// 本文中の「ア という語」は選択肢の開始とみなさない（既にアが現れているため、直前の選択肢の続きになる）
	q3 := qs[2]
	if q3.SubNumber != 2 || len(q3.Choices) != 4 {
		t.Fatalf("第2問設問2 = %+v", q3)
	}
	if !strings.Contains(q3.Choices[0].Body, "いち") {
		t.Errorf("設問2の選択肢ア = %q", q3.Choices[0].Body)
	}

	q4 := qs[3]
	if q4.Number != 10 || q4.SubNumber != 1 || q4.Lead != "共通の前置き文。" {
		t.Errorf("第10問設問1 = %+v", q4)
	}
	if qs[4].Lead != q4.Lead {
		t.Errorf("小問に共通の本文が引き継がれていない: %q", qs[4].Lead)
	}
}

func TestParseAnswers(t *testing.T) {
	as := ParseAnswers(sampleAnswers)
	want := []Answer{
		{1, 0, "イ", 2},
		{2, 1, "ア", 3},
		{2, 2, "エ", 3},
		{10, 1, "ウ", 2},
	}
	// 「-」だけの行（正解が「-」）も1行として読まれるため、先に想定行を取り出して比べる
	var got []Answer
	for _, a := range as {
		if a.Label != "-" {
			got = append(got, a)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("正解表 = %+v", as)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("行%d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestValidate(t *testing.T) {
	qs := ParseQuestions(sampleQuestions)
	var answers []Answer
	for _, a := range ParseAnswers(sampleAnswers) {
		if a.Label != "-" {
			answers = append(answers, a)
		}
	}
	res := Validate(qs, answers)

	if len(res.Valid) != 4 {
		t.Errorf("OK = %d, want 4 (issues: %+v)", len(res.Valid), res.Issues)
	}
	// 第10問設問2 は選択肢が2個で、正解表にも行がない
	if len(res.Issues) != 1 || res.Issues[0].Number != 10 || res.Issues[0].SubNumber != 2 {
		t.Fatalf("NG = %+v", res.Issues)
	}
	if !strings.Contains(res.Issues[0].Reason, "選択肢が2個") || !strings.Contains(res.Issues[0].Reason, "正解表に対応する行がない") {
		t.Errorf("理由 = %q", res.Issues[0].Reason)
	}
	if res.TotalPoints != 10 {
		t.Errorf("配点合計 = %d, want 10", res.TotalPoints)
	}
}

func TestValidateRejects(t *testing.T) {
	good := []Choice{{"ア", "a"}, {"イ", "b"}, {"ウ", "c"}, {"エ", "d"}}
	tests := []struct {
		name    string
		q       Question
		answers []Answer
		reason  string
	}{
		{"正解が選択肢にない", Question{Number: 1, Choices: good}, []Answer{{1, 0, "オ", 2}}, "正解の記号が選択肢にない"},
		{"本文が空", Question{Number: 1, Choices: []Choice{{"ア", "a"}, {"イ", ""}, {"ウ", "c"}, {"エ", "d"}}}, []Answer{{1, 0, "ア", 2}}, "選択肢の本文が空"},
		{"連番でない", Question{Number: 1, Choices: []Choice{{"イ", "a"}, {"ウ", "b"}, {"エ", "c"}, {"オ", "d"}}}, []Answer{{1, 0, "イ", 2}}, "アから連番でない"},
		{"正解表なし", Question{Number: 1, Choices: good}, nil, "正解表に対応する行がない"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := Validate([]Question{tt.q}, tt.answers)
			if len(res.Valid) != 0 || len(res.Issues) != 1 || !strings.Contains(res.Issues[0].Reason, tt.reason) {
				t.Errorf("res = %+v", res)
			}
		})
	}
}

func TestValidateReportsUnmatchedAnswers(t *testing.T) {
	res := Validate(nil, []Answer{{5, 0, "ア", 2}})
	if len(res.UnmatchedAnswers) != 1 {
		t.Errorf("UnmatchedAnswers = %+v", res.UnmatchedAnswers)
	}
}

func TestParseQuestionsKeepsItemLineBreaks(t *testing.T) {
	// 架空の問題。本文中の a〜d の項目と、選択肢の中で折り返された組み合わせ
	text := `
第１問
架空の用語と説明の組み合わせとして、最も適切なものを選べ。
ａ　甲を表す数値
ｂ　乙を表す数値
ｃ　丙を表す数値。ａ社の例は含まない
ア  ａ：用語一  ｂ：用語二
    ｃ：用語三
イ  ａ：用語四  ｂ：用語五
    ｃ：用語六
`
	qs := ParseQuestions(text)
	if len(qs) != 1 {
		t.Fatalf("問題数 = %d", len(qs))
	}
	wantBody := "架空の用語と説明の組み合わせとして、最も適切なものを選べ。\nａ　甲を表す数値\nｂ　乙を表す数値\nｃ　丙を表す数値。ａ社の例は含まない"
	if qs[0].Body != wantBody {
		t.Errorf("本文\n got %q\nwant %q", qs[0].Body, wantBody)
	}
	if got := qs[0].Choices[0].Body; got != "ａ：用語一  ｂ：用語二　ｃ：用語三" {
		t.Errorf("選択肢ア = %q", got)
	}
}

func TestJoinWith(t *testing.T) {
	// 文の途中の折り返しはそのままつなぐ。「ａ社」は項目とみなさない
	got := joinWith([]string{"  前文の途中で", "折り返した文。", "ａ社は架空の会社", "① 項目その一", "（２）項目その二"}, "\n")
	want := "前文の途中で折り返した文。ａ社は架空の会社\n① 項目その一\n（２）項目その二"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestParseQuestionsDropsRubyLines(t *testing.T) {
	// 架空の問題。本文の途中と選択肢の間に、深く字下げされたルビだけの行がある
	text := `
第１問
架空の会社は、地元の
                    しょう ゆ
醤油を使った商品を作っている。正しいものを選べ。
ア  流暢な説明をする。
                         りゅうちょう
イ  別の選択肢
ウ  さらに別の選択肢
`
	qs := ParseQuestions(text)
	if len(qs) != 1 {
		t.Fatalf("問題数 = %d", len(qs))
	}
	if want := "架空の会社は、地元の醤油を使った商品を作っている。正しいものを選べ。"; qs[0].Body != want {
		t.Errorf("本文\n got %q\nwant %q", qs[0].Body, want)
	}
	if got := qs[0].Choices[0].Body; got != "流暢な説明をする。" {
		t.Errorf("選択肢ア = %q", got)
	}
	if len(qs[0].Choices) != 3 {
		t.Errorf("選択肢の数 = %d", len(qs[0].Choices))
	}
}

func TestDropRubyLinesKeepsBodyAndChoices(t *testing.T) {
	// 本文と同じ字下げのひらがなだけの行と、選択肢の行は残す
	// 選択肢の折り返しで、記号の分だけ深く字下げされたひらがなだけの行も残す
	lines := []string{"本文の一行目で", "していきたい", "ア  いち", "    ことができる", "イ  に"}
	got := dropRubyLines(lines)
	if len(got) != len(lines) {
		t.Errorf("行が消えた: %q", got)
	}
}
