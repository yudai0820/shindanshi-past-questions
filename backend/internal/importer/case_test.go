package importer

import (
	"strings"
	"testing"
)

// テスト用の架空の事例（実際の過去問の文章ではない）
const sampleCase = `
                    Ａ        令和  年度  第2次試験問題
                     1  注意事項です。
                     2  解答用紙に記入すること。
XXXXX.indd   1                                         2026/10/13   13:21:51
                     Ａ社は、架空の町で菓子を作る会社である。従業員は
                    20名である。
                     社長は2代目で、新しい販路を広げたいと考えている。
                    一方で、職人の高齢化が課題である。
                                        1
XXXXX.indd   2                                         2026/10/13   13:21:52
                    第 １ 問（配点 20 点）
                     Ａ社の強みを 60 字以内で述べよ。
                    第 ２ 問（配点 30 点）
                     Ａ社の課題と対応策について答えよ。
                    （設問１）
                     課題を 50 字以内で述べよ。
                    （設問２）（配点 10 点）
                     対応策を 100 字以内で述べよ。
                    第 ３ 問（配点 50 点）
                     今後の戦略を 150 字以内で助言せよ。
                                        2
XXXXX.indd   3                                         2026/10/13   13:21:52
`

func TestParseCase(t *testing.T) {
	c, err := ParseCase(sampleCase)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(c.Body, "注意事項") {
		t.Errorf("1ページ目（注意事項）が与件文に入っている: %q", c.Body)
	}
	wantBody := "Ａ社は、架空の町で菓子を作る会社である。従業員は20名である。\n社長は2代目で、新しい販路を広げたいと考えている。一方で、職人の高齢化が課題である。"
	if c.Body != wantBody {
		t.Errorf("与件文\n got %q\nwant %q", c.Body, wantBody)
	}
	if len(c.Questions) != 4 {
		t.Fatalf("設問数 = %d, want 4", len(c.Questions))
	}
	q := c.Questions
	if q[0].Number != 1 || q[0].SubNumber != 0 || q[0].CharLimit != 60 || q[0].Points != 20 {
		t.Errorf("第1問 = %+v", q[0])
	}
	// 設問2だけ配点（10）が書かれている → 設問1は残りの 20
	if q[1].Number != 2 || q[1].SubNumber != 1 || q[1].CharLimit != 50 || q[1].Points != 20 {
		t.Errorf("第2問 設問1 = %+v", q[1])
	}
	if !strings.HasPrefix(q[1].Body, "Ａ社の課題と対応策について答えよ。\n") {
		t.Errorf("小問に前文が付いていない: %q", q[1].Body)
	}
	if q[2].SubNumber != 2 || q[2].CharLimit != 100 || q[2].Points != 10 {
		t.Errorf("第2問 設問2 = %+v", q[2])
	}
	if q[3].Number != 3 || q[3].CharLimit != 150 || q[3].Points != 50 {
		t.Errorf("第3問 = %+v", q[3])
	}
}

// 2022年度以前の PDF は組版フッター（.indd）が無く、ページは改ページ（\f）で区切られる
func TestParseCasePageBreak(t *testing.T) {
	text := strings.NewReplacer(
		"XXXXX.indd   1                                         2026/10/13   13:21:51\n", "\f",
		"XXXXX.indd   2                                         2026/10/13   13:21:52\n", "\f",
		"XXXXX.indd   3                                         2026/10/13   13:21:52\n", "\f",
	).Replace(sampleCase)
	if strings.Contains(text, ".indd") {
		t.Fatal("テストデータにフッターが残っている")
	}
	got, err := ParseCase(text)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ParseCase(sampleCase)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != want.Body {
		t.Errorf("Body = %q, want %q", got.Body, want.Body)
	}
	if len(got.Questions) != len(want.Questions) {
		t.Fatalf("設問の数 = %d, want %d", len(got.Questions), len(want.Questions))
	}
	for i := range got.Questions {
		if got.Questions[i] != want.Questions[i] {
			t.Errorf("設問 %d = %+v, want %+v", i, got.Questions[i], want.Questions[i])
		}
	}
}

