package importer

import (
	"image"
	"image/color"
	"testing"
)

func testRegion() Region {
	return Region{Page: 1, Left: 50, Right: 550, Top: 100, Bottom: 700, PageWidth: 600, PageHeight: 800}
}

func ln(text string, x0, x1, y0, y1 float64) Line {
	return Line{Text: text, XMin: x0, XMax: x1, YMin: y0, YMax: y1}
}

func TestFigureBoxesTwoFigures(t *testing.T) {
	ink := []Rect{
		{100, 300, 200, 300}, {100, 300, 295, 300}, // 1つ目の図（線が2つ）
		{100, 300, 500, 600}, // 2つ目の図
		{60, 540, 400, 401},  // 細い罫線だけ（図にしない）
	}
	lines := []Line{
		ln("本文の1行目", 60, 540, 120, 135), // 図から遠い本文
		ln("第1図", 180, 220, 303, 315),   // 図のタイトル（図の近く）
		ln("凡例", 303, 340, 240, 252),    // 図の横の文字
		ln("本文の長い行", 60, 540, 318, 330), // 図の直下の本文（幅が広い）
		ln("次の本文", 60, 300, 450, 465),   // 図から遠い
	}
	got := FigureBoxes(testRegion(), ink, lines, false)
	if len(got) != 2 {
		t.Fatalf("図の数 = %d, got %+v", len(got), got)
	}
	// 1つ目：タイトル（下端 315）と凡例（右端 340）を含み、本文の行（318〜330）は含まない
	g := got[0]
	if g.Top > 200 || g.Bottom < 315 || g.Bottom >= 318+figPad || g.Right < 340 {
		t.Errorf("1つ目 = %+v", g)
	}
	if got[1].Top < 450 || got[1].Top > 500 || got[1].Bottom < 600 {
		t.Errorf("2つ目 = %+v", got[1])
	}
	if got[0].Page != 1 || got[0].PageWidth != 600 {
		t.Errorf("ページ情報が引き継がれていない: %+v", got[0])
	}
}

func TestFigureBoxesNone(t *testing.T) {
	if got := FigureBoxes(testRegion(), []Rect{{60, 540, 400, 401}, {10, 12, 10, 12}}, nil, false); got != nil {
		t.Errorf("図がないのに範囲がある: %+v", got)
	}
	if got := FigureBoxes(testRegion(), nil, nil, true); got != nil {
		t.Errorf("描画がないのに範囲がある: %+v", got)
	}
}

func TestFigureBoxesChoiceFigure(t *testing.T) {
	ink := []Rect{{100, 200, 200, 260}, {350, 450, 200, 260}, {100, 200, 400, 460}, {350, 450, 400, 460}}
	lines := []Line{
		ln("ア", 70, 80, 190, 202), ln("イ", 320, 330, 190, 202), // 図から少し離れた記号
		ln("ウ", 70, 80, 390, 402), ln("エ", 320, 330, 390, 402),
		ln("問題文", 60, 540, 120, 135),
	}
	got := FigureBoxes(testRegion(), ink, lines, true)
	if len(got) != 1 {
		t.Fatalf("選択肢の図は1つにまとめる: %+v", got)
	}
	g := got[0]
	if g.Left > 70 || g.Right < 450 || g.Top > 190 || g.Bottom < 460 || g.Top < 135 {
		t.Errorf("範囲 = %+v", g)
	}
}

func TestFigureBoxesClampedToRegion(t *testing.T) {
	r := testRegion()
	got := FigureBoxes(r, []Rect{{51, 200, 101, 160}}, nil, false)
	if len(got) != 1 || got[0].Left < r.Left || got[0].Top < r.Top {
		t.Errorf("範囲の外に出ている: %+v", got)
	}
}

func TestInkRects(t *testing.T) {
	// 150dpi。範囲の左上は (72, 72)pt = 画素 (150, 150)。画像は 600x300 画素
	r := Region{Page: 1, Left: 72, Right: 72 + 288, Top: 72, Bottom: 72 + 144}
	img := image.NewGray(image.Rect(0, 0, 600, 300))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	fill := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}
	fill(100, 100, 300, 104) // 図の線
	fill(100, 100, 104, 200)
	fill(400, 50, 460, 70) // 文字の行の中の画素（無視される）
	toPt := func(px float64) float64 { return (150 + px) / 150 * 72 }
	text := []Line{ln("文字", toPt(395), toPt(465), toPt(45), toPt(75))}
	got := InkRects(img, r, 150, text)
	if len(got) != 1 {
		t.Fatalf("まとまりの数 = %d: %+v", len(got), got)
	}
	g := got[0]
	if g.Left > toPt(100)+1 || g.Left < toPt(100)-2 || g.Top > toPt(100)+1 || g.Top < toPt(100)-2 {
		t.Errorf("左上 = %+v, want (%.1f, %.1f)", g, toPt(100), toPt(100))
	}
	if g.Right < toPt(300)-1 || g.Bottom < toPt(200)-1 {
		t.Errorf("右下 = %+v", g)
	}
}
