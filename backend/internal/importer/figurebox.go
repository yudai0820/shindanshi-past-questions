package importer

import (
	"image"
	"sort"
	"strings"
)

// 図・グラフ・表の部分だけの切り出し（#116）。
//
// 問題の範囲の画像から「文字ではない描画」（線・曲線・塗り・埋め込み画像）の座標（ink）を求め、
// 近いものをまとめて図の範囲にする。図の中の文字（軸のラベルなど）は、図に近い行として図に含める。
// 座標の単位は PDF のポイント（1/72 インチ）。問題文・選択肢の本文はログに出さないこと。

// Rect は座標の矩形（ポイント）。
type Rect struct{ Left, Right, Top, Bottom float64 }

const (
	inkGap     = 8.0  // この距離以内の描画は同じ図とみなす（pt）
	textGap    = 4.0  // この距離以内の文字の行は図の一部とみなす（pt）
	minFigW    = 20.0 // これより小さい描画のまとまりは図にしない（罫線・飾りなど、pt）
	minFigH    = 12.0
	minFigSide = 96.0 // 幅・高さの両方がこれ未満（150dpi で 200px 未満）のかたまりは図にしない（pt）
	figPad     = 3.0  // 図の範囲に足す余白（pt）
	wideLine   = 0.8  // 範囲の幅のこの割合を超える行は本文とみなす
	maskPad    = 2.0  // 文字の行の外側でも文字の縁として無視する幅（pt）
	inkCellPx  = 4    // 画素をまとめるセルの大きさ
	inkCellMin = 3    // セルを描画ありとみなす、暗い画素の数
	inkLuma    = 160  // これより暗い画素を描画とみなす（0〜255）
)

func (a Rect) near(b Rect, g float64) bool {
	return a.Left-g <= b.Right && b.Left-g <= a.Right && a.Top-g <= b.Bottom && b.Top-g <= a.Bottom
}

func (a Rect) union(b Rect) Rect {
	return Rect{min(a.Left, b.Left), max(a.Right, b.Right), min(a.Top, b.Top), max(a.Bottom, b.Bottom)}
}

// mergeNear は、g 以内にある矩形を、変化がなくなるまでまとめる。
func mergeNear(rs []Rect, g float64) []Rect {
	rs = append([]Rect(nil), rs...)
	for changed := true; changed; {
		changed = false
		for i := 0; i < len(rs); i++ {
			for j := i + 1; j < len(rs); j++ {
				if rs[i].near(rs[j], g) {
					rs[i] = rs[i].union(rs[j])
					rs = append(rs[:j], rs[j+1:]...)
					j--
					changed = true
				}
			}
		}
	}
	return rs
}

// ContentRect は、ページ番号・フッターなどを除いた本文の範囲を返す。
func ContentRect(p Page) (Rect, bool) {
	l, r, t, b, ok := contentBounds(p)
	return Rect{l, r, t, b}, ok
}

// framed は、幅の広い行 lr が、左右の端のそれぞれに近い描画（罫線の縦線など）に挟まれているかを返す。
// 罫線つきの表の行は、罫線が行で切れて別々の描画になるので、この形のときは表の一部とみなす。
func framed(lr Rect, boxes []Rect) bool {
	var left, right bool
	for _, b := range boxes {
		if b.Bottom-b.Top < minFigH || !b.near(lr, textGap) {
			continue
		}
		left = left || b.Left <= lr.Left+textGap
		right = right || b.Right >= lr.Right-textGap
	}
	return left && right
}

