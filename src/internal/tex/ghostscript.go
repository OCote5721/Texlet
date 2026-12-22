package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Use the console executable on Windows. Finder may omit Homebrew from PATH.
func FindGhostscript(configured string) (string, error) {
	if configured != "" {
		if !filepath.IsAbs(configured) {
			return "", errors.New("请选择 Ghostscript 可执行文件的完整路径")
		}
		p, err := exec.LookPath(configured)
		if err != nil {
			return "", fmt.Errorf("指定的 Ghostscript 不可用，请重新选择路径 · %w", err)
		}
		return p, nil
	}
	names := []string{"gs"}
	switch runtime.GOOS {
	case "darwin":
		names = append(names, "/opt/homebrew/bin/gs", "/usr/local/bin/gs")
	case "windows":
		names = []string{"gswin64c.exe", "gswin32c.exe"}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil && filepath.IsAbs(p) {
			return p, nil
		}
	}
	return "", errors.New("未找到 Ghostscript，请安装或指定其命令行程序的完整路径")
}

// inkBox is expressed in PDF points relative to the original lower left.
type inkBox struct{ left, bottom, right, top float64 }

func parseInk(log string) (inkBox, error) {
	var box inkBox
	found := false
	for line := range strings.Lines(log) {
		coords, ok := strings.CutPrefix(strings.TrimSpace(line), "%%HiResBoundingBox:")
		if !ok {
			continue
		}
		if found {
			return inkBox{}, errors.New("Ghostscript 检测到多页输出")
		}
		found = true
		fields := strings.Fields(coords)
		if len(fields) != 4 {
			return inkBox{}, errors.New("Ghostscript 边界字段不完整")
		}
		var values [4]float64
		for i, s := range fields {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return inkBox{}, errors.New("Ghostscript 返回了无效坐标")
			}
			values[i] = v
		}
		box = inkBox{values[0], values[1], values[2], values[3]}
	}
	if !found {
		return inkBox{}, errors.New("Ghostscript 未报告精确边界")
	}
	if box.right <= box.left || box.top <= box.bottom {
		return inkBox{}, errors.New("未检测到有效笔画，请检查公式内容")
	}
	// A measured edge on the paper boundary may already be clipped.
	const tolerance = 0.04
	if box.left <= tolerance || box.bottom <= tolerance || box.right >= paperWidthBP-tolerance || box.top >= paperHeightBP-tolerance {
		return inkBox{}, errors.New("公式触及纸张边缘，请分行或检查导言区的页面设置")
	}
	return box, nil
}

func measureInk(ctx context.Context, path string, pdf []byte) (inkBox, string, error) {
	log, err := runGS(ctx, path, pdf, nil, "-sDEVICE=bbox", "-c", "<< /WhiteIsOpaque true >> setpagedevice", "-f", "-")
	if err != nil {
		return inkBox{}, log, fmt.Errorf("Ghostscript 测量失败 · %w", err)
	}
	box, err := parseInk(log)
	return box, log, err
}

func runGS(ctx context.Context, path string, pdf []byte, stdout io.Writer, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "texlet-gs-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	// Only the locally typeset PDF goes through this command, never an imported image.
	base := []string{"-q", "-dBATCH", "-dNOPAUSE", "-dSAFER", "-dNOPLATFONTS"}
	cmd := exec.CommandContext(ctx, path, append(base, args...)...)
	cmd.Stdout = stdout
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GS_OPTIONS=", "TMPDIR="+dir, "TEMP="+dir, "TMP="+dir)
	cmd.Stdin = bytes.NewReader(pdf)
	cmd.WaitDelay = time.Second
	configureCancellation(cmd)
	var output trace
	cmd.Stderr = &output
	err = cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return string(output), err
}
