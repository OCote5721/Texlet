package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"texlet.local/app/internal/latexit"
	"texlet.local/app/internal/tex"
)

func TestSavePDF(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "公式")
	data := []byte("%PDF-test")
	if err := formats["pdf"].writeFile(name, data); err != nil {
		t.Fatal(err)
	}
	if err := formats["pdf"].writeFile(name, []byte("second")); err == nil {
		t.Fatal("overwrote an unconfirmed destination")
	}
	if got, err := os.ReadFile(name + ".pdf"); err != nil || !bytes.Equal(got, data) {
		t.Fatal(string(got), err)
	}
	if err := formats["pdf"].writeFile(name+".pdf", []byte("replacement")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name + ".pdf"); err != nil || string(got) != "replacement" {
		t.Fatal(string(got), err)
	}
	if err := formats["pdf"].writeFile(name+".txt", data); err == nil {
		t.Fatal("unexpected extension")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal("temporary files left behind")
	}
}

func TestPreviewIdentity(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	s.prefs.ExportFormat = "pdf"
	s.prefs.EmbedSource = false // Synthetic cache entries contain no TeX source.
	first, w := editorForTest(t, s)
	other, _ := editorForTest(t, s)
	session := s.jobs.sessions[w]
	session.latest.Artifact = tex.Artifact{PDF: []byte("first"), WidthBP: 40, HeightBP: 20}
	session.resultID = 1
	for range 2 {
		if got, err := s.previewData(first, 1); err != nil || string(got) != "first" {
			t.Fatal(got, err)
		}
	}
	if _, err := s.previewData(other, 1); !errors.Is(err, errNoPreview) {
		t.Fatal(err)
	}
	if _, err := s.previewData(first, 2); !errors.Is(err, errPreviewChanged) {
		t.Fatal(err)
	}
	s.prefs.ExportFormat = "unknown"
	if _, err := s.previewData(first, 1); err == nil {
		t.Fatal("accepted unknown format")
	}
	s.prefs.ExportFormat = "pdf-outlined"
	s.prefs.GhostscriptPath = filepath.Join(t.TempDir(), "missing")
	if _, err := s.previewData(first, 1); err == nil {
		t.Fatal("used plain PDF for missing outline engine")
	}
	s.prefs.ExportFormat = "pdf"
	s.prefs.ExportScale = 200
	if _, err := s.previewData(first, 1); err == nil {
		t.Fatal("used cached data after scale change")
	}
	s.jobs.close(w)
	if _, err := s.previewData(first, 1); !errors.Is(err, errNoPreview) {
		t.Fatal(err)
	}
}

func TestFormatRouting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "公式")
	v := defaults()
	if len(formats) != 3 {
		t.Fatal(formats)
	}
	for _, id := range []string{"pdf", "pdf-outlined", "png"} {
		v.ExportFormat = id
		key, err := v.exportKey()
		if err != nil {
			t.Fatal(err)
		}
		png := id == "png"
		if (key.format.UTI == "public.png") != png || key.opts.Outlined != (id == "pdf-outlined") {
			t.Fatal(key)
		}
		v.PNGDPI++
		other, _ := v.exportKey()
		if (key != other) != png {
			t.Fatal("wrong dpi cache key", key)
		}
	}
	data := []byte("test")
	f := formats["png"]
	if err := f.writeFile(path, data); err != nil {
		t.Fatal(err)
	}
	if err := f.writeFile(path, []byte("overwrite")); err == nil {
		t.Fatal("unconfirmed overwrite")
	}
	if err := f.writeFile(path+".pdf", data); err == nil {
		t.Fatal("png saved as pdf")
	}
	if got, err := readFormulaFile(path + ".png"); err != nil || !bytes.Equal(data, got) {
		t.Fatal(got, err)
	}
	if err := f.writeFile(path+".PNG", data); err != nil {
		t.Fatal(err)
	}
}

func TestPNGExportLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires local XeLaTeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	s.prefs.ExportFormat = "png"
	req := CompileRequest{Revision: 1, Body: "E=mc^2\n% 测试", Preamble: defaultPreamble, Mode: "Display", Auto: true, Size: 20.5, Color: "#336699"}
	r := s.Compile(ctx, req)
	if r.Message != "" || r.Image == "" {
		t.Fatal(r.Message, r.Log)
	}
	session := s.jobs.sessions[w]
	if len(session.output.data) == 0 || session.output.key.format.Value != "png" {
		t.Fatal("no prepared PNG")
	}
	for _, dpi := range []int{300, 144, 600} {
		s.prefs.PNGDPI = dpi
		if dpi == 144 {
			s.prefs.ExportScale = 150
			s.prefs.Margins = tex.Margins{Top: 4, Bottom: 5, Left: 3, Right: 2}
		}
		for _, white := range []bool{false, true} {
			s.prefs.IncludeBackground = white
			s.prefs.EmbedSource = true
			data, err := s.previewData(ctx, r.ResultID)
			if err != nil {
				t.Fatal(err)
			}
			got, err := latexit.Read(ctx, data)
			if err != nil || got.Mode != "Auto" || got.Body != req.Body || got.Preamble != req.Preamble || got.Size != req.Size || got.Color != req.Color || got.FormulaID != session.latest.formulaID || (got.Background == "#ffffff") != white {
				t.Fatal(got, err)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			scale := float64(s.prefs.ExportScale) / 100
			m := s.prefs.Margins
			want := func(pts float64) int { return int(math.Round(pts * float64(dpi) / 72)) }
			if img.Bounds().Dx() != want(r.Width*scale+m.Left+m.Right) || img.Bounds().Dy() != want(r.Height*scale+m.Top+m.Bottom) {
				t.Fatal(dpi, img.Bounds(), r.Width, r.Height)
			}
			i := bytes.Index(data, []byte("pHYs"))
			if i < 0 || int(binary.BigEndian.Uint32(data[i+4:])) != int(math.Round(float64(dpi)/.0254)) {
				t.Fatal("incorrect PNG resolution", dpi)
			}
			rr, gg, bb, aa := img.At(0, 0).RGBA()
			if white && (rr != 65535 || gg != 65535 || bb != 65535 || aa != 65535) || !white && aa != 0 {
				t.Fatal("wrong background", rr, gg, bb, aa)
			}
			s.prefs.EmbedSource = false
			plain, err := s.previewData(ctx, r.ResultID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = latexit.Read(ctx, plain); !errors.Is(err, latexit.ErrMissing) {
				t.Fatal(err)
			}
			if !bytes.HasSuffix(data, plain[33:]) {
				t.Fatal("metadata changed pixels")
			}
		}
	}
	s.prefs.ExportFormat = "pdf"
	if data, err := s.previewData(ctx, r.ResultID); err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatal("PNG cache leaked into PDF", err)
	}
}
