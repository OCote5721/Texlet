package latexit

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"strings"
)

const jpegEXIF = "Exif\x00\x00"

func readJPEG(ctx context.Context, b []byte) (Formula, error) {
	// Read only the marker stream before the first scan. No pixel decoding.
	b = b[2:]
	var exif []byte
	for count := 0; len(b) > 0; count++ {
		if err := ctx.Err(); err != nil {
			return Formula{}, err
		}
		if count >= 65536 {
			return Formula{}, ErrLimit
		}
		if b[0] != 0xff {
			return Formula{}, ErrCorrupt
		}
		for len(b) > 0 && b[0] == 0xff {
			b = b[1:]
		}
		if len(b) < 3 {
			return Formula{}, ErrCorrupt
		}
		marker := b[0]
		n := int(binary.BigEndian.Uint16(b[1:]))
		if n < 2 || n > len(b)-1 {
			return Formula{}, ErrCorrupt
		}
		if marker == 0xda {
			if exif == nil {
				return Formula{}, ErrMissing
			}
			return readEXIF(exif)
		}
		if marker == 0xe1 && bytes.HasPrefix(b[3:n+1], []byte(jpegEXIF)) {
			if exif != nil {
				return Formula{}, ErrCorrupt
			}
			exif = b[3+len(jpegEXIF) : n+1]
		}
		b = b[n+1:]
	}
	return Formula{}, ErrCorrupt
}

func readEXIF(b []byte) (Formula, error) {
	text, err := exifComment(b)
	if err != nil {
		return Formula{}, err
	}
	return bitmapFormula(text)
}

func addJPEGComment(data []byte, text string) ([]byte, error) {
	exif := exifData(text)
	size := 2 + len(jpegEXIF) + len(exif)
	if size > 65535 {
		return nil, errors.New("JPEG 的 EXIF 空间不足，请使用 PNG 或 TIFF")
	}
	// Keep JFIF first if present.
	off := 2
	if len(data) >= 6 && string(data[2:4]) == "\xff\xe0" {
		off = 4 + int(binary.BigEndian.Uint16(data[4:]))
		if off < 6 || off > len(data) {
			return nil, ErrCorrupt
		}
	}
	b := make([]byte, 0, len(data)+size+2)
	b = append(b, data[:off]...)
	b = append(b, 0xff, 0xe1)
	b = binary.BigEndian.AppendUint16(b, uint16(size))
	b = append(b, jpegEXIF...)
	b = append(b, exif...)
	return append(b, data[off:]...), nil
}

// The local TIFF writer uses absolute offsets. Append a replacement IFD0
// pointing at the original strips and rationals, plus the new ExifIFD.
func addTIFFComment(data []byte, text string) ([]byte, error) {
	if len(data) < 8 || string(data[:4]) != "II*\x00" {
		return nil, ErrCorrupt
	}
	le := binary.LittleEndian
	off := int(le.Uint32(data[4:]))
	if off < 8 || off > len(data)-2 {
		return nil, ErrCorrupt
	}
	n := int(le.Uint16(data[off:]))
	if n > 256 || off+2+n*12+4 > len(data) {
		return nil, ErrCorrupt
	}
	entries := data[off+2 : off+2+n*12]
	at := 0
	for at < len(entries) && le.Uint16(entries[at:]) < 0x8769 {
		at += 12
	}
	if at < len(entries) && le.Uint16(entries[at:]) == 0x8769 {
		return nil, ErrCorrupt
	}
	b := make([]byte, 0, len(data)+len(entries)+len(text)+48)
	b = append(b, data...)
	if len(b)%2 != 0 {
		b = append(b, 0)
	}
	le.PutUint32(b[4:], uint32(len(b)))
	exif := uint32(len(b) + 2 + len(entries) + 12 + 4)
	b = le.AppendUint16(b, uint16(n+1))
	b = append(b, entries[:at]...)
	b = append(b, 0x69, 0x87, 4, 0, 1, 0, 0, 0)
	b = le.AppendUint32(b, exif)
	b = append(b, entries[at:]...)
	b = le.AppendUint32(b, 0)
	b = le.AppendUint16(b, 1)
	b = append(b, 0x86, 0x92, 7, 0)
	b = le.AppendUint32(b, uint32(len(text)+8))
	b = le.AppendUint32(b, exif+18)
	b = le.AppendUint32(b, 0)
	b = append(b, asciiComment...)
	return append(b, text...), nil
}

// EmbedBitmap annotates a locally rendered bitmap and verifies it with the bounded reader.
func EmbedBitmap(ctx context.Context, data []byte, f Formula) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(data) > MaxFile {
		return nil, ErrLimit
	}
	text, err := bitmapArchive(f)
	if err != nil {
		return nil, err
	}
	var out []byte
	switch {
	case bytes.HasPrefix(data, []byte(pngSignature)):
		out, err = addPNGComment(data, text)
	case bytes.HasPrefix(data, []byte("\xff\xd8")):
		out, err = addJPEGComment(data, text)
	case bytes.HasPrefix(data, []byte("II*\x00")):
		out, err = addTIFFComment(data, text)
	default:
		return nil, ErrCorrupt
	}
	if err != nil {
		return nil, err
	}
	got, err := Read(ctx, out)
	if err != nil {
		return nil, err
	}
	f.Color = strings.ToLower(f.Color)
	if got != f {
		return nil, ErrCorrupt
	}
	return out, nil
}
