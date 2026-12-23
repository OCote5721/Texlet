package tex

import (
	"context"
	"errors"
	"fmt"
	"math"
)

// Margins are extra PDF points on the final sheet, after scaling the ink.
type Margins struct {
	Top    float64 `json:"top"`
	Right  float64 `json:"right"`
	Bottom float64 `json:"bottom"`
	Left   float64 `json:"left"`
}

func (m Margins) Valid() bool {
	for _, v := range []float64{m.Top, m.Right, m.Bottom, m.Left} {
		if v < 0 || v > 144 || math.Mod(v, .5) != 0 {
			return false
		}
	}
	return true
}

type PDFOptions struct {
	Margins         Margins
	Outlined        bool
	Scale           int // Percent of the physical page, independent of preview zoom.
	WhiteBackground bool
}

// PreservesPage reports whether an export can also serve as the preview.
func (opts PDFOptions) PreservesPage() bool {
	return opts.Scale == 100 && !opts.WhiteBackground && opts.Margins == (Margins{})
}

type pdfBuffer []byte

func (b *pdfBuffer) Write(p []byte) (int, error) {
	if len(p) > maxPDF-len(*b) {
		return 0, errors.New("转曲后的 PDF 超过大小限制")
	}
	*b = append(*b, p...)
	return len(p), nil
}

// ExportPDF derives a PDF exclusively from a locally compiled, immutable page.
// The caller can embed the editable snapshot after all graphics transformations.
func (c Compiler) ExportPDF(ctx context.Context, a Artifact, opts PDFOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(a.PDF) == 0 {
		return nil, errors.New("请先编译公式")
	}
	if opts.Scale < 1 || opts.Scale > 1000 {
		return nil, errors.New("导出比例应为 1% 到 1000%")
	}
	m := opts.Margins
	if !m.Valid() {
		return nil, errors.New("导出留白应为 0 到 144 pt，步长为 0.5 pt")
	}
	scale := float64(opts.Scale) / 100
	tr := transform{scale: scale, tx: m.Left, ty: m.Bottom,
		width: a.WidthBP*scale + m.Left + m.Right, height: a.HeightBP*scale + m.Top + m.Bottom}
	if !(tr.width > 0 && tr.height > 0 && tr.width <= 14400 && tr.height <= 14400) {
		return nil, errors.New("导出页面尺寸无效或过大，请减小导出比例")
	}
	data := a.PDF
	if !opts.PreservesPage() {
		pdf, p, _, err := readPage(ctx, a.PDF)
		if err != nil {
			return nil, err
		}
		data, err = writePage(ctx, pdf, p, tr, opts.WhiteBackground)
		if err != nil {
			return nil, err
		}
	}
	if !opts.Outlined {
		return data, nil
	}

	path, err := FindGhostscript(c.GhostscriptPath)
	if err != nil {
		return nil, err
	}
	var out pdfBuffer
	_, err = runGS(ctx, path, data, &out, "-sDEVICE=pdfwrite", "-dNoOutputFonts=true", "-dAutoRotatePages=/None",
		"-sstdout=%stderr", "-sOutputFile=%stdout", "-f", "-")
	if err != nil {
		return nil, fmt.Errorf("轮廓字体转换失败，可在设置中改用普通 PDF · %w", err)
	}
	pdf, _, attrs, err := readPage(ctx, out)
	if err != nil {
		return nil, fmt.Errorf("无法验证轮廓 PDF · %w", err)
	}
	// pdfwrite rounds the page box to hundredths of a point.
	if attrs.Rotate != 0 || attrs.MediaBox == nil || math.Abs(attrs.MediaBox.Width()-tr.width) > .01 || math.Abs(attrs.MediaBox.Height()-tr.height) > .01 {
		return nil, errors.New("转曲后页面尺寸异常，请调整导出比例或改用普通 PDF")
	}
	if f := attrs.Resources["Font"]; f != nil {
		fonts, err := pdf.DereferenceDict(f)
		if err != nil || len(fonts) > 0 {
			return nil, errors.New("页面仍包含字体，无法导出轮廓 PDF")
		}
	}
	return out, nil
}
