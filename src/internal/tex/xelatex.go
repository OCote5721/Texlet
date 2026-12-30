package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Page is unscaled and uncropped. BaselineBP is measured from the bottom of
// the original page. Align and Text deliberately have no single baseline.
type Page struct {
	PDF        []byte
	BaseSizePT float64
	BaselineBP *float64
}

// FindXeLaTeX only accepts an explicit absolute path or a local installation.
// Keep the xelatex symlink name: resolving it changes the selected TeX format.
func FindXeLaTeX(configured string) (string, error) {
	if configured != "" {
		if !filepath.IsAbs(configured) {
			return "", errors.New("请选择 XeLaTeX 可执行文件的完整路径")
		}
		p, err := exec.LookPath(configured)
		if err != nil {
			return "", fmt.Errorf("指定的 XeLaTeX 不可用，请重新选择路径 · %w", err)
		}
		return p, nil
	}
	if p, err := exec.LookPath("xelatex"); err == nil && filepath.IsAbs(p) {
		return p, nil
	}
	if runtime.GOOS == "darwin" {
		if p, err := exec.LookPath("/Library/TeX/texbin/xelatex"); err == nil {
			return p, nil
		}
	}
	return "", errors.New("未找到 XeLaTeX，请安装 TeX 发行版或指定 xelatex 的完整路径")
}

const maxLog = 128 << 10
const maxPDF = 32 << 20

// Keep the end of the trace, including the first fatal error or page summary.
type trace []byte

func (b *trace) Write(p []byte) (int, error) {
	n := len(p)
	if n >= maxLog {
		*b = append((*b)[:0], p[n-maxLog:]...)
	} else {
		if drop := len(*b) + n - maxLog; drop > 0 {
			*b = (*b)[drop:]
		}
		*b = append(*b, p...)
	}
	return n, nil
}

type XeLaTeX struct {
	Path string // Optional trusted preference, never read from an imported image.
}

// Typeset runs one XeLaTeX pass. A failed run returns its trace but no PDF.
func (x XeLaTeX) Typeset(ctx context.Context, s Source) (Page, string, error) {
	if err := ctx.Err(); err != nil {
		return Page{}, "", err
	}
	doc, err := prepare(s)
	if err != nil {
		return Page{}, "", err
	}
	path, err := FindXeLaTeX(x.Path)
	if err != nil {
		return Page{}, "", err
	}
	dir, err := os.MkdirTemp("", "texlet-")
	if err != nil {
		return Page{}, "", err
	}
	defer os.RemoveAll(dir)
	if err = os.WriteFile(filepath.Join(dir, "formula.tex"), []byte(doc.text), 0600); err != nil {
		return Page{}, "", err
	}

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	args := []string{"-no-shell-escape", "-no-parse-first-line",
		"-interaction=nonstopmode", "-file-line-error", "-halt-on-error", "formula.tex"}
	if runtime.GOOS == "darwin" {
		args = append([]string{"-no-pdf"}, args...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	if runtime.GOOS != "darwin" {
		// GUI launches may lack the TeX bin directory needed by xdvipdfmx.
		dirs := []string{filepath.Dir(path)}
		for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
			if filepath.IsAbs(dir) {
				dirs = append(dirs, dir)
			}
		}
		cmd.Env = append(cmd.Environ(), "PATH="+strings.Join(dirs, string(os.PathListSeparator)),
			"openin_any=p", "openout_any=p", "TEXMFOUTPUT="+dir)
	}
	var output trace
	cmd.Stdout, cmd.Stderr = &output, &output
	err = runWorker(ctx, cmd)
	log := string(output)
	if ctx.Err() != nil {
		return Page{}, log, ctx.Err()
	}
	if err != nil {
		if strings.Contains(log, "sandbox-exec:") {
			return Page{}, log, fmt.Errorf("无法启动隔离编译，请检查 macOS 版本和 TeX 安装路径 · %w", err)
		}
		if message := doc.diagnostic(log); message != nil {
			return Page{}, log, message
		}
		return Page{}, log, fmt.Errorf("XeLaTeX 排版失败，详见日志 · %w", err)
	}
	baseline, err := measure(log, s.Mode)
	if err != nil {
		return Page{}, log, err
	}
	size, err := documentSize(log)
	if err != nil {
		return Page{}, log, err
	}
	if runtime.GOOS == "darwin" {
		// Keep the driver out of TeX's process tree and share the same deadline.
		driver := exec.CommandContext(ctx, filepath.Join(filepath.Dir(path), "xdvipdfmx"), "-q", "-o", "formula.pdf", "formula.xdv")
		driver.Dir, driver.Stdout, driver.Stderr = dir, &output, &output
		err = runWorker(ctx, driver)
		log = string(output)
		if ctx.Err() != nil {
			return Page{}, log, ctx.Err()
		}
		if err != nil {
			return Page{}, log, fmt.Errorf("xdvipdfmx 生成 PDF 失败，请检查 TeX 安装与隔离日志 · %w", err)
		}
	}
	data, err := readPDF(filepath.Join(dir, "formula.pdf"))
	if err != nil {
		return Page{}, log, err
	}
	return Page{PDF: data, BaseSizePT: size, BaselineBP: baseline}, log, nil
}

// Query the effective LaTeX size, including custom classes and e.g. 10.95pt
// for article's 11pt option, rather than guessing it from the preamble.
var sizeMarker = regexp.MustCompile(`(?m)^TEXLET-SIZE=([0-9]+(?:\.[0-9]+)?)\s*$`)

func documentSize(log string) (float64, error) {
	if match := sizeMarker.FindStringSubmatch(log); match != nil {
		if size, err := strconv.ParseFloat(match[1], 64); err == nil && size > 0 {
			return size, nil
		}
	}
	return 0, errors.New("无法读取导言区生效的字号")
}

var pageSummary = regexp.MustCompile(`(?m)^Output written on formula\.(?:pdf|xdv) \(1 page[),]`)
var endPosition = regexp.MustCompile(`TEXLET-POS=(-?\d+),(-?\d+)`)

func measure(log, mode string) (*float64, error) {
	if !pageSummary.MatchString(log) {
		return nil, errors.New("未生成单页 PDF，请检查空白内容或分页")
	}
	if mode != "Display" && mode != "Inline" {
		return nil, nil
	}
	m := endPosition.FindStringSubmatch(log)
	if m == nil {
		return nil, errors.New("未能测量公式基线")
	}
	x, e1 := strconv.ParseInt(m[1], 10, 32)
	y, e2 := strconv.ParseInt(m[2], 10, 32)
	const spToBP = 72.0 / 72.27 / 65536
	if e1 != nil || e2 != nil || x < 0 || float64(x)*spToBP >= paperWidthBP {
		return nil, errors.New("无法在当前纸宽内容纳整行公式，请分行排版")
	}
	baseline := float64(y) * spToBP
	return &baseline, nil
}

func readPDF(path string) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > maxPDF {
		return nil, errors.New("PDF 输出类型或大小异常")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxPDF+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxPDF || !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, errors.New("PDF 输出无效")
	}
	return data, nil
}
