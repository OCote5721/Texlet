// Package latexit recovers editable formula data. It does not render PDFs,
// execute TeX, or use application settings supplied by a document.
package latexit

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"texlet.local/app/internal/formulaid"

	"golang.org/x/text/encoding/charmap"
)

const (
	MaxFile     = 32 << 20
	maxPayload  = 1 << 20
	maxEnvelope = 2 << 20
)

var (
	ErrMissing     = errors.New("文件中没有可恢复的 LaTeXiT 源码")
	ErrCorrupt     = errors.New("LaTeXiT 公式数据损坏或不完整")
	ErrLimit       = errors.New("文件或公式数据超过读取限制")
	ErrPDF         = errors.New("请提供未加密的单页公式 PDF")
	ErrUnsupported = errors.New("暂不支持此公式的模式、字号或颜色")
)

// Title, baseline and background are retained for future round trips. The
// current editor only sets the foreground colour and point size.
type Formula struct {
	FormulaID  string  `json:"formulaID,omitempty"`
	Body       string  `json:"body"`
	Preamble   string  `json:"preamble"`
	Mode       string  `json:"mode"`
	Size       float64 `json:"size"`
	Color      string  `json:"color"`
	Title      string  `json:"title"`
	Baseline   float64 `json:"baseline"`
	Background string  `json:"background"`
}

func numeric(v any) (float64, bool) {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case uint64:
		f = float64(x)
	case string:
		n, err := strconv.ParseFloat(x, 64)
		if err != nil {
			return 0, false
		}
		f = n
	default:
		return 0, false
	}
	return f, !math.IsNaN(f) && !math.IsInf(f, 0)
}

func rgb(s string) (string, bool) {
	parts := strings.Fields(strings.TrimRight(s, "\x00"))
	if len(parts) < 1 || len(parts) > 4 {
		return "", false
	}
	var c [4]int
	for i, p := range parts {
		v, ok := numeric(p)
		if !ok || v < 0 || v > 1 {
			return "", false
		}
		c[i] = int(math.Round(v * 255))
	}
	if len(parts) < 3 {
		c[1], c[2] = c[0], c[0]
	}
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2]), true
}

var modes = [...]string{"Display", "Inline", "Text", "Text", "Align", "Auto"}

func formula(d dict) (Formula, error) {
	body, ok := d["source"].(string)
	pre, hasPre := d["preamble"].(string)
	if !ok || !hasPre || strings.TrimSpace(body) == "" || !utf8.ValidString(body) || !utf8.ValidString(pre) || strings.ContainsRune(body, 0) || strings.ContainsRune(pre, 0) {
		return Formula{}, ErrCorrupt
	}
	if len(body)+len(pre) > maxPayload {
		return Formula{}, ErrLimit
	}
	f := Formula{Body: body, Preamble: pre}
	if id, ok := d["texletFormulaID"].(string); ok && formulaid.Valid(id) {
		f.FormulaID = id
	}
	mode := d["type"]
	if mode == nil {
		mode = d["mode"]
	}
	n, ok := numeric(mode)
	if !ok || n < 0 || n >= float64(len(modes)) || math.Trunc(n) != n {
		return Formula{}, ErrUnsupported
	}
	f.Mode = modes[int(n)]
	if n == 3 {
		f.Body = "\\begin{eqnarray*}\n" + body + "\n\\end{eqnarray*}"
	}
	f.Size, ok = numeric(d["magnification"])
	if !ok || f.Size < 1 || f.Size > 512 {
		return Formula{}, ErrUnsupported
	}
	color, _ := d["color"].(string)
	f.Color, ok = rgb(color)
	if !ok {
		return Formula{}, ErrUnsupported
	}
	f.Title, _ = d["title"].(string)
	f.Baseline, _ = numeric(d["baseline"])
	if bg, ok := d["bkColor"].(string); ok {
		f.Background, _ = rgb(bg)
		if parts := strings.Fields(bg); len(parts) == 4 || len(parts) == 2 {
			if alpha, valid := numeric(parts[len(parts)-1]); valid && alpha == 0 {
				f.Background = ""
			}
		}
	}
	return f, nil
}

