package tex

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const svgNS = "http://www.w3.org/2000/svg"

var (
	svgID        = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_.-]{0,127}$")
	svgPaint     = regexp.MustCompile("^(none|black|white|transparent|currentColor|#[0-9a-fA-F]{3,8}|rgba?\\([0-9.,% +\\-]+\\))$")
	svgPath      = regexp.MustCompile("^[MmZzLlHhVvCcSsQqTtAaEe0-9.,+\\-\\s]+$")
	svgNumbers   = regexp.MustCompile("^[0-9.,eE+\\-\\s]+$")
	svgTransform = regexp.MustCompile("^((matrix|translate|rotate|scale|skewX|skewY)\\([0-9.,eE+\\-\\s]+\\)[,\\s]*)+$")
)

func svgLength(s string) float64 {
	scale := 0.75 // unitless and CSS px, converted to PDF points
	for unit, factor := range map[string]float64{"pt": 1, "px": 0.75, "in": 72, "cm": 72 / 2.54, "mm": 72 / 25.4} {
		if strings.HasSuffix(s, unit) {
			s, scale = strings.TrimSuffix(s, unit), factor
			break
		}
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || !(n > 0) {
		return 0
	}
	return n * scale
}

func svgSize(attrs []xml.Attr) (float64, float64) {
	var w, h, vw, vh float64
	for _, a := range attrs {
		switch a.Name.Local {
		case "width":
			w = svgLength(a.Value)
			if w == 0 {
				return 0, 0
			}
		case "height":
			h = svgLength(a.Value)
			if h == 0 {
				return 0, 0
			}
		case "viewBox":
			if len(a.Value) > 256 {
				return 0, 0
			}
			parts := strings.Fields(strings.ReplaceAll(a.Value, ",", " "))
			if len(parts) != 4 || !svgNumbers.MatchString(a.Value) {
				return 0, 0
			}
			var box [4]float64
			for i, p := range parts {
				v, err := strconv.ParseFloat(p, 64)
				if err != nil || math.Abs(v) > 1e7 {
					return 0, 0
				}
				box[i] = v
			}
			vw, vh = box[2], box[3]
			if vw <= 0 || vh <= 0 {
				return 0, 0
			}
		}
	}
	if vw > 0 {
		switch {
		case w == 0 && h == 0:
			w, h = vw*.75, vh*.75
		case w == 0:
			w = h * vw / vh
		case h == 0:
			h = w * vh / vw
		}
	}
	if !(w > 0 && h > 0 && w <= 14400 && h <= 14400) {
		return 0, 0
	}
	return w, h
}

// A reference counts its whole target, including other references. Pending
// targets have no kind and cannot be used. This also excludes cycles.
type svgTarget struct {
	kind string
	cost int64
}
type svgBudget struct {
	ids    map[string]svgTarget
	reused int64
}

func (b *svgBudget) reference(id, kind string) bool {
	target := b.ids[id]
	if target.kind != kind {
		return false
	}
	b.reused += target.cost
	return b.reused <= 16<<20
}

func (b *svgBudget) attribute(key, value string) bool {
	switch key {
	case "d":
		return svgPath.MatchString(value)
	case "fill", "stroke", "color":
		return svgPaint.MatchString(value)
	case "transform":
		return len(value) <= 2048 && svgTransform.MatchString(value)
	case "clip-path":
		return strings.HasPrefix(value, "url(#") && strings.HasSuffix(value, ")") && b.reference(value[5:len(value)-1], "clipPath")
	case "href":
		return strings.HasPrefix(value, "#") && b.reference(value[1:], "path")
	case "fill-rule", "clip-rule":
		return value == "nonzero" || value == "evenodd"
	case "stroke-linecap":
		return value == "butt" || value == "round" || value == "square"
	case "stroke-linejoin":
		return value == "round" || value == "miter" || value == "bevel"
	case "x", "y", "x1", "y1", "x2", "y2", "cx", "cy", "r", "rx", "ry", "width", "height", "points", "opacity", "fill-opacity", "stroke-opacity", "stroke-width", "stroke-miterlimit", "stroke-dasharray", "stroke-dashoffset":
		return svgNumbers.MatchString(value)
	}
	return false
}

func (b *svgBudget) attributes(t *xml.StartElement) (string, bool) {
	name := t.Name.Local
	id := ""
	attrs := make([]xml.Attr, 0, len(t.Attr))
	seen := map[string]bool{}
	for _, a := range t.Attr {
		key, val := a.Name.Local, a.Value
		if a.Name.Space == "xmlns" && key == "xlink" && val == "http://www.w3.org/1999/xlink" {
			continue
		}
		if a.Name.Space == "http://www.w3.org/1999/xlink" && key == "href" {
			a.Name.Space = ""
		}
		if a.Name.Space != "" || seen[key] {
			return "", false
		}
		seen[key] = true
		switch {
		case key == "xmlns" && val == svgNS:
		case name == "svg" && (key == "width" || key == "height" || key == "viewBox"):
		case name == "svg" && key == "version" && val == "1.1":
		case key == "id" && svgID.MatchString(val):
			if _, exists := b.ids[val]; exists {
				return "", false
			}
			id = val
			b.ids[id] = svgTarget{}
		default:
			if (key == "href" && name != "use") || !b.attribute(key, val) {
				return "", false
			}
		}
		attrs = append(attrs, a)
	}
	if (name == "use" && !seen["href"]) || (name == "path" && !seen["d"]) {
		return "", false
	}

	t.Attr = attrs
	return id, true
}

// SVGPreview rebuilds the path/shape subset used by outlined formula exports.
// Local references may only target completed paths or clips. Never load a
// document, stylesheet, font, embedded image or external resource.
func SVGPreview(data []byte) (image []byte, width, height float64) {
	if len(data) > 8<<20 {
		return nil, 0, 0
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	budget := svgBudget{ids: map[string]svgTarget{}}
	type frame struct {
		id    string
		start int64
	}
	var stack []frame
	nodes, visible, hidden := 0, false, 0
	for {
		start := dec.InputOffset() + budget.reused
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, 0
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if nodes != 0 || t.Target != "xml" {
				return nil, 0, 0
			}
			continue
		case xml.Comment:
			continue
		case xml.CharData:
			if len(bytes.TrimSpace(t)) != 0 {
				return nil, 0, 0
			}
			continue
		case xml.StartElement:
			name := t.Name.Local
			if t.Name.Space != svgNS || nodes >= 32768 || len(stack) >= 64 || len(t.Attr) > 48 {
				return nil, 0, 0
			}
			if len(stack) == 0 {
				if name != "svg" || nodes != 0 {
					return nil, 0, 0
				}
				width, height = svgSize(t.Attr)
				if width == 0 {
					return nil, 0, 0
				}
			} else {
				switch name {
				case "g":
				case "defs", "clipPath":
					hidden++
				case "path", "use", "rect", "line", "polyline", "polygon", "circle", "ellipse":
					if hidden == 0 {
						visible = true
					}
				default:
					return nil, 0, 0
				}
			}
			nodes++
			id, ok := budget.attributes(&t)
			if !ok {
				return nil, 0, 0
			}
			stack = append(stack, frame{id, start})
			t.Name.Space = ""
			tok = t
		case xml.EndElement:
			entry := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if entry.id != "" {
				budget.ids[entry.id] = svgTarget{t.Name.Local, dec.InputOffset() + budget.reused - entry.start}
			}
			if t.Name.Local == "defs" || t.Name.Local == "clipPath" {
				hidden--
			}
			t.Name.Space = ""
			tok = t
		default:
			return nil, 0, 0
		}
		if enc.EncodeToken(tok) != nil {
			return nil, 0, 0
		}
	}
	if !visible || len(stack) != 0 || enc.Flush() != nil {
		return nil, 0, 0
	}
	return out.Bytes(), width, height
}
