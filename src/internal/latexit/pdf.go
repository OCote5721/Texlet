package latexit

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/filter"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Read only embedded formula metadata. Never render an import in this parser.
func Read(ctx context.Context, data []byte) (Formula, error) {
	return ReadWithPage(ctx, data, nil)
}

// PageInfo describes the original sheet for a read-only preview. An invisible
// curve envelope alone doesn't prove that all visible text was outlined.
type PageInfo struct {
	Width, Height float64
	Outlined      bool
}

func ReadWithPage(ctx context.Context, data []byte, info *PageInfo) (out Formula, err error) {
	if len(data) > MaxFile {
		return Formula{}, ErrLimit
	}
	if err := ctx.Err(); err != nil {
		return Formula{}, err
	}
	if bytes.HasPrefix(data, []byte("\xff\xd8")) {
		return readJPEG(ctx, data)
	}
	if bytes.HasPrefix(data, []byte("II*\x00")) || bytes.HasPrefix(data, []byte("MM\x00*")) {
		return readEXIF(data)
	}
	if bytes.HasPrefix(data, []byte(pngSignature)) {
		return readPNG(ctx, data)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return readMarkup(data)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	defer func() {
		if recover() != nil {
			out, err = Formula{}, ErrPDF
		}
		if ctx.Err() != nil {
			out, err = Formula{}, ctx.Err()
		}
	}()
	cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		return Formula{}, err
	}
	l := &cfg.Limits
	l.MaxInputBytes = MaxFile
	l.MaxObjectBytes = 4 << 20
	l.MaxStreamBytes = MaxFile
	l.MaxDecodeBytes = 16 << 20
	l.MaxRecursionDepth = 40
	l.MaxObjectCount = 20000
	l.MaxObjectStreamCount = 4096
	l.MaxXRefEntries = 20000
	pdf, err := api.ReadContext(ctx, bytes.NewReader(data), cfg)
	if err != nil {
		return Formula{}, readError(err)
	}
	if pdf.Encrypt != nil || pdf.EnsurePageCount() != nil || pdf.PageCount != 1 {
		return Formula{}, ErrPDF
	}
	page, _, attrs, err := pdf.PageDict(ctx, 1, false)
	if err != nil || page == nil {
		return Formula{}, ErrPDF
	}
	if info != nil && attrs != nil {
		*info = PageInfo{}
		box := attrs.CropBox
		if box == nil {
			box = attrs.MediaBox
		}
		if box != nil {
			info.Width, info.Height = box.Width(), box.Height()
			if attrs.Rotate%180 != 0 {
				info.Width, info.Height = info.Height, info.Width
			}
		}
	}
	if page["Contents"] != nil {
		stream, e := pdf.PageContent(page, 1)
		if e != nil && !errors.Is(e, model.ErrNoContent) {
			return Formula{}, readError(e)
		}
		// LaTeXiT also stores source in annotations on outlined pages.
		// Inspect the page's actual resources independently of the carrier.
		if info != nil && attrs != nil && attrs.Resources["XObject"] == nil && bytes.Contains(stream, []byte(" c")) {
			fonts, fontErr := pdf.DereferenceDict(attrs.Resources["Font"])
			info.Outlined = fontErr == nil && len(fonts) == 0
		}
		if f, e := graphic(stream); !errors.Is(e, ErrMissing) {
			return f, e
		}
	}
	if page["Annots"] != nil {
		if f, e := annotations(pdf, page); !errors.Is(e, ErrMissing) {
			return f, e
		}
	}
	// LaTeXiT 2.16.6 can append unreferenced LEE objects outside the page tree.
	if f, e := lee(data); !errors.Is(e, ErrMissing) {
		return f, e
	}
	if f, e := xmlData(data); !errors.Is(e, ErrMissing) {
		return f, e
	}
	catalog, _ := pdf.Catalog()
	for _, d := range []types.Dict{page, catalog} {
		if d["Metadata"] == nil {
			continue
		}
		sd, _, e := pdf.DereferenceStreamDict(d["Metadata"])
		if e != nil || sd == nil || sd.DecodeWithLimit(maxEnvelope) != nil {
			continue
		}
		if f, e := xmlData(sd.Content); !errors.Is(e, ErrMissing) {
			return f, e
		}
	}
	return Formula{}, ErrMissing
}

