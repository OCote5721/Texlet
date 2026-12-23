package history

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"math"

	"golang.org/x/image/draw"
)

// Thumbnail only receives the trusted preview raster from a successful compile.
func Thumbnail(data []byte) string {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	w, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	scale := min(1, 640/w, 180/h)
	dst := image.NewRGBA(image.Rect(0, 0, max(1, int(math.Round(w*scale))), max(1, int(math.Round(h*scale)))))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	if png.Encode(&out, dst) != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(out.Bytes())
}
