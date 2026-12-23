package latexit

import (
	"encoding/binary"
	"math"
	"unicode/utf16"
	"unicode/utf8"
)

// Read only the binary plist primitives used by LaTeXiT. Never instantiate
// archive classes. Bound the object table, depth and total expanded data,
// including repeated references to the same object.
type dict = map[string]any
type uid uint64
type plistReader struct {
	data          []byte
	offsets       []int
	refSize       int
	budget, nodes int
}

func number(b []byte) uint64 {
	var n uint64
	for _, v := range b {
		n = n<<8 | uint64(v)
	}
	return n
}

func plist(b []byte) (dict, error) {
	if len(b) < 41 || string(b[:8]) != "bplist00" {
		return nil, ErrCorrupt
	}
	t := b[len(b)-32:]
	width, ref := int(t[6]), int(t[7])
	count, root, table := number(t[8:16]), number(t[16:24]), number(t[24:])
	if count > 4096 {
		return nil, ErrLimit
	}
	if width < 1 || width > 8 || ref < 1 || ref > 8 || root >= count || table < 8 || table > uint64(len(b)-32) || table+count*uint64(width) > uint64(len(b)-32) {
		return nil, ErrCorrupt
	}
	r := plistReader{data: b[:table], refSize: ref, budget: 2 * maxPayload, nodes: 8192}
	for i := int(table); i < int(table)+int(count)*width; i += width {
		off := number(b[i : i+width])
		if off < 8 || off >= table {
			return nil, ErrCorrupt
		}
		r.offsets = append(r.offsets, int(off))
	}
	v, err := r.object(root, 0)
	if err != nil {
		return nil, err
	}
	d, ok := v.(dict)
	if !ok {
		return nil, ErrCorrupt
	}
	return d, nil
}

func (r *plistReader) object(id uint64, depth int) (any, error) {
	if id >= uint64(len(r.offsets)) {
		return nil, ErrCorrupt
	}
	r.nodes--
	if depth > 12 || r.nodes < 0 {
		return nil, ErrLimit
	}
	b := r.data[r.offsets[id]:]
	kind, n := b[0]>>4, int(b[0]&15)
	b = b[1:]
	switch kind {
	case 0:
		if n == 8 || n == 9 {
			return n == 9, nil
		}
		return nil, ErrCorrupt
	case 1, 2, 3:
		n = 1 << n
	case 8:
		n++
	default:
		if n == 15 {
			if len(b) == 0 || b[0] < 0x10 || b[0] > 0x13 {
				return nil, ErrCorrupt
			}
			w := 1 << (b[0] & 15)
			if len(b) < 1+w {
				return nil, ErrCorrupt
			}
			size := number(b[1 : 1+w])
			if size > maxPayload {
				return nil, ErrLimit
			}
			n = int(size)
			b = b[1+w:]
		}
	}
	length := n
	switch kind {
	case 6:
		length *= 2
	case 10, 13:
		if n > 1024 {
			return nil, ErrLimit
		}
		length *= r.refSize
		if kind == 13 {
			length *= 2
		}
	}
	if length > len(b) {
		return nil, ErrCorrupt
	}
	r.budget -= length
	if r.budget < 0 {
		return nil, ErrLimit
	}
	b = b[:length]
	switch kind {
	case 1:
		if n <= 8 {
			return number(b), nil
		}
	case 2, 3:
		if n == 8 {
			return math.Float64frombits(number(b)), nil
		}
		if n == 4 {
			return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
		}
	case 4:
		return b, nil
	case 5, 7:
		if utf8.Valid(b) {
			return string(b), nil
		}
	case 6:
		words := make([]uint16, n)
		for i := range words {
			words[i] = binary.BigEndian.Uint16(b[2*i:])
		}
		// Reject unpaired surrogates instead of silently changing source text.
		for i := 0; i < len(words); i++ {
			if utf16.IsSurrogate(rune(words[i])) {
				if i+1 == len(words) || utf16.DecodeRune(rune(words[i]), rune(words[i+1])) == utf8.RuneError {
					return nil, ErrCorrupt
				}
				i++
			}
		}
		return string(utf16.Decode(words)), nil
	case 8:
		if n <= 8 {
			return uid(number(b)), nil
		}
	case 10, 13:
		children := make([]any, length/r.refSize)
		for i := range children {
			child, err := r.object(number(b[i*r.refSize:(i+1)*r.refSize]), depth+1)
			if err != nil {
				return nil, err
			}
			children[i] = child
		}
		if kind == 10 {
			return children, nil
		}
		d := dict{}
		for i := range n {
			k, ok := children[i].(string)
			if !ok || len(k) > 256 || d[k] != nil {
				return nil, ErrCorrupt
			}
			d[k] = children[i+n]
		}
		return d, nil
	}
	return nil, ErrCorrupt
}

// Historical annotations contain an NSKeyedArchiver dictionary with UIDs.
// Only follow references for an explicit set of primitive fields.
func archiveRoot(b []byte) (dict, []any, error) {
	d, err := plist(b)
	if err != nil {
		return nil, nil, err
	}
	objects, _ := d["$objects"].([]any)
	top, _ := d["$top"].(dict)
	root, _ := lookup(objects, top["root"]).(dict)
	if d["$archiver"] != "NSKeyedArchiver" || root == nil {
		return nil, nil, ErrCorrupt
	}
	return root, objects, nil
}

func lookup(objects []any, ref any) any {
	index, ok := ref.(uid)
	if !ok || uint64(index) >= uint64(len(objects)) {
		return nil
	}
	return objects[index]
}

func annotation(b []byte) (Formula, error) {
	root, objects, err := archiveRoot(b)
	if err != nil {
		return Formula{}, err
	}
	keys, _ := root["NS.keys"].([]any)
	vals, _ := root["NS.objects"].([]any)
	if len(keys) != len(vals) {
		return Formula{}, ErrCorrupt
	}
	d := dict{}
	for i, ref := range keys {
		key, _ := lookup(objects, ref).(string)
		switch key {
		case "source", "preamble", "mode", "magnification", "color", "baseline", "title":
			v := lookup(objects, vals[i])
			if a, ok := v.(dict); ok {
				if key == "color" {
					v = a["NS.data"]
				} else {
					v = a["NS.string"]
				}
			}
			d[key] = v
		}
	}
	if b, ok := d["color"].([]byte); ok {
		color, _, err := archiveRoot(b)
		if err != nil {
			return Formula{}, err
		}
		if rgb, ok := color["NSRGB"].([]byte); ok {
			d["color"] = string(rgb)
		} else if white, ok := color["NSWhite"].([]byte); ok {
			d["color"] = string(white)
		}
	}
	return formula(d)
}
