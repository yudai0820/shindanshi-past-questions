package importer

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 図表の画像の切り出し（#29）。
//
// 入力は `pdftotext -bbox-layout` の出力（行・単語の座標つき）。
// 「第N問」「（設問N）」の見出しの位置から、問題ごとのページと上下の範囲を求める。
// 座標の単位は PDF のポイント（1/72 インチ）。問題文・選択肢の本文はログに出さないこと。

// Word は行の中の単語。
type Word struct {
	Text string
	XMin float64
}

// Line は PDF の1行。
type Line struct {
	Text       string // 単語をつないだもの（空白なし）
	XMin, XMax float64
	YMin, YMax float64
	Words      []Word
}

// Page はページ。
type Page struct {
	Width, Height float64
	Lines         []Line
}

// Region は問題の1ページ分の範囲。
type Region struct {
	Page        int // 1 から
	Left, Right float64
	Top, Bottom float64
	PageWidth   float64
	PageHeight  float64
}

// QuestionKey は問題（小問含む）の識別。小問なしは Sub が 0。
type QuestionKey struct{ Number, Sub int }

// ParseLayout は `pdftotext -bbox-layout` の出力からページ・行を読み取る。
func ParseLayout(text string) ([]Page, error) {
	// PDF によっては XML で使えない制御文字（U+0007・U+0008 など）が含まれるので取り除く
	text = stripControl(text)
	dec := xml.NewDecoder(strings.NewReader(text))
	dec.Strict = false
	var pages []Page
	var curLine *Line
	inWord := false
	var wordX float64
	var word strings.Builder
	attrF := func(se xml.StartElement, name string) float64 {
		for _, a := range se.Attr {
			if a.Name.Local == name {
				v, _ := strconv.ParseFloat(a.Value, 64)
				return v
			}
		}
		return 0
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("レイアウトの読み取り: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "page":
				pages = append(pages, Page{Width: attrF(t, "width"), Height: attrF(t, "height")})
			case "line":
				curLine = &Line{XMin: attrF(t, "xMin"), XMax: attrF(t, "xMax"), YMin: attrF(t, "yMin"), YMax: attrF(t, "yMax")}
			case "word":
				inWord = true
				wordX = attrF(t, "xMin")
				word.Reset()
			}
		case xml.CharData:
			if inWord {
				word.Write(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "word":
				inWord = false
				if curLine != nil {
					w := strings.TrimSpace(word.String())
					curLine.Words = append(curLine.Words, Word{Text: w, XMin: wordX})
					curLine.Text += w
				}
			case "line":
				if curLine != nil && len(pages) > 0 {
					p := &pages[len(pages)-1]
					p.Lines = append(p.Lines, *curLine)
				}
				curLine = nil
			}
		}
	}
	return pages, nil
}

var (
	reHeadQ   = regexp.MustCompile(`^第([０-９0-9]+)問$`)
	reHeadSub = regexp.MustCompile(`^[（(]設問([０-９0-9]+)[）)]`)
)

type event struct {
	page int // 0 始まり
	y    float64
	key  QuestionKey
	sub  bool // （設問N）の見出し
}

// contentBounds は、ページ番号・フッターなどを除いた本文の範囲を返す。
func contentBounds(p Page) (left, right, top, bottom float64, ok bool) {
	for _, l := range p.Lines {
		if reFooter.MatchString(l.Text) || rePageNo.MatchString(l.Text) || reSubject.MatchString(l.Text) || l.Text == "" {
			continue
		}
		if !ok {
			left, right, top, bottom, ok = l.XMin, l.XMax, l.YMin, l.YMax, true
			continue
		}
		left, right = min(left, l.XMin), max(right, l.XMax)
		top, bottom = min(top, l.YMin), max(bottom, l.YMax)
	}
	return
}

const (
	regionPad       = 3.0  // 範囲の上下に足す余白（pt）
	regionMinHeight = 12.0 // これより低い範囲は捨てる（pt）
)

