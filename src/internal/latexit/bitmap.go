package latexit

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"slices"
	"strings"

	bplist "howett.net/plist"
)

// LaTeXiT 2.16.6 initWithMetaData: wants attributed strings and NSColor,
// unlike the plain strings in the PDF envelope. No font, path or PDF is needed.
func bitmapArchive(f Formula) (string, error) {
	d, err := fields(f, "")
	if err != nil {
		return "", err
	}
	objects := []any{"$null", nil}
	add := func(v any) bplist.UID {
		objects = append(objects, v)
		return bplist.UID(len(objects) - 1)
	}
	class := func(name string) bplist.UID {
		return add(dict{"$classname": name, "$classes": []string{name, "NSObject"}})
	}
	dictionary, attributed, color := class("NSDictionary"), class("NSAttributedString"), class("NSColor")
	attrs := add(dict{"$class": dictionary, "NS.keys": []bplist.UID{}, "NS.objects": []bplist.UID{}})
	text := func(s string) dict { return dict{"$class": attributed, "NSString": add(s), "NSAttributes": attrs} }
	rgb := func(key string) dict {
		return dict{"$class": color, "NSColorSpace": 1, "NSRGB": []byte(d[key].(string) + "\x00")}
	}
	var keys, values []bplist.UID
	put := func(k string, v any) {
		keys = append(keys, add(k))
		values = append(values, add(v))
	}
	put("preamble", text(f.Preamble))
	put("sourceText", text(f.Body))
	put("mode", slices.Index(modes[:], f.Mode))
	put("magnification", f.Size)
	put("baseline", f.Baseline)
	put("color", rgb("color"))
	put("backgroundColor", rgb("bkColor"))
	put("title", f.Title)
	if f.FormulaID != "" {
		put("texletFormulaID", f.FormulaID)
	}
	objects[1] = dict{"$class": dictionary, "NS.keys": keys, "NS.objects": values}
	return pack(dict{"$archiver": "NSKeyedArchiver", "$version": 100000, "$top": dict{"root": bplist.UID(1)}, "$objects": objects})
}

func bitmapFormula(encoded []byte) (Formula, error) {
	raw, err := unpack(encoded)
	if err != nil {
		return Formula{}, err
	}
	root, objs, err := archiveRoot(raw)
	if err != nil {
		return Formula{}, err
	}
	keys, _ := root["NS.keys"].([]any)
	values, _ := root["NS.objects"].([]any)
	if len(keys) != len(values) {
		return Formula{}, ErrCorrupt
	}
	d := dict{}
	for i, ref := range keys {
		k, _ := lookup(objs, ref).(string)
		v := lookup(objs, values[i])
		obj, _ := v.(dict)
		switch k {
		case "preamble", "sourceText":
			if obj != nil {
				v = lookup(objs, obj["NSString"])
			}
			if k == "sourceText" {
				k = "source"
			}
		case "color", "backgroundColor":
			if k == "backgroundColor" {
				k = "bkColor"
			}
			b, ok := obj["NSRGB"].([]byte)
			if !ok {
				b, _ = obj["NSWhite"].([]byte)
			}
			v = strings.TrimRight(string(b), "\x00")
		case "mode", "magnification", "title", "baseline", "texletFormulaID":
		default:
			continue
		}
		if _, exists := d[k]; exists {
			return Formula{}, ErrCorrupt
		}
		d[k] = v
	}
	return formula(d)
}

const pngSignature = "\x89PNG\r\n\x1a\n"
const asciiComment = "ASCII\x00\x00\x00"

// A TIFF header, IFD0 pointing to ExifIFD, then Exif.UserComment (UNDEFINED).
func exifData(text string) []byte {
	be := binary.BigEndian
	b := []byte("MM\x00\x2a\x00\x00\x00\x08")
	entry := func(tag, kind uint16, count, value uint32) {
		b = be.AppendUint16(b, 1)
		b = be.AppendUint16(b, tag)
		b = be.AppendUint16(b, kind)
		b = be.AppendUint32(b, count)
		b = be.AppendUint32(b, value)
		b = be.AppendUint32(b, 0)
	}
	entry(0x8769, 4, 1, 26)
	entry(0x9286, 7, uint32(len(asciiComment)+len(text)), 44)
	b = append(b, asciiComment...)
	return append(b, text...)
}

