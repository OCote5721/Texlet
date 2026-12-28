package latexit

import (
	"bytes"
	"errors"
	"testing"
)

func TestMarkupEnvelopes(t *testing.T) {
	f := Formula{FormulaID: "0123456789abcdef0123456789abcdef", Body: "E=mc^2\n% 𝛑 公式", Preamble: "\\documentclass{article}", Mode: "Auto", Size: 21.5, Color: "#367faa", Baseline: 1.25}
	for format, doc := range map[string]string{
		"svg":    "<?xml version=\"1.0\"?><svg width=\"20pt\"><path/></svg>",
		"mathml": "<html><blockquote><math><mi>x</mi></math></blockquote></html>",
		"eps":    "%!PS-Adobe-3.0 EPSF-3.0\n%%EndComments\nshowpage\n",
	} {
		if _, err := Read(t.Context(), []byte(doc)); !errors.Is(err, ErrMissing) {
			t.Fatal(format, err)
		}
		data, err := EmbedMarkup([]byte(doc), f, format)
		if err != nil {
			t.Fatal(format, err)
		}
		if got, err := Read(t.Context(), data); err != nil || got != f {
			t.Fatal(format, got, err)
		}
		if format == "eps" {
			data = bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
			if got, err := Read(t.Context(), data); err != nil || got != f {
				t.Fatal(format, got, err)
			}
		}
	}
	for _, bad := range []string{"<svg><!--latexit:bad--></svg>", "<blockquote><!--latexit:abc", "%!PS-Adobe-3.0 EPSF-3.0\n%%TeXletSource: \n%%EndComments\n", "<svg><script>bad()</script></svg>"} {
		if _, err := Read(t.Context(), []byte(bad)); err == nil {
			t.Fatal("recovered invalid data")
		}
	}
}

func FuzzMarkupReader(f *testing.F) {
	for _, s := range []string{"<svg><!--latexit:AAA=--></svg>", "<blockquote><!--latexit:", "%!PS-Adobe-3.0 EPSF-3.0\n%%TeXletSource: AAA\n%%+ =\n%%EndComments\n"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) <= MaxFile {
			_, _ = readMarkup(b)
		}
	})
}
