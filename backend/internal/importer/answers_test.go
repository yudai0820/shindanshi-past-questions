package importer

import "testing"

func answerMap(text string) map[[2]int]Answer {
	got := map[[2]int]Answer{}
	for _, a := range ParseAnswers(text) {
		got[[2]int{a.Number, a.SubNumber}] = a
	}
	return got
}

func checkAnswers(t *testing.T, text string, want []Answer) {
	t.Helper()
	got := answerMap(text)
	for _, w := range want {
		if g, ok := got[[2]int{w.Number, w.SubNumber}]; !ok || g != w {
			t.Errorf("第%d問設問%d = %+v (ok=%v), want %+v", w.Number, w.SubNumber, g, ok, w)
		}
	}
}

// 架空の正解表。実際の正解 PDF の行の形（設問欄が空・全角の「－」・注記つき）だけを再現する。
func TestParseAnswersVariants(t *testing.T) {
	text := `
問題      設問   正解   配点          問題      設問   正解   配点
第1問     -      ア     3              第3問         イ      3
第2問            ウ     4              第4問    －    エ     2
第19問    －     ア     2              設問2    イ    2
第21問   -      イ     2              第22問   ※設問1    －    -
                                       設問2     イ    3
`
	checkAnswers(t, text, []Answer{
		{1, 0, "ア", 3}, {2, 0, "ウ", 4}, // 設問欄が空
		{3, 0, "イ", 3}, {4, 0, "エ", 2}, // 右列の設問欄が空・全角「－」
		{19, 0, "ア", 2}, {4, 2, "イ", 2}, // 設問欄が全角「－」・右列の続き
		{22, 1, "-", 0}, {22, 2, "イ", 3}, // 正解が「－」・配点が「-」・行頭の注記
	})
}

// 左列の最後の問題の小問が、右列の先頭に続く。
func TestParseAnswersSubContinuesInRightColumn(t *testing.T) {
	text := `
問題     設問     正解    配点          問題    設問    正解   配点
第1問     -      ア     3                設問２     ア    3
第19問    -      イ     3
第20問   設問１     オ     3         ＿ ＿                100
`
	checkAnswers(t, text, []Answer{
		{19, 0, "イ", 3}, {20, 1, "オ", 3}, {20, 2, "ア", 3},
	})
}

func TestValidateAllCorrectAnswer(t *testing.T) {
	good := []Choice{{"ア", "a"}, {"イ", "b"}, {"ウ", "c"}, {"エ", "d"}}
	res := Validate([]Question{{Number: 1, Choices: good}}, []Answer{{1, 0, "-", 3}})
	if len(res.Issues) != 0 || len(res.Valid) != 1 {
		t.Fatalf("res = %+v", res)
	}
	if v := res.Valid[0]; !v.AllCorrect || v.AnswerLabel != AllCorrectLabel {
		t.Errorf("valid = %+v", v)
	}
}

// 配点が「-」（0）でも NG にならず、配点 0 のまま取り込まれる
func TestValidateAllCorrectWithZeroPoints(t *testing.T) {
	good := []Choice{{"ア", "a"}, {"イ", "b"}, {"ウ", "c"}, {"エ", "d"}}
	qs := []Question{{Number: 22, SubNumber: 1, Choices: good}, {Number: 22, SubNumber: 2, Choices: good}}
	res := Validate(qs, []Answer{{22, 1, "-", 0}, {22, 2, "イ", 3}})
	if len(res.Issues) != 0 || len(res.Valid) != 2 {
		t.Fatalf("res = %+v", res)
	}
	if !res.Valid[0].AllCorrect || res.Valid[0].Points != 0 || res.Valid[1].AllCorrect {
		t.Errorf("valid = %+v", res.Valid)
	}
}
