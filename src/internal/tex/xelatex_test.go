package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const preamble = `\documentclass[10pt]{article}
\usepackage{amsmath}
\usepackage{amssymb}
\usepackage{xcolor}`

func TestSourceMapping(t *testing.T) {
	for _, mode := range []string{"Display", "Inline", "Align", "Text"} {
		d, err := prepare(Source{"first\r\nsecond", "\r\nx\r\ny% note\n", mode, "#ff8000"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(d.text, `\color[rgb]{1.00000,0.50196,0.00000}`) || strings.Contains(d.text, "\r") {
			t.Fatal(d.text)
		}
		for n, want := range map[int]Diagnostic{
			2:               {"导言区", 2, "error"},
			d.bodyStart - 1: {"生成文档", d.bodyStart - 1, "error"},
			d.bodyStart + 2: {"正文", 3, "error"},
			d.bodyEnd + 1:   {"生成文档", d.bodyEnd + 1, "error"},
		} {
			got := d.diagnostic(fmt.Sprintf("package.sty:1: unrelated\n./formula.tex:%d: error\r\n", n))
			if got == nil || *got != want {
				t.Errorf("%s line %d: %v, want %v", mode, n, got, want)
			}
		}
		if d.diagnostic("other.tex:3: external") != nil {
			t.Error("mapped external error")
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, s := range []Source{{Body: "  ", Mode: "Text"}, {Mode: "Auto", Body: "x"}, {Mode: "Inline", Body: "x", Color: "#zzz000"}} {
		if _, err := prepare(s); err == nil {
			t.Errorf("accepted %+v", s)
		}
	}
	for _, p := range []string{"xelatex", filepath.Join(t.TempDir(), "missing")} {
		if _, err := FindXeLaTeX(p); err == nil {
			t.Errorf("accepted %s", p)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := (XeLaTeX{}).Typeset(ctx, Source{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestLimits(t *testing.T) {
	var log trace
	log.Write(bytes.Repeat([]byte("a"), maxLog+10))
	log.Write([]byte("end"))
	if len(log) != maxLog || !bytes.HasSuffix(log, []byte("end")) {
		t.Fatal(len(log))
	}
	path := filepath.Join(t.TempDir(), "formula.pdf")
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readPDF(path); err == nil {
		t.Fatal("accepted invalid PDF")
	}
	if _, err := measure("Output written on formula.pdf (2 pages).", "Text"); err == nil {
		t.Fatal("accepted multiple pages")
	}
}

func TestXeLaTeX(t *testing.T) {
	if os.Getenv("TEXLET_TEST_XELATEX") != "1" {
		t.Skip("set TEXLET_TEST_XELATEX=1 to run local TeX integration tests")
	}
	if runtime.GOOS == "darwin" {
		t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")
	}
	path, err := FindXeLaTeX("")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(path)
	engine := XeLaTeX{Path: path}
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("TMP", root)
	t.Setenv("TEMP", root)
	cases := []struct {
		name  string
		input Source
		want  string
	}{
		{"display", Source{preamble, "\nE=mc^2 % end\n", "Display", "#000000"}, ""},
		{"inline", Source{preamble, `f_j(x)=x_i^2+y_j`, "Inline", "#ffffff"}, ""},
		{"align", Source{preamble, `a&=b+c\\ d+e&=f_j`, "Align", "#0055ff"}, ""},
		{"text", Source{preamble, "Energy $E=mc^2$.", "Text", ""}, ""},
		{"macro", Source{preamble + "\n" + `\newcommand{\norm}[1]{\left\lVert#1\right\rVert}`, `\norm{x}_2`, "Display", ""}, ""},
		{"long", Source{preamble, strings.Repeat("x_{31}+", 32) + "Z", "Display", ""}, ""},
		{"overflow", Source{preamble, strings.Repeat("x_{31}+", 120) + "Z", "Display", ""}, "纸宽"},
		{"pages", Source{preamble, `first\newpage second`, "Text", ""}, "单页"},
		{"preamble-error", Source{preamble + "\n\\missingPreamble", "x", "Display", ""}, "导言区 第 5 行"},
		{"body-error", Source{preamble, "x+\n\\missingBody", "Display", ""}, "正文 第 2 行"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, log, err := engine.Typeset(t.Context(), tc.input)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) || len(page.PDF) != 0 {
					t.Fatalf("want %q, got %v\n%s", tc.want, err, log)
				}
				return
			}
			if err != nil || len(page.PDF) == 0 {
				t.Fatalf("%v\n%s", err, log)
			}
			single := tc.input.Mode == "Display" || tc.input.Mode == "Inline"
			if single != (page.BaselineBP != nil) || (single && *page.BaselineBP <= 0) {
				t.Fatal("incorrect baseline")
			}
		})
	}
	t.Run("concurrent-timeout", func(t *testing.T) {
		// Cancel one window's job while a different document is typesetting.
		ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, _, err := engine.Typeset(ctx, Source{preamble, `\loop\iftrue\repeat`, "Text", ""})
			done <- err
		}()
		page, _, err := engine.Typeset(t.Context(), Source{preamble, "x^2", "Display", ""})
		if e := <-done; !errors.Is(e, context.DeadlineExceeded) {
			t.Errorf("expected deadline, got %v", e)
		}
		if err != nil || len(page.PDF) == 0 {
			t.Fatalf("unrelated job failed: %v", err)
		}
	})
	if files, err := os.ReadDir(root); err != nil || len(files) > 0 {
		t.Fatalf("temporary files %v, %v", files, err)
	}
}
