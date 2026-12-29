package tex

import (
	"bytes"
	"strings"
	"testing"
)

func TestSVGPreview(t *testing.T) {
	const start = "<svg xmlns='http://www.w3.org/2000/svg' "
	const shape = "<path d='M0 0L1 1Z'/>"
	const payload = "<defs><path id='x' d='M0 0L1 1Z'/></defs><use xlink:href='#x'/>"
	for _, tc := range []struct {
		attrs string
		w, h  float64
	}{
		{"width='1in' height='24px'", 72, 18},
		{"viewBox='-1, 0, 80, 40'", 60, 30},
		{"width='72pt' viewBox='0 0 100 50'", 72, 36},
	} {
		data := start + tc.attrs + " xmlns:xlink='http://www.w3.org/1999/xlink'><!-- hidden -->" + payload + "</svg>"
		img, w, h := SVGPreview([]byte(data))
		if w != tc.w || h != tc.h || !bytes.Contains(img, []byte("href=\"#x\"")) || bytes.Contains(img, []byte("hidden")) {
			t.Fatal(tc, w, h, string(img))
		}
	}
	for _, data := range []string{
		start + "width='NaN' height='1'>" + shape + "</svg>",
		start + "viewBox='0 0 999999 222222'>" + shape + "</svg>",
		start + "viewBox='0 0 5 4' onload='run()'>" + shape + "</svg>",
		"<!DOCTYPE svg>" + start + "viewBox='0 0 1 1'>" + shape + "</svg>",
	} {
		if img, _, _ := SVGPreview([]byte(data)); img != nil {
			t.Fatal(data)
		}
	}
	for _, bad := range []string{
		"<foreignObject/>", "<image href='file:///a'/>", "<script/>",
		"<g style='fill:url(https://example.invalid/x)'/>", "<g stroke='url(#g)'/>",
		"<use href='#a' id='a'/>", "<g id='a'/><use href='#a'/>", "<use href='a.svg#x'/>",
		"<g clip-path='url(#missing)'/>", "<g xmlns='urn:other'/>", strings.Repeat("<g>", 64) + strings.Repeat("</g>", 64),
	} {
		if img, _, _ := SVGPreview([]byte(start + "viewBox='0 0 5 4'>" + shape + bad + "</svg>")); img != nil {
			t.Fatal(bad)
		}
	}
}

func TestSVGReferenceBudget(t *testing.T) {
	data := "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 1 1'><defs><path id='p' d='M0 0" + strings.Repeat("L1 1", 4096) + "'/></defs>" + strings.Repeat("<use href='#p'/>", 1024) + "</svg>"
	if img, _, _ := SVGPreview([]byte(data)); img != nil {
		t.Fatal("accepted excessive path reuse")
	}
}