func readError(err error) error {
	if errors.Is(err, filter.ErrDecodeLimitExceeded) || errors.Is(err, model.ErrMaxRecursionDepthExceeded) {
		return ErrLimit
	}
	return ErrPDF
}

func annotations(pdf *model.Context, page types.Dict) (Formula, error) {
	list, err := pdf.DereferenceArray(page["Annots"])
	if err != nil {
		return Formula{}, ErrPDF
	}
	if len(list) > 128 {
		return Formula{}, ErrLimit
	}
	for _, obj := range list {
		a, err := pdf.DereferenceDict(obj)
		if err != nil || a["T"] == nil {
			continue
		}
		author, _ := pdf.DereferenceText(a["T"])
		if author != "fr.chachatelier.pierre.LaTeXiT" {
			continue
		}
		s, err := pdf.DereferenceText(a["Contents"])
		if err != nil {
			return Formula{}, ErrCorrupt
		}
		if len(s) > maxEnvelope {
			return Formula{}, ErrLimit
		}
		data, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return Formula{}, ErrCorrupt
		}
		return annotation(data)
	}
	return Formula{}, ErrMissing
}

func xmlData(data []byte) (Formula, error) {
	for {
		_, tail, ok := bytes.Cut(data, []byte("<![CDATA["))
		if !ok {
			break
		}
		b, rest, ok := bytes.Cut(tail, []byte("]]>"))
		if !ok {
			break
		}
		data = rest
		if len(b) > maxEnvelope {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(string(b))
		if err == nil {
			if f, e := lee(decoded); !errors.Is(e, ErrMissing) {
				return f, e
			}
		}
	}
	return Formula{}, ErrMissing
}

// Quartz writes invisible Courier text in one or more literal strings. The
// Base64 alphabet and tag contain neither parentheses nor PDF escape bytes.
func graphic(stream []byte) (Formula, error) {
	if i := bytes.Index(stream, []byte(prefix)); i >= 0 {
		b := stream[i:]
		if j := bytes.Index(b, []byte("</latexit>")); j >= 0 {
			b = b[:j+len("</latexit>")]
			if len(b) > maxEnvelope {
				return Formula{}, ErrLimit
			}
			if !bytes.ContainsRune(b, ')') {
				return envelope(b)
			}
			var joined []byte
			for {
				part, tail, ok := bytes.Cut(b, []byte(")"))
				joined = append(joined, part...)
				if !ok {
					return envelope(joined)
				}
				_, b, ok = bytes.Cut(tail, []byte("("))
				if !ok {
					return Formula{}, ErrCorrupt
				}
			}
		}
		return Formula{}, ErrCorrupt
	}
	return curves(stream)
}

// Work on the original operands, before the 1e-6 graphics transformation.
// Collect consecutive cubic segments only after finding "<latex". A normal
// path, a random number or an unrelated PDF drawing cannot start an import.
func curves(stream []byte) (Formula, error) {
	var coords [6]byte
	var n int
	var path []byte
	for token := range bytes.FieldsSeq(stream) {
		if len(token) == 1 && token[0] == 'h' && len(path) > 0 {
			return envelope(bytes.TrimRight(path, "\x00"))
		}
		if len(token) == 1 && token[0] == 'c' && n == 6 {
			if len(path) != 0 || string(coords[:]) == "<latex" {
				if len(path)+6 > maxEnvelope {
					return Formula{}, ErrLimit
				}
				path = append(path, coords[:]...)
			}
			n = 0
			continue
		}
		if n < 6 && len(token) <= 16 && token[0] >= '0' && token[0] <= '9' {
			v, err := strconv.ParseFloat(string(token), 64)
			if err == nil && v >= 0 && v <= 127 && v == float64(byte(v)) {
				coords[n] = byte(v)
				n++
				continue
			}
		}
		if len(path) > 0 {
			return Formula{}, ErrCorrupt
		}
		n = 0
	}
	if len(path) > 0 {
		return Formula{}, ErrCorrupt
	}
	return Formula{}, ErrMissing
}
