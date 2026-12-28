package latexit

import (
	"bytes"
	"strings"
)

// LaTeXiT 2.16.6 LaTeXProcessor.annotateData inserts a keyed archive in an
// XML comment. EPS has no corresponding reader there, so use a private DSC
// comment with short continuation lines, outside the executable content.
func EmbedMarkup(data []byte, f Formula, format string) ([]byte, error) {
	encoded, err := bitmapArchive(f)
	if err != nil {
		return nil, err
	}
	var at int
	var comment strings.Builder
	switch format {
	case "eps":
		at = bytes.Index(data, []byte("%%EndComments"))
		if at < 0 {
			return nil, ErrCorrupt
		}
		comment.WriteString("%%TeXletSource: ")
		for len(encoded) > 200 {
			comment.WriteString(encoded[:200])
			comment.WriteString("\n%%+ ")
			encoded = encoded[200:]
		}
		comment.WriteString(encoded + "\n")
	case "svg", "mathml":
		tag := "<svg "
		if format == "mathml" {
			tag = "<blockquote"
		}
		start := bytes.Index(data, []byte(tag))
		if start < 0 {
			return nil, ErrCorrupt
		}
		end := bytes.IndexByte(data[start:], '>')
		if end < 0 {
			return nil, ErrCorrupt
		}
		at = start + end + 1
		comment.WriteString("<!--latexit:" + encoded + "-->")
	default:
		return nil, ErrUnsupported
	}
	if len(data)+comment.Len() > MaxFile {
		return nil, ErrLimit
	}
	out := make([]byte, 0, len(data)+comment.Len())
	out = append(out, data[:at]...)
	out = append(out, comment.String()...)
	return append(out, data[at:]...), nil
}

func readMarkup(data []byte) (Formula, error) {
	// Never load XML, external resources, HTML, or PostScript into a renderer.
	if bytes.HasPrefix(data, []byte("%!PS-Adobe-")) {
		header, _, ok := bytes.Cut(data, []byte("%%EndComments"))
		if !ok {
			return Formula{}, ErrMissing
		}
		_, rest, ok := bytes.Cut(header, []byte("\n%%TeXletSource: "))
		if !ok {
			return Formula{}, ErrMissing
		}
		var encoded []byte
		for {
			line, tail, _ := bytes.Cut(rest, []byte("\n"))
			line = bytes.TrimSuffix(line, []byte("\r"))
			if len(line) == 0 || len(line) > 200 || len(encoded)+len(line) > maxEnvelope {
				return Formula{}, ErrCorrupt
			}
			encoded = append(encoded, line...)
			rest, ok = bytes.CutPrefix(tail, []byte("%%+ "))
			if !ok {
				break
			}
		}
		return bitmapFormula(encoded)
	}
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(data) == 0 || data[0] != '<' {
		return Formula{}, ErrPDF
	}
	prefix, rest, ok := bytes.Cut(data, []byte("<!--latexit:"))
	if !bytes.Contains(prefix, []byte("<svg")) && !bytes.Contains(prefix, []byte("<blockquote")) {
		return Formula{}, ErrPDF
	}
	if !ok {
		return Formula{}, ErrMissing
	}
	encoded, _, ok := bytes.Cut(rest, []byte("-->"))
	if !ok {
		return Formula{}, ErrCorrupt
	}
	return bitmapFormula(encoded)
}
