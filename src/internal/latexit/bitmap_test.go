package latexit

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"golang.org/x/image/tiff"
)

func tinyPNG(t testing.TB) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.SetNRGBA(1, 1, color.NRGBA{20, 30, 40, 120})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBitmapMetadata(t *testing.T) {
	plain := tinyPNG(t)
	if _, err := Read(t.Context(), plain); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
	for _, mode := range []string{"Auto", "Inline", "Display", "Align", "Text"} {
		for _, bg := range []string{"", "#ffffff"} {
			f := Formula{FormulaID: "0123456789abcdef0123456789abcdef", Body: "x=𝛑\n% 中文", Preamble: "\\documentclass{article}", Mode: mode, Size: 21.5, Color: "#367faa", Background: bg, Baseline: 1.25, Title: "测试"}
			data, err := EmbedBitmap(t.Context(), plain, f)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := Read(t.Context(), data); err != nil || got != f {
				t.Fatal(got, err)
			}
			if !bytes.HasSuffix(data, plain[33:]) || bytes.Count(data, []byte("eXIf")) != 1 {
				t.Fatal("changed pixels or repeated metadata")
			}
			if _, err = png.Decode(bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
			if _, err = EmbedBitmap(t.Context(), data, f); !errors.Is(err, ErrCorrupt) {
				t.Fatal("duplicate EXIF", err)
			}
		}
	}
}

func TestBitmapLimits(t *testing.T) {
	data, err := EmbedBitmap(t.Context(), tinyPNG(t), Formula{Body: "x", Mode: "Display", Size: 10, Color: "#000000"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = Read(ctx, data); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, off := range []int{8, 42, len(data) - 1} {
		damaged := bytes.Clone(data)
		damaged[off] ^= 255
		if _, err = Read(t.Context(), damaged); !errors.Is(err, ErrCorrupt) {
			t.Fatal(off, err)
		}
	}
	if _, err = Read(t.Context(), data[:len(data)-12]); !errors.Is(err, ErrCorrupt) {
		t.Fatal(err)
	}
	for _, off := range []int{4, 18, 36} {
		b := exifData("AAA=")
		binary.BigEndian.PutUint32(b[off:], 0xffffffff)
		if _, err = exifComment(b); !errors.Is(err, ErrCorrupt) {
			t.Fatal(off, err)
		}
	}
	bomb := base64.StdEncoding.EncodeToString([]byte{0xff, 0xff, 0xff, 0xff, 0, 0})
	if _, err = bitmapFormula([]byte(bomb)); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}
func FuzzBitmapReader(f *testing.F) {
	f.Add(tinyPNG(f))
	f.Add(exifData("AAA="))
	f.Add([]byte("\xff\xd8\xff\xe1\x00\x08Exif\x00\x00\xff\xda\x00\x02"))
	f.Add([]byte("II*\x00"))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = exifComment(b)
		if bytes.HasPrefix(b, []byte(pngSignature)) || bytes.HasPrefix(b, []byte("\xff\xd8")) {
			_, _ = Read(t.Context(), b)
		}
	})
}

func TestBitmapContainerErrors(t *testing.T) {
	if _, err := addJPEGComment([]byte{255, 216}, string(make([]byte, 65536))); err == nil {
		t.Fatal("overflowing JPEG marker accepted")
	}
	for _, data := range [][]byte{{255, 216}, {255, 216, 255, 225, 255, 255}, []byte("II*\x00\xff\xff\xff\xff"), []byte("MM\x00*\x00\x00\x00\x08")} {
		if _, err := Read(t.Context(), data); !errors.Is(err, ErrCorrupt) {
			t.Fatal(data, err)
		}
	}
}

func TestJPEGAndTIFFRoundTrip(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	f := Formula{Body: "x=𝛑\n% 中文", Preamble: "\\usepackage{amsmath}", Mode: "Inline", Size: 18.5, Color: "#123456", Baseline: 1.5}
	for _, kind := range []string{"jpeg", "tiff"} {
		var b bytes.Buffer
		var err error
		if kind == "jpeg" {
			err = jpeg.Encode(&b, img, nil)
		} else {
			err = tiff.Encode(&b, img, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err = Read(t.Context(), b.Bytes()); !errors.Is(err, ErrMissing) {
			t.Fatal(kind, err)
		}
		annotated, err := EmbedBitmap(t.Context(), b.Bytes(), f)
		if err != nil {
			t.Fatal(kind, err)
		}
		if got, err := Read(t.Context(), annotated); err != nil || got != f {
			t.Fatal(kind, got, err)
		}
		if _, format, err := image.Decode(bytes.NewReader(annotated)); err != nil || format != kind {
			t.Fatal(kind, err)
		}
	}
}
