package tex

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"
)

const mathHeader = "<!doctype html><html><head><meta charset=\"utf-8\"><title>TeXlet</title></head><body><blockquote>"
const mathFooter = "</blockquote></body></html>"

func MathDocument(markup string) ([]byte, error) {
	math, err := presentationMath(markup)
	if err != nil {
		return nil, err
	}
	return bytes.Join([][]byte{[]byte(mathHeader), math, []byte(mathFooter)}, nil), nil
}

// Match only inert wrappers. The original HTML is retained for same-format
// transfers, so reject extra content even outside the math element.
var mathWrapper = regexp.MustCompile(`^(?:<html>\s*)?(?:<body>\s*)?<blockquote(?: style="color:rgba\([0-9, .]+\);color:rgb\([0-9, ]+\);font-size:[0-9.]+pt;")?>$`)

func MathPreview(data []byte) string {
	prefix, rest, ok := bytes.Cut(data, []byte("<!--latexit:"))
	if !ok || len(prefix) > 1024 {
		return ""
	}
	_, rest, ok = bytes.Cut(rest, []byte("-->"))
	if !ok {
		return ""
	}
	start := string(bytes.TrimSpace(prefix))
	end := mathFooter
	if start != mathHeader {
		if !mathWrapper.MatchString(start) {
			return ""
		}
		end = "</blockquote>"
		if strings.Contains(start, "<body>") {
			end += "</body>"
		}
		if strings.HasPrefix(start, "<html>") {
			end += "</html>"
		}
	}
	raw, ok := bytes.CutSuffix(bytes.TrimSpace(rest), []byte(end))
	if !ok {
		return ""
	}
	math, err := presentationMath(string(bytes.TrimSpace(raw)))
	if err != nil {
		return ""
	}
	return string(math)
}

// Re-encode presentation MathML from the WebView. Do not pass through raw
// HTML, URL-bearing attributes, annotation nodes, directives or foreign markup.
func presentationMath(markup string) ([]byte, error) {
	invalid := errors.New("MathML 转换结果无效，请检查公式或改用 SVG")
	if len(markup) == 0 || len(markup) > 2<<20 {
		return nil, invalid
	}
	const ns = "http://www.w3.org/1998/Math/MathML"
	const elements = " semantics mrow mstyle mi mn mo mtext mspace ms mfrac msqrt mroot mpadded mphantom mfenced menclose msub msup msubsup munder mover munderover mmultiscripts mprescripts none mtable mtr mtd mlabeledtr "
	const attributes = " display mathvariant mathsize mathcolor mathbackground displaystyle scriptlevel stretchy symmetric fence separator form largeop movablelimits accent accentunder maxsize minsize width height depth lspace rspace voffset linethickness notation rowspacing columnspacing columnalign rowalign columnlines rowlines align columnwidth scriptminsize "
	dec := xml.NewDecoder(strings.NewReader(markup))
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	depth, nodes := 0, 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, invalid
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if t.Name.Space != ns || depth >= 128 || nodes >= 65536 || len(t.Attr) > 32 {
				return nil, invalid
			}
			if depth == 0 {
				if name != "math" || nodes != 0 {
					return nil, invalid
				}
			} else if !strings.Contains(elements, " "+name+" ") {
				return nil, invalid
			}
			seen := map[string]bool{}
			for _, a := range t.Attr {
				if seen[a.Name.Local] {
					return nil, invalid
				}
				seen[a.Name.Local] = true
				if depth == 0 && a.Name.Local == "xmlns" && a.Value == ns && a.Name.Space == "" {
					continue
				}
				if a.Name.Space != "" || !strings.Contains(attributes, " "+a.Name.Local+" ") || len(a.Value) > 4096 {
					return nil, invalid
				}
			}
			t.Name.Space = ""
			tok = t
			nodes++
			depth++
		case xml.EndElement:
			depth--
			t.Name.Space = ""
			tok = t
		case xml.CharData:
			if depth == 0 {
				return nil, invalid
			}
		default:
			return nil, invalid
		}
		if enc.EncodeToken(tok) != nil {
			return nil, invalid
		}
	}
	if nodes < 2 || depth != 0 || enc.Flush() != nil {
		return nil, invalid
	}
	return out.Bytes(), nil
}
