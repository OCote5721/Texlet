package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	_ "golang.org/x/image/tiff"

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
	if len(formats) != 10 {
		t.Fatal(formats)
	}
	for _, id := range []string{"pdf", "pdf-outlined", "png", "jpeg", "tiff"} {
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
		if (key != other) != key.format.Bitmap {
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

func TestOneShotFormat(t *testing.T) {
	s := defaults()
	original, _ := s.exportKey()
	for _, action := range []string{"copy", "save"} {
		for id, format := range formats {
			key, err := s.transferKey(action, id)
			if err != nil || key.format != format || key.opts.WhiteBackground != (id == "jpeg") {
				t.Fatal(action, id, key, err)
			}
			if got, _ := s.transferKey(action, ""); got != original {
				t.Fatal("default changed")
			}
			for _, ext := range []string{format.Extension, format.Alias} {
				if ext != "" && !supportedExtension(ext) {
					t.Fatal("missing import extension", ext)
				}
			}
		}
	}
	for _, tc := range [][2]string{{"drag", "png"}, {"save", "exe"}, {"copy", "../png"}} {
		if _, err := s.transferKey(tc[0], tc[1]); err == nil {
			t.Fatal(tc)
		}
	}
}

func TestOneShotBitmapsLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires XeLaTeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	req := CompileRequest{Revision: 1, Body: "E=mc^2\n% α 中文 𝛑", Preamble: defaultPreamble, Mode: "Display", Size: 22.5, Color: "#336699"}
	r := s.Compile(ctx, req)
	if r.Message != "" || r.Image == "" {
		t.Fatal(r.Message, r.Log)
	}
	cache := s.jobs.sessions[w].output
	if !bytes.HasPrefix(cache.data, []byte("%PDF-")) {
		t.Fatal("missing default PDF")
	}
	for _, format := range []string{"jpeg", "tiff", "png"} {
		for _, white := range []bool{false, true} {
			v := s.Settings()
			v.IncludeBackground = white
			v.PNGDPI = 144
			v.Margins = tex.Margins{Left: 6, Top: 6}
			var clean image.Image
			for _, embed := range []bool{false, true} {
				v.EmbedSource = embed
				key, err := v.transferKey("copy", format)
				if err != nil {
					t.Fatal(err)
				}
				b, err := s.previewForKey(ctx, r.ResultID, key)
				if err != nil {
					t.Fatal(format, err)
				}
				img, kind, err := image.Decode(bytes.NewReader(b))
				if err != nil || kind != format {
					t.Fatal(kind, format, err)
				}
				if img.Bounds().Dx() != int(math.Round((r.Width+6)*2)) || img.Bounds().Dy() != int(math.Round((r.Height+6)*2)) {
					t.Fatal(img.Bounds())
				}
				opaque := white || format == "jpeg"
				red, green, blue, a := img.At(0, 0).RGBA()
				if opaque && (red < 60000 || green < 60000 || blue < 60000 || a != 65535) || !opaque && a != 0 {
					t.Fatal(format, "background", red, green, blue, a)
				}
				got, err := latexit.Read(ctx, b)
				if !embed {
					if !errors.Is(err, latexit.ErrMissing) {
						t.Fatal(format, err)
					}
					clean = img
				} else {
					if err != nil || got.Body != req.Body || got.Size != req.Size || got.Mode != req.Mode || got.Preamble != req.Preamble || got.Color != req.Color || got.FormulaID != s.jobs.sessions[w].latest.formulaID || (got.Background == "#ffffff") != opaque {
						t.Fatal(format, got, err)
					}
					if !reflect.DeepEqual(clean, img) {
						t.Fatal("metadata changed pixels", format)
					}
				}
			}
		}
	}
	if cached := s.jobs.sessions[w].output; cached.key != cache.key || !bytes.Equal(cached.data, cache.data) {
		t.Fatal("one-shot replaced drag cache")
	}
}

func TestAdditionalFormatsLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires XeLaTeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	req := CompileRequest{Revision: 1, Body: "E=mc^2\n% α 中文 𝛑", Preamble: defaultPreamble, Mode: "Display", Size: 22.5, Color: "#336699"}
	r := s.Compile(ctx, req)
	if r.Image == "" {
		t.Fatal(r.Message, r.Log)
	}
	cache := s.jobs.sessions[w].output
	for _, format := range []string{"svg", "eps", "mathml", "text", "rtfd"} {
		t.Run(format, func(t *testing.T) {
			if format == "svg" && os.Getenv("TEXLET_TEST_SVG") != "1" {
				t.Skip("set TEXLET_TEST_SVG=1 for Poppler")
			}
			for _, embed := range []bool{false, true} {
				v := s.Settings()
				v.EmbedSource = embed
				v.ExportScale = 125
				v.Margins = tex.Margins{Left: 7, Right: 1, Top: 6, Bottom: 4}
				key, err := v.transferKey("save", format)
				if err != nil {
					t.Fatal(err)
				}
				markup := ""
				if format == "mathml" {
					markup = "<math xmlns=\"http://www.w3.org/1998/Math/MathML\"><mi>E</mi></math>"
				}
				data, err := s.prepareTransfer(ctx, r.ResultID, key, markup)
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(t.TempDir(), "输出"+key.format.Extension)
				if err = key.format.writeFile(path, data); err != nil {
					t.Fatal(err)
				}
				b, err := readFormulaFile(path)
				if err != nil || !bytes.Equal(b, data) {
					t.Fatal("file mismatch", err)
				}
				got, err := s.decodeFormula(ctx, b, format == "text", nil)
				switch format {
				case "text":
					if err != nil || string(b) != req.Body || got.Body != req.Body || got.Size != v.DefaultSize {
						t.Fatal("plain text", got, err)
					}
					continue
				case "rtfd":
					if !bytes.HasPrefix(b, []byte("%PDF-")) || key.format.writeFile(path, b) == nil {
						t.Fatal("package")
					}
				case "svg":
					if !bytes.Contains(b, []byte("<path")) || bytes.Contains(b, []byte("<text")) {
						t.Fatal("SVG paths")
					}
				case "eps":
					if !bytes.HasPrefix(b, []byte("%!PS-Adobe")) || !bytes.Contains(b, []byte("%%HiResBoundingBox: 0 0 ")) {
						t.Fatal("EPS bounds")
					}
				}
				if !embed {
					if !errors.Is(err, latexit.ErrMissing) {
						t.Fatal("unexpected metadata", err)
					}
				} else if err != nil || got.Body != req.Body || got.Preamble != req.Preamble || got.Mode != req.Mode || got.Size != req.Size || got.Color != req.Color || got.FormulaID != s.jobs.sessions[w].latest.formulaID {
					t.Fatal(got, err)
				}
				if embed && (format == "svg" || format == "mathml" || format == "eps") {
					event, err := s.makeImport(ctx, w, got, b, latexit.PageInfo{}, false)
					if err != nil || event.Preview == nil || event.Preview.OriginalFormat != format {
						t.Fatal("missing original preview", err)
					}
				}
				if !reflect.DeepEqual(cache, s.jobs.sessions[w].output) {
					t.Fatal("default cache changed")
				}
			}
		})
	}
}