// Visit just the two required directories. Never resolve arbitrary TIFF chains.
func exifComment(b []byte) ([]byte, error) {
	if len(b) < 8 {
		return nil, ErrCorrupt
	}
	var order binary.ByteOrder
	switch string(b[:4]) {
	case "MM\x00*":
		order = binary.BigEndian
	case "II*\x00":
		order = binary.LittleEndian
	default:
		return nil, ErrCorrupt
	}
	offset := uint64(order.Uint32(b[4:]))
	for _, tag := range []uint16{0x8769, 0x9286} {
		if offset < 8 || offset+2 > uint64(len(b)) {
			return nil, ErrCorrupt
		}
		dir := b[offset:]
		n := int(order.Uint16(dir))
		if 2+12*n+4 > len(dir) {
			return nil, ErrCorrupt
		}
		found := false
		for i := 0; i < n; i++ {
			e := dir[2+12*i:]
			if order.Uint16(e) != tag {
				continue
			}
			found = true
			kind, count := order.Uint16(e[2:]), uint64(order.Uint32(e[4:]))
			offset = uint64(order.Uint32(e[8:]))
			if tag == 0x8769 {
				if kind != 4 || count != 1 {
					return nil, ErrCorrupt
				}
				break
			}
			if count > maxEnvelope+8 {
				return nil, ErrLimit
			}
			if kind != 7 || offset+count > uint64(len(b)) {
				return nil, ErrCorrupt
			}
			text, ok := bytes.CutPrefix(b[offset:offset+count], []byte(asciiComment))
			if !ok {
				return nil, ErrMissing
			}
			return bytes.TrimRight(text, "\x00"), nil
		}
		if !found {
			return nil, ErrMissing
		}
	}
	return nil, ErrMissing
}

// Validate framing and checksums without inflating untrusted pixel data.
func readPNG(ctx context.Context, data []byte) (Formula, error) {
	b := data[len(pngSignature):]
	var exif []byte
	var pixels bool
	for index := 0; len(b) >= 12; index++ {
		if err := ctx.Err(); err != nil {
			return Formula{}, err
		}
		if index >= 65536 {
			return Formula{}, ErrLimit
		}
		n := int(binary.BigEndian.Uint32(b))
		if n < 0 || n > len(b)-12 || crc32.ChecksumIEEE(b[4:8+n]) != binary.BigEndian.Uint32(b[8+n:]) {
			return Formula{}, ErrCorrupt
		}
		kind := string(b[4:8])
		if index == 0 && kind != "IHDR" {
			return Formula{}, ErrCorrupt
		}
		switch kind {
		case "IHDR":
			if index != 0 || n != 13 {
				return Formula{}, ErrCorrupt
			}
		case "eXIf":
			if exif != nil {
				return Formula{}, ErrCorrupt
			}
			exif = b[8 : 8+n]
		case "IDAT":
			pixels = pixels || n > 0
		case "IEND":
			if n != 0 || len(b) != 12 || !pixels {
				return Formula{}, ErrCorrupt
			}
			if exif == nil {
				return Formula{}, ErrMissing
			}
			text, err := exifComment(exif)
			if err != nil {
				return Formula{}, err
			}
			return bitmapFormula(text)
		}
		b = b[12+n:]
	}
	return Formula{}, ErrCorrupt
}

// EmbedPNG inserts one ancillary chunk immediately after IHDR. Pixel and
// resolution chunks from the local renderer remain byte-for-byte unchanged.
func EmbedPNG(ctx context.Context, data []byte, f Formula) ([]byte, error) {
	if len(data) < 33 || !bytes.HasPrefix(data, []byte(pngSignature)) {
		return nil, ErrCorrupt
	}
	text, err := bitmapArchive(f)
	if err != nil {
		return nil, err
	}
	exif := exifData(text)
	if len(data)+12+len(exif) > MaxFile {
		return nil, ErrLimit
	}
	b := make([]byte, 0, len(data)+12+len(exif))
	b = append(b, data[:33]...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(exif)))
	b = append(b, "eXIf"...)
	b = append(b, exif...)
	b = binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(b[37:]))
	b = append(b, data[33:]...)
	got, err := Read(ctx, b)
	if err != nil {
		return nil, err
	}
	f.Color = strings.ToLower(f.Color)
	if got != f {
		return nil, ErrCorrupt
	}
	return b, nil
}
