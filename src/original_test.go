package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"texlet.local/app/internal/latexit"
)

func testPNG(t *testing.T) []byte {
	t.Helper()
	canvas := image.NewNRGBA(image.Rect(0, 0, 40, 16))
	canvas.Set(3, 4, color.NRGBA{31, 82, 111, 160})
	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		t.Fatal(err)
	}
	data, err := latexit.EmbedBitmap(t.Context(), out.Bytes(), latexit.Formula{Body: "x^2", Preamble: defaultPreamble, Mode: "Display", Size: 20, Color: "#123456"})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestOriginalWindowIsolation(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	ctx, win := editorForTest(t, s)
	other, _ := editorForTest(t, s)
	s.prefs.XeLaTeXPath = filepath.Join(t.TempDir(), "missing")
	s.prefs.GhostscriptPath = s.prefs.XeLaTeXPath
	data := testPNG(t)
	f, err := latexit.Read(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	event, err := s.makeImport(ctx, win, f, data, latexit.PageInfo{}, false)
	if err != nil || event.Preview == nil {
		t.Fatal(err)
	}
	p := event.Preview
	if p.Width != 40 || p.Height != 16 || p.ResultID >= 0 || p.OriginalFormat != "png" {
		t.Fatal("unexpected preview")
	}
	msg, _ := json.Marshal(event)
	if !bytes.Contains(msg, []byte("\"body\":\"x^2\"")) || !bytes.Contains(msg, []byte("\"originalFormat\":\"png\"")) || bytes.Contains(msg, []byte(base64.StdEncoding.EncodeToString(data))) {
		t.Fatal("bad import event")
	}
	if _, err = s.originalForTransfer(other, p.ResultID, ""); !errors.Is(err, errPreviewChanged) {
		t.Fatal(err)
	}
	if _, err = s.ExportPreview(ctx, p.ResultID, "copy", "pdf-outlined", ""); !errors.Is(err, errConvertOriginal) {
		t.Fatal(err)
	}
	if _, err = s.ExportPreview(ctx, p.ResultID, "save", "mathml", ""); !errors.Is(err, errConvertOriginal) {
		t.Fatal(err)
	}
	s.prefs.EmbedSource = false
	if _, err = s.ExportPreview(ctx, p.ResultID, "copy", "", ""); !errors.Is(err, errOriginalSource) {
		t.Fatal(err)
	}
	s.ReleaseImports(other, []int{p.ResultID})
	for _, override := range []string{"", "png"} {
		o, e := s.originalForTransfer(ctx, p.ResultID, override)
		if e != nil || !bytes.Equal(data, o.data) || len(o.record.PDF) > 0 || o.record.Source.Body != f.Body || o.record.thumbnail == "" {
			t.Fatal("original changed", e)
		}
	}
	session := s.jobs.sessions[win]
	if session.resultID != 0 || session.cancel != nil || session.latest.PDF != nil || session.output.data != nil {
		t.Fatal("entered compilation pipeline")
	}
	if _, err = s.previewData(ctx, p.ResultID); !errors.Is(err, errNoPreview) {
		t.Fatal("compiler read original")
	}
	s.ReleaseImports(ctx, []int{p.ResultID})
	if _, err = s.originalForTransfer(ctx, p.ResultID, ""); !errors.Is(err, errPreviewChanged) {
		t.Fatal("released original available")
	}
}

func TestOriginalLimits(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	ctx, w := editorForTest(t, s)
	for _, data := range [][]byte{[]byte("not an image"), []byte("%PDF-"), []byte("<svg/>"), []byte("%!PS-Adobe-3.0"), []byte("II*\x00")} {
		event, err := s.makeImport(ctx, w, latexit.Formula{Body: "preserved"}, data, latexit.PageInfo{Width: 1e9, Height: 5}, false)
		if err != nil || event.Body != "preserved" || event.Preview != nil {
			t.Fatal("source-only recovery failed", err)
		}
	}
	for range 7 {
		if _, err := s.registerOriginal(w, &originalPreview{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.registerOriginal(w, &originalPreview{}); err == nil {
		t.Fatal("unbounded import cache")
	}
	s.ReleaseImports(ctx, []int{-1, -2, -3})
	if len(s.jobs.sessions[w].imports) != 4 {
		t.Fatal("wrong import count")
	}
}

func TestImportedPreviewLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("uses locally generated samples")
	}
	s := &DesktopService{prefs: defaults()}
	ctx, w := editorForTest(t, s)
	req := CompileRequest{Revision: 1, Body: "E=mc^2", Preamble: defaultPreamble, Mode: "Display", Size: 22.5, Color: "#336699"}
	r := s.Compile(ctx, req)
	if r.Image == "" {
		t.Fatal(r.Message)
	}
	cache := s.jobs.sessions[w].output
	for _, kind := range []string{"pdf", "pdf-outlined", "png", "jpeg", "tiff", "rtfd"} {
		t.Run(kind, func(t *testing.T) {
			if runtime.GOOS != "darwin" && !formats[kind].Bitmap {
				if _, err := exec.LookPath("pdftocairo"); err != nil {
					t.Skip("PDF previews require Poppler on this platform")
				}
			}
			v := s.Settings()
			v.PNGDPI = 300
			key, _ := v.transferKey("save", kind)
			data, err := s.previewForKey(ctx, r.ResultID, key)
			if err != nil {
				t.Fatal(err)
			}
			var page latexit.PageInfo
			f, err := latexit.ReadWithPage(ctx, data, &page)
			if err != nil {
				t.Fatal(err)
			}
			event, err := s.makeImport(ctx, w, f, data, page, kind == "rtfd")
			if err != nil || event.Preview == nil {
				t.Fatal("preview missing", page, err)
			}
			p := event.Preview
			if p.OriginalFormat != kind || math.Abs(p.Width-r.Width) > .2 || math.Abs(p.Height-r.Height) > .2 {
				t.Fatalf("got %s %.2fx%.2f want %s %.2fx%.2f", p.OriginalFormat, p.Width, p.Height, kind, r.Width, r.Height)
			}
			img, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(p.Image, "data:image/png;base64,"))
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := png.Decode(bytes.NewReader(img))
			if err != nil {
				t.Fatal(err)
			}
			b := decoded.Bounds()
			var ink int
			var inkBox image.Rectangle
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					r, _, _, a := decoded.At(x, y).RGBA()
					if a > 32768 && r < 32768 {
						ink++
						inkBox = inkBox.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if ink == 0 || ink == b.Dx()*b.Dy() {
				t.Fatal("blank preview")
			}
			// The sample has no extra margins. All six previews should fill the page.
			if inkBox.Dx()*10 < b.Dx()*9 || inkBox.Dy()*10 < b.Dy()*9 {
				t.Fatalf("formula too small: ink %v in preview %v", inkBox, b)
			}
			o, err := s.originalForTransfer(ctx, p.ResultID, "")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "copy"+o.format.Extension)
			if err = o.format.writeFile(path, o.data); err != nil {
				t.Fatal(err)
			}
			reread, err := readFormulaFile(path)
			if err != nil || !bytes.Equal(data, reread) {
				t.Fatal("file or attachment changed", err)
			}
			s.ReleaseImports(ctx, []int{p.ResultID})
			if !bytes.Equal(s.jobs.sessions[w].output.data, cache.data) {
				t.Fatal("replaced compiled output")
			}
		})
	}
}

// A unitless JFIF cannot override the two TIFF rationals in EXIF.
func TestOriginalJPEGRationalDensity(t *testing.T) {
	data := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x01,\x01,\x00\x00")
	data = append(data, []byte("\xff\xe1\x00\x3aExif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x02"+
		"\x01\x1a\x00\x05\x00\x00\x00\x01\x00\x00\x00\x22"+
		"\x01\x1b\x00\x05\x00\x00\x00\x01\x00\x00\x00\x2a"+
		"\x00\x00\x01,\x00\x00\x00\x01\x00\x00\x01,\x00\x00\x00\x01")...)
	w, h := bitmapPoints(data, "jpeg", 300, 150)
	if w != 72 || h != 36 {
		t.Fatal(w, h)
	}
	for n := range len(data) {
		if x, y := bitmapPoints(data[:n], "jpeg", 300, 150); x != 300 || y != 150 {
			t.Fatal(n, x, y)
		}
	}
}

func TestMarkupOriginal(t *testing.T) {
	const svg = "<svg xmlns='http://www.w3.org/2000/svg' width='36pt' height='12pt'><path d='M0 0L4 7Z'/></svg>"
	const math = "<math xmlns='http://www.w3.org/1998/Math/MathML'><mi>x</mi></math>"
	const html = "<body><blockquote>" + math + "</blockquote></body>"
	for _, tt := range []struct {
		format, doc string
		preview     bool
	}{
		{"svg", svg, true}, {"mathml", html, true},
		{"svg", strings.Replace(svg, "<path", "<script/> <path", 1), false},
		{"mathml", html + "<script/>", false},
		{"mathml", strings.Replace(html, "<mi>", "<mi href='file:///tmp/test'>", 1), false},
	} {
		t.Run(tt.format, func(t *testing.T) {
			s := &DesktopService{prefs: defaults()}
			ctx, win := editorForTest(t, s)
			f := latexit.Formula{Body: "x", Preamble: defaultPreamble, Mode: "Display", Size: 20, Color: "#123456"}
			data, err := latexit.EmbedMarkup([]byte(tt.doc), f, tt.format)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := latexit.Read(ctx, data)
			if err != nil {
				t.Fatal(err)
			}
			event, err := s.makeImport(ctx, win, decoded, data, latexit.PageInfo{}, false)
			p := event.Preview
			if err != nil || event.Body != "x" || (p != nil) != tt.preview {
				t.Fatalf("unexpected preview for %s: %v", tt.doc, err)
			}
			if p == nil {
				if len(s.jobs.sessions[win].imports) != 0 {
					t.Fatal("unsupported document retained")
				}
				return
			}
			original, err := s.originalForTransfer(ctx, p.ResultID, tt.format)
			if err != nil || !bytes.Equal(original.data, data) {
				t.Fatal("original changed", err)
			}
			if p.OriginalFormat != tt.format || p.ResultID >= 0 {
				t.Fatal("wrong format")
			}
			if tt.format == "svg" {
				raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(p.Image, "data:image/svg+xml;base64,"))
				if err != nil || bytes.Contains(raw, []byte("latexit:")) || !bytes.Contains(raw, []byte("<path")) || p.Width != 36 || p.Height != 12 {
					t.Fatal("invalid SVG preview")
				}
			} else if p.Image != "" || !strings.HasPrefix(p.MathML, "<math ") || !strings.HasSuffix(p.MathML, "</math>") || !strings.Contains(p.MathML, "<mi>x</mi>") {
				t.Fatal("invalid math preview")
			}
		})
	}
}