// FigureBoxes は、問題の1ページ分の範囲 r の中で、図・表の範囲を上から順に返す。
// ink は文字以外の描画の矩形、lines は範囲のページの行、content はページの本文の範囲。
// content の外（ページ番号・フッター・ヘッダー）の描画と、小さすぎるかたまりは図にしない。捨てた数を2つ目に返す。
// choiceFigure が true（選択肢が図の問題）のときは、選択肢の記号（ア〜）も含め、すべてを1つの範囲にする。
// 図が見つからなければ nil を返す（呼び出し側が範囲全体にする）。
func FigureBoxes(r Region, ink []Rect, lines []Line, choiceFigure bool, content Rect) ([]Region, int) {
	dropped := 0
	var boxes []Rect
	for _, b := range mergeNear(ink, inkGap) {
		cx, cy := (b.Left+b.Right)/2, (b.Top+b.Bottom)/2
		if cx < content.Left-figPad || cx > content.Right+figPad || cy < content.Top-figPad || cy > content.Bottom+figPad {
			dropped++ // ページ番号・フッター・ヘッダー
			continue
		}
		boxes = append(boxes, b)
	}
	if len(boxes) == 0 {
		return nil, dropped
	}

	width := r.Right - r.Left
	inRange := func(l Line) bool { return l.YMax > r.Top && l.YMin < r.Bottom && l.Text != "" }
	// 図の中や近くの文字（軸のラベル・凡例・表の中身・図のタイトル）を取り込む。
	// 小さな描画（罫線の切れ端）も、ここで文字と一緒になって表の範囲になる
	for changed := true; changed; {
		changed = false
		for bi := range boxes {
			for _, l := range lines {
				if !inRange(l) {
					continue
				}
				lr := Rect{l.XMin, l.XMax, l.YMin, l.YMax}
				if !boxes[bi].near(lr, textGap) || boxes[bi] == boxes[bi].union(lr) {
					continue // 遠い行と、すでに範囲の中にある行
				}
				inside := l.YMin >= boxes[bi].Top && l.YMax <= boxes[bi].Bottom
				if l.XMax-l.XMin > width*wideLine && !inside && !framed(lr, boxes) {
					continue // 本文の行
				}
				boxes[bi] = boxes[bi].union(lr)
				changed = true
			}
		}
		if m := mergeNear(boxes, 0); len(m) != len(boxes) {
			boxes, changed = m, true
		}
	}

	var kept []Rect
	for _, b := range boxes {
		if b.Right-b.Left < minFigW || b.Bottom-b.Top < minFigH {
			dropped++ // 罫線・飾りなど
			continue
		}
		kept = append(kept, b)
	}
	boxes = kept
	if len(boxes) == 0 {
		return nil, dropped
	}

	if choiceFigure {
		all := boxes[0]
		for _, b := range boxes[1:] {
			all = all.union(b)
		}
		for _, l := range lines {
			if inRange(l) && strings.Trim(l.Text, markers) == "" {
				all = all.union(Rect{l.XMin, l.XMax, l.YMin, l.YMax})
			}
		}
		boxes = []Rect{all}
	}

	kept = nil
	for _, b := range boxes {
		if b.Right-b.Left < minFigSide && b.Bottom-b.Top < minFigSide {
			dropped++ // 小さすぎるかたまり（ページ番号の囲みなど）
			continue
		}
		kept = append(kept, b)
	}
	boxes = kept
	if len(boxes) == 0 {
		return nil, dropped
	}

	sort.SliceStable(boxes, func(i, j int) bool { return boxes[i].Top < boxes[j].Top })
	out := make([]Region, 0, len(boxes))
	for _, b := range boxes {
		out = append(out, Region{
			Page: r.Page, PageWidth: r.PageWidth, PageHeight: r.PageHeight,
			Left: max(b.Left-figPad, r.Left), Right: min(b.Right+figPad, r.Right),
			Top: max(b.Top-figPad, r.Top), Bottom: min(b.Bottom+figPad, r.Bottom),
		})
	}
	return out, dropped
}

// InkRects は、範囲 r を dpi で描いた画像から、文字の行の外にある描画（線・図形・画像）の矩形を求める。
// 画像は pdftoppm の -x -y で r.Left・r.Top（の整数画素）から切り出したもの。
func InkRects(img image.Image, r Region, dpi float64, lines []Line) []Rect {
	s := dpi / 72
	x0, y0 := float64(int(r.Left*s)), float64(int(r.Top*s))
	b := img.Bounds()
	cw := (b.Dx() + inkCellPx - 1) / inkCellPx
	ch := (b.Dy() + inkCellPx - 1) / inkCellPx
	if cw == 0 || ch == 0 {
		return nil
	}

	// 文字の行（外側に少し余裕をもたせる）を、画像の画素の座標にする
	var masks []image.Rectangle
	for _, l := range lines {
		if l.YMax <= r.Top || l.YMin >= r.Bottom {
			continue
		}
		masks = append(masks, image.Rect(
			int((l.XMin-maskPad)*s-x0), int((l.YMin-maskPad)*s-y0),
			int((l.XMax+maskPad)*s-x0)+1, int((l.YMax+maskPad)*s-y0)+1))
	}
	masked := func(x, y int) bool {
		p := image.Pt(x, y)
		for _, m := range masks {
			if p.In(m) {
				return true
			}
		}
		return false
	}

	count := make([]int, cw*ch)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			cr, cg, cb, ca := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if ca == 0 {
				continue
			}
			luma := (299*(cr>>8) + 587*(cg>>8) + 114*(cb>>8)) / 1000
			if luma >= inkLuma || masked(x, y) {
				continue
			}
			count[(y/inkCellPx)*cw+x/inkCellPx]++
		}
	}

	// 隣り合う（斜めも含む）セルをつなげて、まとまりごとの矩形にする
	seen := make([]bool, cw*ch)
	var out []Rect
	for start := range count {
		if count[start] < inkCellMin || seen[start] {
			continue
		}
		minX, maxX, minY, maxY := cw, 0, ch, 0
		stack := []int{start}
		seen[start] = true
		for len(stack) > 0 {
			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			cx, cy := c%cw, c/cw
			minX, maxX, minY, maxY = min(minX, cx), max(maxX, cx), min(minY, cy), max(maxY, cy)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := cx+dx, cy+dy
					if nx < 0 || ny < 0 || nx >= cw || ny >= ch {
						continue
					}
					n := ny*cw + nx
					if !seen[n] && count[n] >= inkCellMin {
						seen[n] = true
						stack = append(stack, n)
					}
				}
			}
		}
		out = append(out, Rect{
			Left:   (x0 + float64(minX*inkCellPx)) / s,
			Right:  (x0 + float64((maxX+1)*inkCellPx)) / s,
			Top:    (y0 + float64(minY*inkCellPx)) / s,
			Bottom: (y0 + float64((maxY+1)*inkCellPx)) / s,
		})
	}
	return out
}
