package main

import "encoding/binary"

// Keep a 300 dpi export the same physical size as the original PDF at 100%.
// Missing/invalid density means one display point per pixel.
func bitmapPoints(b []byte, kind string, w, h int) (float64, float64) {
	x, y := bitmapDensity(b, kind)
	if x < 10 || x > 9600 || y < 10 || y > 9600 {
		return float64(w), float64(h)
	}
	return float64(w) * 72 / x, float64(h) * 72 / y
}

func bitmapDensity(b []byte, kind string) (float64, float64) {
	be := binary.BigEndian
	switch kind {
	case "png":
		for i := 8; i+12 <= len(b); {
			n := int(be.Uint32(b[i:]))
			if n > len(b)-i-12 {
				break
			}
			if n == 9 && string(b[i+4:i+8]) == "pHYs" && b[i+16] == 1 {
				return float64(be.Uint32(b[i+8:])) * .0254, float64(be.Uint32(b[i+12:])) * .0254
			}
			i += 12 + n
		}
	case "jpeg":
		if len(b) >= 18 && string(b[6:11]) == "JFIF\x00" && (b[13] == 1 || b[13] == 2) {
			unit := 1.0
			if b[13] == 2 {
				unit = 2.54
			}
			return float64(be.Uint16(b[14:])) * unit, float64(be.Uint16(b[16:])) * unit
		}
		// LaTeXiT can emit unitless JFIF plus physical resolution in EXIF.
		for i := 2; i+4 <= len(b) && b[i] == 0xff && b[i+1] != 0xda; {
			size := int(be.Uint16(b[i+2:]))
			if size < 2 || size > len(b)-i-2 {
				break
			}
			if b[i+1] == 0xe1 && size >= 8 && string(b[i+4:i+10]) == "Exif\x00\x00" {
				return tiffDensity(b[i+10 : i+2+size])
			}
			i += 2 + size
		}
	case "tiff":
		return tiffDensity(b)
	}
	return 0, 0
}

func tiffDensity(b []byte) (float64, float64) {
	if len(b) < 8 {
		return 0, 0
	}
	var order binary.ByteOrder = binary.BigEndian
	if string(b[:2]) == "II" {
		order = binary.LittleEndian
	}
	offset := int(order.Uint32(b[4:]))
	if offset < 0 || offset > len(b)-2 {
		return 0, 0
	}
	count := int(order.Uint16(b[offset:]))
	var dpi [2]float64
	unit := 1.0
	for i := offset + 2; count > 0 && i+12 <= len(b); i += 12 {
		count--
		tag := order.Uint16(b[i:])
		if tag == 296 {
			switch order.Uint16(b[i+8:]) {
			case 1:
				return 0, 0
			case 3:
				unit = 2.54
			}
		}
		if (tag == 282 || tag == 283) && order.Uint16(b[i+2:]) == 5 {
			pos := int(order.Uint32(b[i+8:]))
			if pos >= 0 && pos <= len(b)-8 && order.Uint32(b[pos+4:]) != 0 {
				dpi[tag-282] = float64(order.Uint32(b[pos:])) / float64(order.Uint32(b[pos+4:]))
			}
		}
	}
	return dpi[0] * unit, dpi[1] * unit
}
