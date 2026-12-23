package tex

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestPDFExport(t *testing.T) {
	ctx := t.Context()
	page := Page{PDF: samplePDF("4 0 R", ""), BaseSizePT: 10}
	a, err := crop(ctx, page, inkBox{10, 20, 40, 60}, 20)
	if err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(a.PDF)
	c := Compiler{}
	for _, scale := range []int{1, 50, 100, 125, 1000} {
		for _, white := range []bool{false, true} {
			data, err := c.ExportPDF(ctx, a, PDFOptions{Scale: scale, WhiteBackground: white})
			if err != nil {
				t.Fatal(err)
			}
			if scale == 100 && !white && !bytes.Equal(before, data) {
				t.Fatal("unnecessary rewrite")
			}
			pdf, p, attrs, err := readPage(ctx, data)
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(attrs.MediaBox.Width()-61*float64(scale)/100) > .001 ||
				math.Abs(attrs.CropBox.Height()-81*float64(scale)/100) > .001 {
				t.Fatal(attrs.MediaBox, scale)
			}
			stream, err := pdf.PageContent(p, 1)
			if err != nil || bytes.Contains(stream, []byte("1 g 0 0")) != white || !bytes.Contains(stream, []byte("10 20 30 40 re f")) {
				t.Fatal(string(stream), err)
			}
		}
	}
	if !bytes.Equal(before, a.PDF) {
		t.Fatal("mutated the preview")
	}
	for _, scale := range []int{0, -1, 1001} {
		if _, err := c.ExportPDF(ctx, a, PDFOptions{Scale: scale}); err == nil {
			t.Fatal(scale)
		}
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.ExportPDF(cancelCtx, a, PDFOptions{Scale: 100}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	a.WidthBP = 14400
	if _, err := c.ExportPDF(ctx, a, PDFOptions{Scale: 101}); err == nil {
		t.Fatal("accepted oversize page")
	}
}

func TestPDFExportLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires local XeLaTeX and Ghostscript")
	}
	c := Compiler{}
	ctx := t.Context()
	a, _, err := c.Compile(ctx, Source{Preamble: preamble, Body: "E=mc^2", Color: "#0066da", Mode: "Display"}, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, outline := range []bool{false, true} {
		for _, white := range []bool{false, true} {
			data, err := c.ExportPDF(ctx, a, PDFOptions{Scale: 150, Outlined: outline, WhiteBackground: white})
			if err != nil {
				t.Fatal(err)
			}
			pdf, _, attrs, err := readPage(ctx, data)
			if err != nil {
				t.Fatal(err)
			}
			fonts, err := pdf.DereferenceDict(attrs.Resources["Font"])
			if err != nil || (len(fonts) > 0) == outline {
				t.Fatal("font mismatch", outline, err)
			}
			if math.Abs(attrs.MediaBox.Width()-a.WidthBP*1.5) > .01 || math.Abs(attrs.MediaBox.Height()-a.HeightBP*1.5) > .01 {
				t.Fatal(attrs.MediaBox)
			}
			image, _, err := c.Preview(ctx, Artifact{PDF: data, WidthBP: attrs.MediaBox.Width(), HeightBP: attrs.MediaBox.Height()})
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(image))
			if err != nil {
				t.Fatal(err)
			}
			r, g, b, alpha := img.At(2, 2).RGBA()
			if white && (r != 65535 || g != 65535 || b != 65535 || alpha != 65535) || !white && alpha != 0 {
				t.Fatal("corner RGBA", r, g, b, alpha)
			}
			ink := false
			for y := 0; y < img.Bounds().Dy() && !ink; y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					r, _, b, a := img.At(x, y).RGBA()
					if a > 60000 && b > 45000 && r < 10000 {
						ink = true
						break
					}
				}
			}
			if !ink {
				t.Fatal("missing blue ink")
			}
		}
	}
}

func TestPDFMargins(t *testing.T) {
	ctx := t.Context()
	a, err := crop(ctx, Page{PDF: samplePDF("4 0 R", ""), BaseSizePT: 10}, inkBox{10, 20, 40, 60}, 20)
	if err != nil {
		t.Fatal(err)
	}
	c := Compiler{}
	for _, scale := range []int{100, 150} {
		opts := PDFOptions{Scale: scale, Margins: Margins{Top: 2.5, Right: 4, Bottom: 5, Left: 1}}
		data, err := c.ExportPDF(ctx, a, opts)
		if err != nil {
			t.Fatal(err)
		}
		pdf, p, attrs, err := readPage(ctx, data)
		if err != nil {
			t.Fatal(err)
		}
		ratio := float64(scale) / 100
		if attrs.MediaBox.Width() != 61*ratio+5 || attrs.CropBox.Height() != 81*ratio+7.5 {
			t.Fatal(attrs.MediaBox)
		}
		stream, err := pdf.PageContent(p, 1)
		if err != nil || !bytes.Contains(stream, []byte(" 1.000000000000 5.000000000000 cm")) {
			t.Fatal(string(stream), err)
		}
	}
	a.WidthBP = 14400
	if _, err := c.ExportPDF(ctx, a, PDFOptions{Scale: 100, Margins: Margins{Right: .5}}); err == nil {
		t.Fatal("oversize margins")
	}
}
