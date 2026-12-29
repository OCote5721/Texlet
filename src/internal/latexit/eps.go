package latexit

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
)

// The optional preview is a separate DSC comment in the non-executable header.
// The source archive remains unchanged for older readers.
const epsMarker = "%%TeXletPreviewPDF: "
const maxEPSPreview = 8 << 20

func AddEPSPreview(eps, pdf []byte) ([]byte, error) {
	at := bytes.Index(eps, []byte("%%EndComments"))
	if at < 0 || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, ErrCorrupt
	}
	if len(pdf) > maxEPSPreview {
		return nil, ErrLimit
	}
	encoded := base64.StdEncoding.EncodeToString(pdf)
	var b bytes.Buffer
	b.Write(eps[:at])
	b.WriteString(epsMarker)
	for len(encoded) > 200 {
		b.WriteString(encoded[:200])
		b.WriteString("\n%%+ ")
		encoded = encoded[200:]
	}
	b.WriteString(encoded)
	b.WriteByte('\n')
	b.Write(eps[at:])
	if b.Len() > MaxFile {
		return nil, ErrLimit
	}
	return b.Bytes(), nil
}

// EPSPreview only extracts a bounded single-page PDF. Never pass PostScript
// to a renderer, even if the preview is missing or malformed.
func EPSPreview(ctx context.Context, data []byte) ([]byte, PageInfo) {
	empty := PageInfo{}
	if len(data) > MaxFile || !bytes.HasPrefix(data, []byte("%!PS-Adobe-")) {
		return nil, empty
	}
	header, _, ok := bytes.Cut(data, []byte("%%EndComments"))
	if !ok {
		return nil, empty
	}
	_, rest, ok := bytes.Cut(header, []byte("\n"+epsMarker))
	if !ok {
		return nil, empty
	}
	var encoded []byte
	for {
		line, tail, _ := bytes.Cut(rest, []byte("\n"))
		line = bytes.TrimSuffix(line, []byte("\r"))
		if len(line) == 0 || len(line) > 200 || len(encoded)+len(line) > base64.StdEncoding.EncodedLen(maxEPSPreview) {
			return nil, empty
		}
		encoded = append(encoded, line...)
		rest, ok = bytes.CutPrefix(tail, []byte("%%+ "))
		if !ok {
			break
		}
	}
	pdf, err := base64.StdEncoding.Strict().DecodeString(string(encoded))
	if err != nil || len(pdf) > maxEPSPreview || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, empty
	}
	var page PageInfo
	_, err = ReadWithPage(ctx, pdf, &page)
	if !errors.Is(err, ErrMissing) || page.Width <= 0 || page.Height <= 0 {
		return nil, empty
	}
	return pdf, page
}
