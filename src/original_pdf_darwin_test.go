package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"
)

// A non-zero crop origin and an asymmetric shape catch accidental centering,
// double rotation, and drawing PDF points as pixels in a Retina-sized buffer.
func TestPDFPreviewGeometry(t *testing.T) {
	for _, tc := range []struct {
		rotation, width, height int
		want                    image.Rectangle
	}{
		{0, 640, 160, image.Rect(80, 40, 400, 120)},
		{90, 160, 640, image.Rect(40, 80, 120, 400)},
		{0, 40, 10, image.Rect(5, 2, 25, 8)},
	} {
		var pdf bytes.Buffer
		pdf.WriteString("%PDF-1.4\n")
		var offsets []int
		add := func(body string) {
			offsets = append(offsets, pdf.Len())
			fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
		}
		add("<< /Type /Catalog /Pages 2 0 R >>")
		add("<< /Type /Pages /Count 1 /Kids [3 0 R] >>")
		add(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 120 80] /CropBox [20 10 100 30] /Rotate %d /Resources <<>> /Contents 4 0 R >>", tc.rotation))
		stream := "0 g 30 15 40 10 re f\n"
		add(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream))
		end := pdf.Len()
		pdf.WriteString("xref\n0 5\n0000000000 65535 f \n")
		for _, off := range offsets {
			fmt.Fprintf(&pdf, "%010d 00000 n \n", off)
		}
		fmt.Fprintf(&pdf, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", end)
		data := renderImportedPDF(t.Context(), pdf.Bytes(), tc.width, tc.height)
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var ink image.Rectangle
		for y := range tc.height {
			for x := range tc.width {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if !ink.In(tc.want.Inset(-1)) || !tc.want.Inset(1).In(ink) {
			t.Errorf("rotation %d, %dx%d: ink %v, want %v", tc.rotation, tc.width, tc.height, ink, tc.want)
		}
	}
}
