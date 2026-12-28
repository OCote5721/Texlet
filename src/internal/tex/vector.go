package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// Both converters receive only the immutable, locally typeset page. No external
// process is ever used to inspect an imported SVG or PostScript document.
func (c Compiler) ExportVector(ctx context.Context, a Artifact, opts PDFOptions, format string) ([]byte, error) {
	opts.Outlined = format == "svg"
	pdf, err := c.ExportPDF(ctx, a, opts)
	if err != nil {
		return nil, err
	}
	if format == "svg" {
		return svgFromPDF(ctx, pdf)
	}
	if format != "eps" {
		return nil, errors.New("不支持的矢量格式")
	}
	gs, err := FindGhostscript(c.GhostscriptPath)
	if err != nil {
		return nil, err
	}
	var out pdfBuffer
	_, err = runGS(ctx, gs, pdf, &out, "-sDEVICE=eps2write", "-dNoOutputFonts=true", "-dAutoRotatePages=/None", "-sstdout=%stderr", "-sOutputFile=%stdout", "-f", "-")
	if err != nil {
		return nil, fmt.Errorf("EPS 转换失败 · %w", err)
	}
	// eps2write reports the ink bounds. Keep the full physical sheet including
	// transparent margins, without rewriting anything in the PostScript program.
	header, body, ok := bytes.Cut(out, []byte("%%EndComments"))
	if !ok || !bytes.HasPrefix(header, []byte("%!PS-Adobe-")) || !bytes.Contains(header, []byte("EPSF-")) {
		return nil, errors.New("EPS 文件头无效")
	}
	scale := float64(opts.Scale) / 100
	w, h := a.WidthBP*scale+opts.Margins.Left+opts.Margins.Right, a.HeightBP*scale+opts.Margins.Top+opts.Margins.Bottom
	var result bytes.Buffer
	for line := range bytes.Lines(header) {
		switch {
		case bytes.HasPrefix(line, []byte("%%BoundingBox:")):
			fmt.Fprintf(&result, "%%%%BoundingBox: 0 0 %.0f %.0f\n", math.Ceil(w), math.Ceil(h))
		case bytes.HasPrefix(line, []byte("%%HiResBoundingBox:")):
			fmt.Fprintf(&result, "%%%%HiResBoundingBox: 0 0 %.5f %.5f\n", w, h)
		default:
			result.Write(line)
		}
	}
	result.WriteString("%%EndComments")
	result.Write(body)
	if result.Len() > maxPDF {
		return nil, errors.New("EPS 超过大小限制")
	}
	return result.Bytes(), nil
}

func svgFromPDF(ctx context.Context, pdf []byte) ([]byte, error) {
	paths := []string{"pdftocairo"}
	if runtime.GOOS == "darwin" {
		paths = append(paths, "/opt/homebrew/bin/pdftocairo", "/usr/local/bin/pdftocairo")
	}
	var path string
	for _, name := range paths {
		if p, err := exec.LookPath(name); err == nil && filepath.IsAbs(p) {
			path = p
			break
		}
	}
	if path == "" {
		return nil, errors.New("导出 SVG 需要 pdftocairo，请安装 Poppler 并将命令加入 PATH")
	}
	dir, err := os.MkdirTemp("", "texlet-svg-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-svg", "-", "-")
	var out pdfBuffer
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(pdf)
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	configureCancellation(cmd)
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("SVG 转换失败，请检查 Poppler · %w", err)
	}
	if !bytes.Contains(out, []byte("<svg ")) || !bytes.HasSuffix(bytes.TrimSpace(out), []byte("</svg>")) {
		return nil, errors.New("SVG 转换结果不完整")
	}
	return out, nil
}
