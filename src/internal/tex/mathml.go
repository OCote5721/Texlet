package tex

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// Re-encode presentation MathML from the WebView. Do not pass through raw
// HTML, URL-bearing attributes, annotation nodes, directives or foreign markup.
func MathDocument(markup string) ([]byte, error) {
	invalid := errors.New("MathML 转换结果无效，请检查公式或改用 SVG")
	if len(markup) == 0 || len(markup) > 2<<20 {
		return nil, invalid
	}
	const ns = "http://www.w3.org/1998/Math/MathML"
	const elements = " semantics mrow mstyle mi mn mo mtext mspace ms mfrac msqrt mroot mpadded mphantom mfenced menclose msub msup msubsup munder mover munderover mmultiscripts mprescripts none mtable mtr mtd mlabeledtr "
	const attributes = " display mathvariant mathsize mathcolor mathbackground displaystyle scriptlevel stretchy symmetric fence separator form largeop movablelimits accent accentunder maxsize minsize width height depth lspace rspace voffset linethickness notation rowspacing columnspacing columnalign rowalign columnlines rowlines align columnwidth scriptminsize "
	dec := xml.NewDecoder(strings.NewReader(markup))
	var out bytes.Buffer
	out.WriteString("<!doctype html><html><head><meta charset=\"utf-8\"><title>TeXlet</title></head><body><blockquote>")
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
			for _, a := range t.Attr {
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
	out.WriteString("</blockquote></body></html>")
	return out.Bytes(), nil
}
