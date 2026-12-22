package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func TestInkBox(t *testing.T) {
	const prefix = "%%HiResBoundingBox: "
	box, err := parseInk("%%BoundingBox: 12 23 56 78\r\n" + prefix + "12.1 23 56 77.95\r\n")
	if err != nil || box != (inkBox{12.1, 23, 56, 77.95}) {
		t.Fatal(box, err)
	}
	for _, line := range []string{"", "1 2 3", "1 2 3 4 5", "a 2 3 4", "NaN 2 3 4", "1 2 +Inf 4", "0 0 0 0", "2 2 1 3", "0 1 2 3", "1 1 2400 40", "1 1 5 792", "1 2 3 4\n" + prefix + "5 6 7 8"} {
		if _, err := parseInk(prefix + line); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
	if _, err := parseInk("%%BoundingBox: 1 2 3 4"); err == nil {
		t.Error("missing precise coordinates")
	}
}

func TestCompilerErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c := Compiler{GhostscriptPath: filepath.Join(t.TempDir(), "missing")}
	if _, _, err := c.Compile(ctx, Source{}, 20); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, size := range []float64{0, 513, math.NaN(), math.Inf(1)} {
		if _, _, err := c.Compile(t.Context(), Source{}, size); err == nil || !strings.Contains(err.Error(), "字号") {
			t.Error(size, err)
		}
	}
	if _, _, err := c.Compile(t.Context(), Source{}, 20); err == nil || !strings.Contains(err.Error(), "Ghostscript") {
		t.Fatal(err)
	}
	if _, err := FindGhostscript("./gs"); err == nil {
		t.Error("accepted relative path")
	}
	if _, err := documentSize("TEXLET-SIZE=0\n"); err == nil {
		t.Error("invalid base size")
	}
}

// Construct a one-page vector PDF without TeX or a checked-in binary fixture.
func samplePDF(contents, extra string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n")
	stream := "10 20 30 40 re f\n"
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Count 1 /Kids [3 0 R] /MediaBox [0 0 2400 792] >>",
		"<< /Type /Page /Parent 2 0 R /Resources << >> /Contents " + contents + " " + extra + " >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream),
	}
	offsets := []int{}
	for i, obj := range objects {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	start := buf.Len()
	buf.WriteString("xref\n0 5\n0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", start)
	return buf.Bytes()
}

