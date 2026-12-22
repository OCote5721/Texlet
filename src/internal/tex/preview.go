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

type previewBuffer []byte

func (b *previewBuffer) Write(p []byte) (int, error) {
	if len(p) > (20<<20)-len(*b) {
		return 0, errors.New("预览图过大，请缩小字号")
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
	var out previewBuffer
	log, err := runGS(ctx, path, a.PDF, &out, "-sDEVICE=pngalpha", "-dFirstPage=1", "-dLastPage=1",
		fmt.Sprintf("-r%d", dpi), "-sstdout=%stderr", "-sOutputFile=%stdout", "-f", "-")
	if err != nil {
		return nil, log, fmt.Errorf("生成预览失败 · %w", err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 4300000 {
		return nil, log, errors.New("Ghostscript 返回的预览图无效或过大")
	}
	return out, log, nil
}