// FigureRegions は問題ごとの範囲（ページごと）を返す。
// 範囲は「第N問」「（設問N）」の見出しから次の見出しの直前まで。
// 小問がある問題の最初の小問は、「第N問」の見出し（共通の本文・図表）から始める。
func FigureRegions(pages []Page) map[QuestionKey][]Region {
	var evs []event
	for pi, p := range pages {
		lines := append([]Line(nil), p.Lines...)
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].YMin < lines[j].YMin })
		for _, l := range lines {
			if m := reHeadQ.FindStringSubmatch(l.Text); m != nil {
				evs = append(evs, event{page: pi, y: l.YMin, key: QuestionKey{Number: toInt(m[1])}})
			} else if m := reHeadSub.FindStringSubmatch(l.Text); m != nil && len(evs) > 0 {
				evs = append(evs, event{page: pi, y: l.YMin, key: QuestionKey{Number: evs[len(evs)-1].key.Number, Sub: toInt(m[1])}, sub: true})
			}
		}
	}

	out := map[QuestionKey][]Region{}
	var pendingStart *event
	for i, ev := range evs {
		start := ev
		if !ev.sub {
			if i+1 < len(evs) && evs[i+1].sub && evs[i+1].key.Number == ev.key.Number {
				e := ev
				pendingStart = &e
				continue
			}
		} else if pendingStart != nil && pendingStart.key.Number == ev.key.Number {
			start = *pendingStart
			start.key = ev.key
		}
		pendingStart = nil
		var end *event
		if i+1 < len(evs) {
			end = &evs[i+1]
		}
		if _, dup := out[start.key]; dup {
			continue // 見出しが重複しているときは最初のものを使う
		}
		out[start.key] = spanRegions(pages, start, end)
	}
	return out
}

func spanRegions(pages []Page, start event, end *event) []Region {
	lastPage := len(pages) - 1
	if end != nil {
		lastPage = end.page
	}
	var regs []Region
	for pi := start.page; pi <= lastPage; pi++ {
		left, right, top, bottom, ok := contentBounds(pages[pi])
		if !ok {
			continue
		}
		if pi == start.page {
			top = start.y - regionPad
		}
		if end != nil && pi == end.page {
			bottom = end.y - regionPad
		}
		top = max(top-regionPad, 0)
		bottom = min(bottom+regionPad, pages[pi].Height)
		if bottom-top < regionMinHeight {
			continue
		}
		regs = append(regs, Region{
			Page: pi + 1, Left: max(left-regionPad, 0), Right: min(right+regionPad, pages[pi].Width),
			Top: top, Bottom: bottom, PageWidth: pages[pi].Width, PageHeight: pages[pi].Height,
		})
	}
	return regs
}

// FillFigureChoices は、選択肢を4〜5個読み取れなかった問題に、範囲の中の記号の数から、本文が空の選択肢を補う。
// 補った問題の選択肢は画像（問題の範囲）で見せる。元の問題は変更しない。
// 2つ目の戻り値は、選択肢が図の問題（記号を補った問題と、記号だけ読み取れて本文が空の問題）の集合。
func FillFigureChoices(qs []Question, pages []Page, regions map[QuestionKey][]Region) ([]Question, map[QuestionKey]bool) {
	out := make([]Question, len(qs))
	copy(out, qs)
	filled := map[QuestionKey]bool{}
	for i, q := range out {
		k := QuestionKey{q.Number, q.SubNumber}
		if n := len(q.Choices); n >= 4 && n <= 5 {
			// 記号だけ読み取れて本文が空の選択肢（選択肢が図の問題）は、範囲があれば図の問題として扱う
			if allBlank(q.Choices) && len(regions[k]) > 0 {
				filled[k] = true
			}
			continue
		}
		n := RegionMarkers(pages, regions[k])
		if n < 4 || n > 5 {
			continue
		}
		chs := make([]Choice, n)
		for j := range chs {
			chs[j] = Choice{Label: string([]rune(markers)[j])}
		}
		out[i].Choices = chs
		filled[k] = true
	}
	return out, filled
}

// allBlank は、すべての選択肢の本文が空かを返す。
func allBlank(chs []Choice) bool {
	for _, c := range chs {
		if strings.TrimSpace(c.Body) != "" {
			return false
		}
	}
	return true
}

// RegionMarkers は、範囲の中にある単独の「ア」「イ」…を ア から順に数える。
// 選択肢がグラフの問題は、記号が本文として読み取れないため、座標つきのレイアウトから選択肢の数を求める。
func RegionMarkers(pages []Page, regs []Region) int {
	markerRunes := []rune(markers)
	next := 0
	for _, r := range regs {
		if r.Page < 1 || r.Page > len(pages) {
			continue
		}
		var lines []Line
		for _, l := range pages[r.Page-1].Lines {
			if l.YMin >= r.Top && l.YMax <= r.Bottom {
				lines = append(lines, l)
			}
		}
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].YMin < lines[j].YMin })
		for _, l := range lines {
			ws := append([]Word(nil), l.Words...)
			sort.SliceStable(ws, func(i, j int) bool { return ws[i].XMin < ws[j].XMin })
			for _, w := range ws {
				if next < len(markerRunes) && w.Text == string(markerRunes[next]) {
					next++
				}
			}
		}
	}
	return next
}

// stripControl は、XML で使えない制御文字（タブ・改行・復帰以外の U+0000〜U+001F）を取り除く。
func stripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return -1
		}
		return r
	}, s)
}
