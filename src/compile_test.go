package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/latexit"
)

func editorForTest(t *testing.T, s *DesktopService) (context.Context, *application.WebviewWindow) {
	w := new(application.WebviewWindow)
	s.jobs.open(w)
	t.Cleanup(func() { s.jobs.close(w) })
	return context.WithValue(t.Context(), application.WindowKey, w), w
}

func TestCompileSession(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	s.prefs.GhostscriptPath = filepath.Join(t.TempDir(), "missing")
	ctx, w := editorForTest(t, s)
	req := CompileRequest{Revision: 4, Size: 20, Mode: "Display", Preamble: defaultPreamble, Body: "x"}
	if got := s.Compile(t.Context(), req); got.Message == "" {
		t.Fatal("accepted a windowless request")
	}
	if got := s.Compile(ctx, req); got.Revision != 4 || !strings.Contains(got.Message, "Ghostscript") {
		t.Fatal(got)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if !s.Compile(cancelled, req).Cancelled {
		t.Fatal("did not discard cancelled job")
	}
	s.jobs.close(w)
	if got := s.Compile(ctx, req); !strings.Contains(got.Message, "关闭") {
		t.Fatal(got)
	}
	s.jobs.shutdown()
}

func TestToolSettings(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"defaultPreamble":"","theme":"dark"}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.Preambles[0].Source != "" || v.XeLaTeXPath != "" || v.GhostscriptPath != "" || v.Theme != "dark" {
		t.Fatal(v, err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s := &DesktopService{}
	for _, tool := range []string{"xelatexPath", "ghostscriptPath"} {
		if s.CheckTool(tool, exe).Path == "" || s.CheckTool(tool, "./missing").Error == "" {
			t.Fatal(tool)
		}
	}
	v.XeLaTeXPath, v.GhostscriptPath = exe, filepath.Join(dir, "工具", "gs")
	if err := writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal(got, err)
	}
}

func TestDesktopCompileLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires local XeLaTeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	ctx2, w2 := editorForTest(t, s)
	req := CompileRequest{Revision: 1, Preamble: defaultPreamble, Body: "E=mc^2", Mode: "Display", Color: "#000000", Size: 20}
	check := func(r CompileResult, white bool) {
		t.Helper()
		if r.Message != "" || r.Width <= 0 || r.Height <= 0 || r.Cancelled {
			t.Fatalf("%s\n%s", r.Message, r.Log)
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(r.Image, "data:image/png;base64,"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var transparent, ink bool
		bounds := img.Bounds()
		for y := 0; y < bounds.Dy(); y++ {
			for x := 0; x < bounds.Dx(); x++ {
				r, g, b, a := img.At(x, y).RGBA()
				transparent = transparent || a == 0
				ink = ink || a > 0xefff && ((white && r+g+b > 0x2c000) || (!white && r+g+b < 1000))
			}
		}
		if !ink || !transparent {
			t.Fatalf("preview %v ink=%t transparent=%t", bounds, ink, transparent)
		}
	}
	s.prefs.XeLaTeXPath = filepath.Join(t.TempDir(), "missing")
	if r := s.Compile(ctx, req); !strings.Contains(r.Message, "XeLaTeX") || r.Image != "" {
		t.Fatal(r.Message)
	}
	s.prefs.XeLaTeXPath = ""
	result := s.Compile(ctx, req)
	check(result, false)
	initial, err := s.previewData(ctx, result.ResultID)
	if err != nil || result.ResultID == 0 || !bytes.Equal(initial, s.jobs.sessions[w].output.data) || bytes.Equal(initial, s.jobs.sessions[w].latest.PDF) {
		t.Fatal("expected a prepared outlined PDF", err)
	}
	assertSnapshot := func(pdf []byte) {
		t.Helper()
		f, e := latexit.Read(ctx, pdf)
		if e != nil || f.Body != req.Body || f.Preamble != req.Preamble || f.Color != req.Color || f.Size != req.Size || f.Mode != req.Mode {
			t.Fatal("wrong embedded snapshot", f, e)
		}
	}
	assertSnapshot(initial)
	s.prefs.EmbedSource = false
	without, err := s.previewData(ctx, result.ResultID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = latexit.Read(ctx, without); !errors.Is(err, latexit.ErrMissing) {
		t.Fatal("source remained in cache", err)
	}
	s.prefs.EmbedSource = true
	enabled, err := s.previewData(ctx, result.ResultID)
	if err != nil {
		t.Fatal(err)
	}
	assertSnapshot(enabled)
	// When a padded export is prepared during compile, preview dimensions
	// and pixels must still describe the original unpadded page.
	s.prefs.Margins.Left = 40
	paddedPreview := s.Compile(ctx2, req)
	check(paddedPreview, false)
	if paddedPreview.Width != result.Width || paddedPreview.Height != result.Height {
		t.Fatal("export margins changed preview bounds")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(paddedPreview.Image, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || math.Abs(float64(cfg.Width)-result.Width*8) > 1 {
		t.Fatal("padded preview image", cfg, err)
	}
	s.prefs.Margins.Left = 0
	second := req
	second.Color = "#ffffff"
	second.Body = `\begin{pmatrix}1&2\\3&4\end{pmatrix}`
	check(s.Compile(ctx2, second), true)
	bad := req
	bad.Revision++
	bad.Body = "x+\n\\badcommand"
	if got := s.Compile(ctx, bad); got.Line != 2 || got.Section != "正文" || got.Log == "" || got.Image != "" {
		t.Fatal(got)
	}
	bad = req
	bad.Preamble += "\n\\badcommand"
	if got := s.Compile(ctx, bad); got.Line != 5 || got.Section != "导言区" {
		t.Fatal(got)
	}
	if s.jobs.sessions[w].latest.Source.Body != req.Body || s.jobs.sessions[w].revision != 1 || s.jobs.sessions[w2].latest.Source.Body != second.Body {
		t.Fatal("failed job replaced a previous result")
	}
	if !bytes.HasPrefix(s.jobs.sessions[w].latest.PDF, []byte("%PDF-")) {
		t.Fatal("missing vector PDF")
	}
	if got, err := s.previewData(ctx, result.ResultID); err != nil || !bytes.Equal(got, enabled) {
		t.Fatal("failed compile or another window changed the export", err)
	}
	s.prefs.ExportFormat = "pdf"
	plain, err := s.previewData(ctx, result.ResultID)
	if err != nil {
		t.Fatal(err)
	}
	assertSnapshot(plain)
	s.prefs.EmbedSource = false
	if got, err := s.previewData(ctx, result.ResultID); err != nil || !bytes.Equal(got, s.jobs.sessions[w].latest.PDF) {
		t.Fatal("did not switch to plain PDF", err)
	}
	s.prefs.EmbedSource = true
	s.prefs.ExportScale = 150
	s.prefs.IncludeBackground = true
	scaled, err := s.previewData(ctx, result.ResultID)
	if err != nil || bytes.Equal(scaled, s.jobs.sessions[w].latest.PDF) {
		t.Fatal("did not apply changed export settings", err)
	}
	assertSnapshot(scaled)
	if got, err := s.previewData(ctx, result.ResultID); err != nil || !bytes.Equal(got, scaled) {
		t.Fatal("did not reuse the scaled PDF", err)
	}

	s.prefs.Margins.Bottom = 3.5
	padded, err := s.previewData(ctx, result.ResultID)
	if err != nil || bytes.Equal(scaled, padded) {
		t.Fatal("did not invalidate export after margin change", err)
	}
	assertSnapshot(padded)
	before, err := latexit.Read(ctx, scaled)
	after, err2 := latexit.Read(ctx, padded)
	if err != nil || err2 != nil || math.Abs(after.Baseline-before.Baseline-3.5) > 1e-8 {
		t.Fatal("wrong baseline", before.Baseline, after.Baseline, err, err2)
	}

	// Cancel a real in-flight process without waiting for the XeLaTeX timeout.
	req.Body = `\loop\iftrue\repeat`
	for _, stop := range []func(){func() { s.CancelCompile(ctx) }, func() { s.jobs.close(w) }} {
		done := make(chan CompileResult, 1)
		go func() { done <- s.Compile(ctx, req) }()
		deadline := time.Now().Add(3 * time.Second)
		for {
			s.jobs.mu.Lock()
			started := s.jobs.sessions[w].cancel != nil
			s.jobs.mu.Unlock()
			if started {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("job did not start")
			}
			time.Sleep(time.Millisecond)
		}
		time.Sleep(50 * time.Millisecond)
		stop()
		select {
		case got := <-done:
			if !got.Cancelled || got.Image != "" {
				t.Fatal("late result accepted", got.Message)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("cancel timed out")
		}
	}
	if s.jobs.sessions[w2].latest.Source.Body != second.Body {
		t.Fatal("other window affected")
	}
}

// Opt in separately because the minimal TeX installation need not ship xeCJK.
func TestDesktopCJKLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_CJK") != "1" {
		t.Skip("requires xeCJK and FandolSong")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	ctx2, _ := editorForTest(t, s)
	ch := CompileRequest{Preamble: defaultPreamble + "\n" + `\usepackage{xeCJK}
\setCJKmainfont{FandolSong-Regular.otf}`, Mode: "Text", Body: "能量 $E=mc^2$", Size: 20}
	matrix := CompileRequest{Preamble: defaultPreamble, Mode: "Display", Body: `\begin{pmatrix}a&b\\c&d\end{pmatrix}`, Size: 20}
	done := make(chan CompileResult, 1)
	go func() { done <- s.Compile(ctx, ch) }()
	m := s.Compile(ctx2, matrix)
	c := <-done
	for _, r := range []CompileResult{m, c} {
		if r.Image == "" || r.Message != "" || strings.Contains(r.Log, "Missing character:") {
			t.Fatalf("%s\n%s", r.Message, r.Log)
		}
	}
	if s.jobs.sessions[w].latest.Source.Body != ch.Body || m.Image == c.Image {
		t.Fatal("mixed up outputs")
	}
}
