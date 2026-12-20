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

// renderFigures は図表が必要な問題の範囲を画像にする。
func renderFigures(ctx context.Context, d deps, pdfPath string, targets []importer.QuestionKey, regions map[importer.QuestionKey][]importer.Region) ([]store.ImportFigure, error) {
	var out []store.ImportFigure
	for _, k := range targets {
		f := store.ImportFigure{Number: k.Number, SubNumber: k.Sub}
		for _, r := range regions[k] {
			b, err := d.render(ctx, pdfPath, r)
			if err != nil {
				return nil, err
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("第%d問 %s: 画像の読み取り: %w", k.Number, subLabel(k.Sub), err)
			}
			f.PNG = append(f.PNG, b)
			f.Widths = append(f.Widths, cfg.Width)
			f.Heights = append(f.Heights, cfg.Height)
		}
		if len(f.PNG) > 0 {
			out = append(out, f)
		}
	}
	return out, nil
}