func TestOutlineReuseAndEPSFallback(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires TeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults()}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	r := s.Compile(ctx, CompileRequest{Revision: 1, Body: "x^2", Preamble: defaultPreamble, Mode: "Display", Size: 20, Color: "#000000"})
	if r.Image == "" {
		t.Fatal(r.Message)
	}
	page := s.jobs.sessions[w].latest
	key, _ := defaults().transferKey("save", "pdf-outlined")
	pdf, err := key.outlined(ctx, page)
	if err != nil {
		t.Fatal(err)
	}
	key.format = formats["eps"]
	key.embed = true
	out, err := key.prepare(ctx, page, "")
	if err != nil {
		t.Fatal(err)
	}
	raw, info := latexit.EPSPreview(ctx, out.data)
	if !bytes.Equal(raw, pdf) || info.Width <= 0 || &page.outline.data[0] != &pdf[0] {
		t.Fatal("outline not reused")
	}
	bad := bytes.Replace(out.data, []byte("%%TeXletPreviewPDF: "), []byte("%%TeXletPreviewPDF: !"), 1)
	f, err := latexit.Read(ctx, bad)
	if err != nil || f.Body != "x^2" {
		t.Fatal(err)
	}
	evt, err := s.makeImport(ctx, w, f, bad, latexit.PageInfo{}, false)
	if err != nil || evt.Preview != nil {
		t.Fatal("invalid preview retained")
	}
	key.opts.Scale = 150
	changed, err := key.outlined(ctx, page)
	if err != nil || bytes.Equal(changed, pdf) {
		t.Fatal("stale scale", err)
	}
}