func TestCrop(t *testing.T) {
	ctx := t.Context()
	box := inkBox{10, 20, 40, 60}
	for _, contents := range []string{"4 0 R", "[4 0 R]"} {
		y := 22.0
		page := Page{samplePDF(contents, ""), 12, &y}
		original := bytes.Clone(page.PDF)
		out, err := crop(ctx, page, box, 18)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(original, page.PDF) || out.WidthBP != 46 || out.HeightBP != 61 || out.BaselineBP == nil || *out.BaselineBP != 3.5 {
			t.Fatal("invalid crop or modified input")
		}
		cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
		if err != nil {
			t.Fatal(err)
		}
		pdf, err := api.ReadContext(ctx, bytes.NewReader(out.PDF), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err = api.ValidateContext(ctx, pdf); err != nil {
			t.Fatal(err)
		}
		p, _, a, err := pdf.PageDict(ctx, 1, false)
		if err != nil {
			t.Fatal(err)
		}
		if a.MediaBox.Width() != 46 || a.MediaBox.Height() != 61 || a.CropBox == nil || *a.MediaBox != *a.CropBox {
			t.Fatalf("page boxes %+v", a)
		}
		b, err := pdf.PageContent(p, 1)
		if err != nil {
			t.Fatal(err)
		}
		var sx, sy, tx, ty float64
		if _, err = fmt.Sscanf(string(b), "q %f 0 0 %f %f %f cm", &sx, &sy, &tx, &ty); err != nil ||
			sx != 1.5 || sy != 1.5 || tx != -14.5 || ty != -29.5 ||
			!strings.Contains(string(b), "10 20 30 40 re f") || !strings.HasSuffix(strings.TrimSpace(string(b)), "Q") {
			t.Fatalf("operators %s, %v", b, err)
		}
	}
	for _, extra := range []string{"/Rotate 90", "/MediaBox [0 0 612 792]", "/CropBox [10 10 100 100]"} {
		if _, err := crop(ctx, Page{samplePDF("4 0 R", extra), 10, nil}, box, 20); err == nil {
			t.Error("unexpected geometry", extra)
		}
	}
}

func TestCompileLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("set TEXLET_TEST_COMPILE=1 for XeLaTeX and Ghostscript")
	}
	if runtime.GOOS == "darwin" {
		t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")
	}
	compiler := Compiler{}
	src := Source{preamble, "E=mc^2", "Display", "#000000"}
	run := func(s Source, size float64) Artifact {
		t.Helper()
		a, log, err := compiler.Compile(t.Context(), s, size)
		if err != nil {
			t.Fatalf("%v\n%s", err, log)
		}
		if a.Source != s || a.SizePT != size || !bytes.HasPrefix(a.PDF, []byte("%PDF-")) || a.WidthBP <= 1 || a.HeightBP <= 1 {
			t.Fatalf("invalid output %g × %g", a.WidthBP, a.HeightBP)
		}
		return a
	}
	normal := run(src, 20)
	a4 := src
	a4.Preamble = strings.Replace(preamble, "10pt", "10pt,a4paper", 1)
	other := run(a4, 20)
	if normal.BaselineBP == nil || other.BaselineBP == nil || math.Abs(*normal.BaselineBP-*other.BaselineBP) > 0.1 {
		t.Fatal("document paper size shifted the cropped baseline")
	}
	src.Color = "#ffffff"
	white := run(src, 10)
	if normal.BaselineBP == nil || white.BaselineBP == nil || math.Abs((normal.WidthBP-1)-2*(white.WidthBP-1)) > 0.1 ||
		math.Abs((*normal.BaselineBP-.5)-2*(*white.BaselineBP-.5)) > 0.1 {
		t.Fatal("scaled size or baseline")
	}
	for _, mode := range []string{"Align", "Text"} {
		src.Mode = mode
		src.Body = map[string]string{"Align": `a&=b\\c&=d`, "Text": "test"}[mode]
		if run(src, 16.5).BaselineBP != nil {
			t.Error(mode, "unexpected baseline")
		}
	}
	src.Mode = "Inline"
	src.Body = "x_2"
	src.Preamble = strings.Replace(preamble, "10pt", "12pt", 1)
	pg, _, err := compiler.XeLaTeX.Typeset(t.Context(), src)
	if err != nil || pg.BaseSizePT != 12 {
		t.Fatalf("base size %v, err %v", pg.BaseSizePT, err)
	}
	if run(src, 24).BaselineBP == nil {
		t.Error("missing baseline")
	}
	// Verify that two windows can share one compiler without sharing state.
	first := Source{preamble, "x", "Display", ""}
	second := Source{preamble, "x", "Text", ""}
	done := make(chan error, 2)
	for _, input := range []Source{first, second} {
		go func() {
			out, _, err := compiler.Compile(t.Context(), input, 20)
			if err == nil && (out.Source != input || (out.BaselineBP != nil) != (input.Mode == "Display")) {
				err = errors.New("mixed up concurrent results")
			}
			done <- err
		}()
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}

	src.Body = `\phantom{x}`
	if a, _, err := compiler.Compile(t.Context(), src, 20); err == nil || len(a.PDF) > 0 {
		t.Error("accepted blank formula")
	}
	path, err := FindGhostscript("")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Nanosecond)
	defer cancel()
	if _, _, err = measureInk(ctx, path, normal.PDF); !errors.Is(err, context.DeadlineExceeded) {
		t.Error(err)
	}
}
