package main

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"os/exec"
	"strconv"

	"github.com/yudai0820/shindanshi-past-questions/backend/internal/importer"
	"github.com/yudai0820/shindanshi-past-questions/backend/internal/store"
)

// figureDPI は画像の解像度。スマホで文字が読める大きさにする。
const figureDPI = 150

// pdftotextLayout は座標つきのレイアウト（pdftotext -bbox-layout）を返す。
func pdftotextLayout(ctx context.Context, pdfPath string) (string, error) {
	out, err := exec.CommandContext(ctx, "pdftotext", "-bbox-layout", pdfPath, "-").Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext -bbox-layout %s: %w", pdfPath, err)
	}
	return string(out), nil
}

// pdftoppm は PDF のページの指定範囲を PNG にする。
func pdftoppm(ctx context.Context, pdfPath string, r importer.Region) ([]byte, error) {
	s := float64(figureDPI) / 72
	x, y := int(r.Left*s), int(r.Top*s)
	w, h := int((r.Right-r.Left)*s)+1, int((r.Bottom-r.Top)*s)+1
	page := strconv.Itoa(r.Page)
	out, err := exec.CommandContext(ctx, "pdftoppm", "-r", strconv.Itoa(figureDPI), "-png", "-singlefile",
		"-f", page, "-l", page,
		"-x", strconv.Itoa(x), "-y", strconv.Itoa(y), "-W", strconv.Itoa(w), "-H", strconv.Itoa(h),
		pdfPath).Output() // 出力ファイル名を指定しないと標準出力に書く（"-" を渡すと「-.png」というファイルになる）
	if err != nil {
		return nil, fmt.Errorf("pdftoppm %s p%d: %w", pdfPath, r.Page, err)
	}
	return out, nil
}

// cropFigures は、問題の範囲ごとに、図・表の部分だけの範囲を求める。
// 図を求められなかったら（描画がない・画像を読めない）nil を返す。捨てた描画の数も返す。
func cropFigures(ctx context.Context, d deps, pdfPath string, regs []importer.Region, pages []importer.Page, choiceFigure bool) ([]importer.Region, int) {
	var out []importer.Region
	dropped := 0
	for _, r := range regs {
		if r.Page < 1 || r.Page > len(pages) {
			continue
		}
		content, ok := importer.ContentRect(pages[r.Page-1])
		if !ok {
			continue
		}
		b, err := d.render(ctx, pdfPath, r)
		if err != nil {
			continue
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			continue
		}
		lines := pages[r.Page-1].Lines
		boxes, n := importer.FigureBoxes(r, importer.InkRects(img, r, figureDPI, lines), lines, choiceFigure, content)
		out = append(out, boxes...)
		dropped += n
	}
	return out, dropped
}

// figureStats は図の切り出しの結果の件数。
// Cropped は図・表の部分だけにした問題、Whole は範囲全体のままの問題、Figures は切り出した図の数、Dropped は捨てた描画の数。
type figureStats struct{ Cropped, Whole, Figures, Dropped int }

// renderFigures は図表が必要な問題の図・表の部分を画像にする。
// 図の位置を求められなかった問題は、問題の範囲全体を画像にする。
func renderFigures(ctx context.Context, d deps, pdfPath string, targets []importer.QuestionKey, regions map[importer.QuestionKey][]importer.Region, pages []importer.Page, choiceFigure map[importer.QuestionKey]bool) ([]store.ImportFigure, figureStats, error) {
	var out []store.ImportFigure
	var st figureStats
	for _, k := range targets {
		f := store.ImportFigure{Number: k.Number, SubNumber: k.Sub}
		regs, dropped := cropFigures(ctx, d, pdfPath, regions[k], pages, choiceFigure[k])
		st.Dropped += dropped
		if len(regs) > 0 {
			st.Cropped++
			st.Figures += len(regs)
		} else {
			regs = regions[k]
			st.Whole++
		}
		for _, r := range regs {
			b, err := d.render(ctx, pdfPath, r)
			if err != nil {
				return nil, st, err
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(b))
			if err != nil {
				return nil, st, fmt.Errorf("第%d問 %s: 画像の読み取り: %w", k.Number, subLabel(k.Sub), err)
			}
			f.PNG = append(f.PNG, b)
			f.Widths = append(f.Widths, cfg.Width)
			f.Heights = append(f.Heights, cfg.Height)
		}
		if len(f.PNG) > 0 {
			out = append(out, f)
		}
	}
	return out, st, nil
}