func TestParseCaseSubPointsSplit(t *testing.T) {
	text := strings.Replace(sampleCase, "（設問２）（配点 10 点）", "（設問２）", 1)
	c, err := ParseCase(text)
	if err != nil {
		t.Fatal(err)
	}
	// 小問に配点がないときは問題の配点（30）を均等に分ける
	if c.Questions[1].Points != 15 || c.Questions[2].Points != 15 {
		t.Errorf("配点の按分 = %d, %d, want 15, 15", c.Questions[1].Points, c.Questions[2].Points)
	}
	valid, issues, warnings, err := ValidateCase(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(valid) != 4 || len(issues) != 0 || len(warnings) != 0 {
		t.Errorf("valid=%d issues=%v warnings=%v", len(valid), issues, warnings)
	}
}

func TestValidateCase(t *testing.T) {
	c := Case{Body: "与件文", Questions: []CaseQuestion{
		{Number: 1, Body: "設問", CharLimit: 100, Points: 50},
		{Number: 2, Body: "計算せよ", CharLimit: 0, Points: 30},
		{Number: 1, Body: "重複", CharLimit: 100, Points: 20},
	}}
	valid, issues, warnings, err := ValidateCase(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(valid) != 1 || len(issues) != 2 {
		t.Fatalf("valid=%d issues=%v", len(valid), issues)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v（配点合計 100 のはず）", warnings)
	}
	if _, _, _, err := ValidateCase(Case{Body: " "}); err == nil {
		t.Error("与件文が空でもエラーにならない")
	}
}

func TestParseCaseErrors(t *testing.T) {
	if _, err := ParseCase("フッターのないテキスト"); err == nil {
		t.Error("フッターがないのにエラーにならない")
	}
	if _, err := ParseCase("x.indd 1 \n本文だけ"); err == nil {
		t.Error("設問がないのにエラーにならない")
	}
}

func TestJoinParagraphs(t *testing.T) {
	// 架空の与件文。レイアウトのずれで字下げが1つずれた行・ルビだけの行・段落の書き出しを含む
	lines := []string{
		"   　Ａ社は架空の町で菓子を作る会社であり、土産",
		"  品や贈答品を扱う。",
		"                へい たん",
		"   　社長は物流の兵站を見直したいと考えて",
		"  いる。従業員は20名である。",
		"  創業は100年前",
		"   である。",
	}
	got := joinParagraphs(lines)
	want := "Ａ社は架空の町で菓子を作る会社であり、土産品や贈答品を扱う。\n社長は物流の兵站を見直したいと考えている。従業員は20名である。創業は100年前である。"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestIsRubyLine(t *testing.T) {
	for _, s := range []string{"へい たん", "しょう ゆ", "おけ", "ぜい じゃく"} {
		if !isRubyLine(s) {
			t.Errorf("%q をルビとみなさない", s)
		}
	}
	for _, s := range []string{"た。", "Ａ社は", "ことになったのである", ""} {
		if isRubyLine(s) {
			t.Errorf("%q をルビとみなした", s)
		}
	}
}

func TestJoinParagraphsKeepsHiraganaOnlyWrappedLine(t *testing.T) {
	// 折り返しでひらがなだけになった本文の行（字下げは本文と同じ）は消さない。
	// 字下げが深くても、直前の行が文の途中で終わっていれば段落を分けない
	lines := []string{
		"  Ａ社は新しい商品を開発",
		"  していきたい",
		"  と考えている。社長は",
		"   地元の出身である。",
	}
	got := joinParagraphs(lines)
	want := "Ａ社は新しい商品を開発していきたいと考えている。社長は地元の出身である。"
	if got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}
