package tex

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/tiff"
)

// All bitmap formats use the same rasterization of the final physical page.
// Decode only the bounded PNG made by our local renderer, never imported images.
func (c Compiler) ExportBitmap(ctx context.Context, a Artifact, opts PDFOptions, dpi int, format string) ([]byte, error) {
	if format == "jpeg" {
		opts.WhiteBackground = true
	}
	data, err := c.ExportPNG(ctx, a, opts, dpi)
	if err != nil || format == "png" {
		return data, err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	var out bitmapBuffer
	switch format {
	case "jpeg":
		if err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 95}); err != nil {
			return nil, err
		}
		// Go writes SOI without a JFIF density marker.
		jfif := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x02\x01")
		for range 2 {
			jfif = binary.BigEndian.AppendUint16(jfif, uint16(dpi))
		}
		jfif = append(jfif, 0, 0)
		return append(jfif, out[2:]...), nil
	case "tiff":
		if err = tiff.Encode(&out, img, &tiff.Options{Compression: tiff.Deflate}); err != nil {
			return nil, err
		}
		if err = setTIFFDPI(out, dpi); err != nil {
			return nil, err
		}
		return out, nil
	default:
		return nil, errors.New("不支持的位图格式")
	}
}

// x/image/tiff writes a single little-endian IFD with fixed 72/1 resolution.
func setTIFFDPI(data []byte, dpi int) error {
	invalid := errors.New("无法设置 TIFF 分辨率")
	if len(data) < 8 || string(data[:4]) != "II*\x00" {
		return invalid
	}
	le := binary.LittleEndian
	start := int(le.Uint32(data[4:]))
	if start < 8 || start > len(data)-2 {
		return invalid
	}
	n := int(le.Uint16(data[start:]))
	if start+2+n*12 > len(data) {
		return invalid
	}
	changed := 0
	for i := 0; i < n; i++ {
		e := data[start+2+12*i:]
		tag := le.Uint16(e)
		if tag != 282 && tag != 283 {
			continue
		}
		off := int(le.Uint32(e[8:]))
		if le.Uint16(e[2:]) != 5 || off < 8 || off > len(data)-8 {
			return invalid
		}
		le.PutUint32(data[off:], uint32(dpi))
		le.PutUint32(data[off+4:], 1)
		changed++
	}
	if changed != 2 {
		return invalid
	}
	return nil
}