const prefix = `<latexit sha1_base64="`

func envelope(tag []byte) (Formula, error) {
	if len(tag) > maxEnvelope {
		return Formula{}, ErrLimit
	}
	rest, ok := bytes.CutPrefix(tag, []byte(prefix))
	checksum, content, sep := bytes.Cut(rest, []byte(`">`))
	encoded, end := bytes.CutSuffix(content, []byte("</latexit>"))
	if !ok || !sep || !end {
		return Formula{}, ErrCorrupt
	}
	// LaTeXiT 2.16.6 checks the encoded text, not the compressed bytes.
	digest := sha1.Sum(encoded)
	if base64.StdEncoding.EncodeToString(digest[:]) != string(checksum) {
		return Formula{}, ErrCorrupt
	}
	data, err := unpack(encoded)
	if err != nil {
		return Formula{}, err
	}
	d, err := plist(data)
	if err != nil {
		return Formula{}, err
	}
	return formula(d)
}

// PDF envelopes and bitmap UserComment share the same size-prefixed zlib stream.
func unpack(encoded []byte) ([]byte, error) {
	if len(encoded) > maxEnvelope {
		return nil, ErrLimit
	}
	packed, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil || len(packed) < 6 {
		return nil, ErrCorrupt
	}
	size := int64(binary.BigEndian.Uint32(packed))
	if size > maxPayload {
		return nil, ErrLimit
	}
	zr, err := zlib.NewReader(bytes.NewReader(packed[4:]))
	if err != nil {
		return nil, ErrCorrupt
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, size+1))
	if err != nil || int64(len(data)) != size {
		return nil, ErrCorrupt
	}
	return data, nil
}

// LEE dictionaries use paired sentinels. Always prefer the percent-encoded
// UTF-8 fields: the MacRoman fallback replaces non-Latin text with '?'.
func lee(b []byte) (Formula, error) {
	if !bytes.Contains(b, []byte("/EscapedSubject (ESannoes")) && !bytes.Contains(b, []byte("/Subject (ESannot")) {
		return Formula{}, ErrMissing
	}
	d := dict{}
	for _, field := range []struct{ name, key, mark string }{
		{"preamble", "EscapedPreamble", "ESannoep"}, {"source", "EscapedSubject", "ESannoes"},
		{"preamble", "Preamble", "ESannop"}, {"source", "Subject", "ESannot"},
		{"type", "Type", "EEtype"}, {"color", "Color", "EEcol"}, {"bkColor", "BKColor", "EEbkc"},
		{"title", "Title", "EEtitle"}, {"magnification", "Magnification", "EEmag"}, {"baseline", "Baseline", "EEbas"},
	} {
		if d[field.name] != nil {
			continue
		}
		_, tail, found := bytes.Cut(b, []byte("/"+field.key+" ("+field.mark))
		if !found {
			continue
		}
		v, _, found := bytes.Cut(tail, []byte(field.mark+"end)"))
		if !found {
			return Formula{}, ErrCorrupt
		}
		if len(v) > maxEnvelope {
			return Formula{}, ErrLimit
		}
		s := string(v)
		if strings.HasPrefix(field.key, "Escaped") {
			unescaped, err := url.PathUnescape(s)
			if err != nil {
				return Formula{}, ErrCorrupt
			}
			s = unescaped
		} else if field.key == "Preamble" || field.key == "Subject" {
			s, _ = charmap.Macintosh.NewDecoder().String(s)
			s = strings.NewReplacer("ESslash", "\\", "ESleftbrack", "{", "ESrightbrack", "}", "ESdollar", "$").Replace(s)
		}
		d[field.name] = s
	}
	return formula(d)
}
