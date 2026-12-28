package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"math"
)

// Render from the final cropped PDF. Keep the vector artifact independent of
// display resolution, with enough samples for 400% on a normal Retina display.
func previewDPI(w, h float64) int {
	scale := min(8.0, 8192/math.Max(w, h), math.Sqrt((4<<20)/(w*h)))
	return int(math.Floor(72 * scale))
}

type bitmapBuffer []byte

func (b *bitmapBuffer) Write(p []byte) (int, error) {
	if len(p) > (20<<20)-len(*b) {
		return 0, errors.New("位图超过 20 MiB，请减小字号或分辨率")
	}
	*b = append(*b, p...)
	return len(p), nil
}

func (c Compiler) Preview(ctx context.Context, a Artifact) ([]byte, string, error) {
	path, err := FindGhostscript(c.GhostscriptPath)
	if err != nil {
		return nil, "", err
	}
	dpi := previewDPI(a.WidthBP, a.HeightBP)
	if dpi < 1 || dpi > 576 || a.WidthBP <= 0 || a.HeightBP <= 0 || len(a.PDF) == 0 {
		return nil, "", errors.New("无效的预览尺寸或 PDF")
	}
	return renderPNG(ctx, path, a.PDF, dpi, "pngalpha", 4300000)
}

// ExportPNG renders the physical export page, independently of preview zoom or
// the preview's adaptive DPI. Never silently downsample a requested export.
func (c Compiler) ExportPNG(ctx context.Context, a Artifact, opts PDFOptions, dpi int) ([]byte, error) {
	if dpi < 72 || dpi > 1200 {
		return nil, errors.New("位图分辨率应为 72 到 1200 dpi")
	}
	m := opts.Margins
	pixels := func(bp, margin float64) float64 {
		return math.Round((bp*float64(opts.Scale)/100 + margin) * float64(dpi) / 72)
	}
	w, h := pixels(a.WidthBP, m.Left+m.Right), pixels(a.HeightBP, m.Top+m.Bottom)
	if !(w >= 1 && h >= 1) {
		return nil, errors.New("位图尺寸不足 1 像素，请提高导出比例或分辨率")
	}
	if w > 8192 || h > 8192 || w*h > 16<<20 {
		return nil, errors.New("位图尺寸过大，请降低导出比例或分辨率")
	}
	opts.Outlined = false
	pdf, err := c.ExportPDF(ctx, a, opts)
	if err != nil {
		return nil, err
	}
	path, err := FindGhostscript(c.GhostscriptPath)
	if err != nil {
		return nil, err
	}
	device := "pngalpha"
	if opts.WhiteBackground {
		device = "png16m"
	}
	data, _, err := renderPNG(ctx, path, pdf, dpi, device, 16<<20)
	return data, err
}

func renderPNG(ctx context.Context, path string, pdf []byte, dpi int, device string, maxPixels int) ([]byte, string, error) {
	var out bitmapBuffer
	log, err := runGS(ctx, path, pdf, &out, "-sDEVICE="+device, "-dTextAlphaBits=4", "-dGraphicsAlphaBits=4", "-dFirstPage=1", "-dLastPage=1",
		fmt.Sprintf("-r%d", dpi), "-sstdout=%stderr", "-sOutputFile=%stdout", "-f", "-")
	if err != nil {
		return nil, log, fmt.Errorf("生成 PNG 失败 · %w", err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > maxPixels {
		return nil, log, errors.New("Ghostscript 返回的 PNG 无效或过大")
	}
	return out, log, nil
}
