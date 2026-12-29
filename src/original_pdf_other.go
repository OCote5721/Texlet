//go:build !darwin

package main

import (
	"bytes"
	"context"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// Optional Poppler on non-Apple systems. No shell, file arguments, or engine
// settings come from the document. Missing support falls back to source only.
func renderImportedPDF(ctx context.Context, data []byte, width, height int) []byte {
	path, err := exec.LookPath("pdftocairo")
	if err != nil || !filepath.IsAbs(path) {
		return nil
	}
	dir, err := os.MkdirTemp("", "texlet-preview-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-png", "-singlefile", "-transp", "-cropbox", "-scale-to-x", strconv.Itoa(width), "-scale-to-y", strconv.Itoa(height), "-", "-")
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(data)
	cmd.WaitDelay = time.Second
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(out, (20<<20)+1))
	if err != nil || len(b) > 20<<20 {
		cancel()
	}
	if cmd.Wait() != nil || ctx.Err() != nil {
		return nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width*cfg.Height > 4300000 || cfg.Width > 8192 || cfg.Height > 8192 {
		return nil
	}
	return b
}
