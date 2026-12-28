package tex

import (
	"math"
	"testing"
)

func TestPreviewResolution(t *testing.T) {
	if previewDPI(80, 20) != 576 {
		t.Fatal("small formulas lost Retina resolution")
	}
	for _, size := range [][2]float64{{14400, 10}, {1, 14400}, {14400, 14400}, {800.8, 600.25}} {
		scale := float64(previewDPI(size[0], size[1])) / 72
		w, h := math.Ceil(size[0]*scale), math.Ceil(size[1]*scale)
		if w < 1 || h < 1 || w > 8192 || h > 8192 || w*h > 4300000 {
			t.Fatal(size, w, h)
		}
	}
}

func TestPNGExportLimits(t *testing.T) {
	for _, tc := range []struct {
		w, h float64
		dpi  int
	}{{10, 10, 71}, {10, 10, 1201}, {.1, 1, 72}, {8193, 20, 72}, {4100, 4100, 72}} {
		if _, err := (Compiler{}).ExportPNG(t.Context(), Artifact{WidthBP: tc.w, HeightBP: tc.h, PDF: []byte("unused")}, PDFOptions{Scale: 100}, tc.dpi); err == nil {
			t.Fatal(tc)
		}
	}
}
