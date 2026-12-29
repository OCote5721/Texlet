package latexit

import (
	"bytes"
	"context"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func TestEmbed(t *testing.T) {
	ctx := t.Context()
	data := fixture("q 10 10 2 3 re f Q", "")
	before := bytes.Clone(data)
	cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		t.Fatal(err)
	}
	for _, outlined := range []bool{false, true} {
		for _, mode := range []string{"Display", "Inline", "Text", "Align", "Auto"} {
			f := Formula{FormulaID: "0123456789abcdef0123456789abcdef", Preamble: "% 测试 𝛑\n", Body: "a&=1+2\\\\\nb&=3", Mode: mode, Size: 22.5, Color: "#336699", Baseline: 1.25}
			if mode == "Text" {
				f.Background = "#ffffff"
			}
			out, err := Embed(ctx, data, f, outlined, "0.1.0")
			if err != nil {
				t.Fatal(outlined, mode, err)
			}
			if err = api.Validate(ctx, bytes.NewReader(out), cfg, nil); err != nil {
				t.Fatal(err)
			}
			var info PageInfo
			got, err := ReadWithPage(ctx, out, &info)
			if info.Width != 100 || info.Height != 40 || info.Outlined != outlined {
				t.Fatal(info, outlined)
			}
			if err != nil || got != f {
				t.Fatal(got, err)
			}
			if !bytes.Equal(data, before) {
				t.Fatal("mutated original")
			}
		}
	}
}

func TestEmbedLimits(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Embed(ctx, nil, Formula{}, false, ""); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	f := Formula{Body: strings.Repeat("a", maxPayload), Mode: "Display", Color: "#000000", Size: 20}
	if _, err := encode(f, ""); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
	f.Body = "x"
	f.Mode = "unknown"
	if _, err := encode(f, ""); !errors.Is(err, ErrUnsupported) {
		t.Fatal(err)
	}
}

// A preamble with low compressibility exercises Tj splitting and binary plist
// lengths beyond one byte. Also make sure existing resource names survive.
func TestLongSourceAndResources(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	b := make([]byte, 40000)
	for i := range b {
		b[i] = byte('!' + r.IntN(90))
	}
	f := Formula{Body: "x", Preamble: string(b), Mode: "Display", Size: 20, Color: "#000000"}
	tag, err := encode(f, "0.1.0")
	if err != nil || len(tag) < 32768 {
		t.Fatal(len(tag), err)
	}
	resources := "<< /Font << /TeXlet0 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>"
	data := fixtureWithResources("BT /TeXlet0 12 Tf (x) Tj ET", resources, "")
	out, err := Embed(t.Context(), data, f, false, "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := api.ReadContext(t.Context(), bytes.NewReader(out), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err = pdf.EnsurePageCount(); err != nil {
		t.Fatal(err)
	}
	_, _, attrs, err := pdf.PageDict(t.Context(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	fonts, err := pdf.DereferenceDict(attrs.Resources["Font"])
	if err != nil || fonts["TeXlet0"] == nil || fonts["TeXlet1"] == nil {
		t.Fatal(fonts, err)
	}
	got, err := Read(t.Context(), out)
	if err != nil || got != f {
		t.Fatal(err)
	}
}
