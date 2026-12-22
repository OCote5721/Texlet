package tex

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// PDF operators, page bounds and baseline all use the same affine transform.
type transform struct{ scale, tx, ty, width, height float64 }

func placement(box inkBox, scale float64) transform {
	// Allow two pixels at bbox's 4000 dpi even for large magnifications.
	pad := math.Max(0.5, 0.04*scale)
	return transform{scale, pad - scale*box.left, pad - scale*box.bottom,
		(box.right-box.left)*scale + 2*pad, (box.top-box.bottom)*scale + 2*pad}
}

func crop(ctx context.Context, page Page, box inkBox, sizePT float64) (Artifact, error) {
	if err := ctx.Err(); err != nil {
		return Artifact{}, err
	}
	tr := placement(box, sizePT/page.BaseSizePT)
	if !(tr.width > 0 && tr.height > 0 && tr.width <= 14400 && tr.height <= 14400) {
		return Artifact{}, errors.New("裁切后的 PDF 页面尺寸无效或过大，请缩小字号或分行")
	}
	pdf, p, attrs, err := readPage(ctx, page.PDF)
	if err != nil {
		return Artifact{}, err
	}
	if attrs.Rotate != 0 || !expectedSheet(attrs.MediaBox) || (attrs.CropBox != nil && !expectedSheet(attrs.CropBox)) || p["UserUnit"] != nil {
		return Artifact{}, errors.New("排版页面与测量坐标不符，请检查导言区的纸张和旋转设置")
	}
	if p["Annots"] != nil {
		return Artifact{}, errors.New("当前无法同步缩放 PDF 批注或链接")
	}
	data, err := writePage(ctx, pdf, p, tr, false)
	if err != nil {
		return Artifact{}, err
	}
	out := Artifact{PDF: data, WidthBP: tr.width, HeightBP: tr.height}
	if page.BaselineBP != nil {
		// A raised or lowered formula may have its baseline outside the ink box.
		y := *page.BaselineBP*tr.scale + tr.ty
		out.BaselineBP = &y
	}
	return out, nil
}

func expectedSheet(rect *types.Rectangle) bool {
	return rect != nil && rect.LL.X == 0 && rect.LL.Y == 0 &&
		math.Abs(rect.UR.X-paperWidthBP) < 0.01 && math.Abs(rect.UR.Y-paperHeightBP) < 0.01
}

func readPage(ctx context.Context, data []byte) (*model.Context, types.Dict, *model.InheritedPageAttrs, error) {
	cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		return nil, nil, nil, err
	}
	pdf, err := api.ReadContext(ctx, bytes.NewReader(data), cfg)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("读取排版 PDF 失败 · %w", err)
	}
	if err = api.ValidateContext(ctx, pdf); err != nil {
		return nil, nil, nil, fmt.Errorf("排版 PDF 校验失败 · %w", err)
	}
	if pdf.PageCount != 1 {
		return nil, nil, nil, errors.New("只支持裁切单页公式")
	}
	p, _, attrs, err := pdf.PageDict(ctx, 1, false)
	if err != nil {
		return nil, nil, nil, err
	}
	return pdf, p, attrs, nil
}

func writePage(ctx context.Context, pdf *model.Context, p types.Dict, tr transform, white bool) ([]byte, error) {
	if err := wrapContents(pdf, p, tr, white); err != nil {
		return nil, err
	}
	p["MediaBox"] = types.NewNumberArray(0, 0, tr.width, tr.height)
	p["CropBox"] = types.NewNumberArray(0, 0, tr.width, tr.height)
	for _, key := range []string{"BleedBox", "TrimBox", "ArtBox"} {
		delete(p, key)
	}
	var buf bytes.Buffer
	if err := api.WriteContext(ctx, pdf, &buf); err != nil {
		return nil, fmt.Errorf("写入裁切 PDF 失败 · %w", err)
	}
	if buf.Len() > maxPDF {
		return nil, errors.New("裁切后的 PDF 超过大小限制")
	}
	return buf.Bytes(), nil
}

// Surround the original streams without parsing or rewriting their operators.
func wrapContents(pdf *model.Context, p types.Dict, tr transform, white bool) error {
	obj, err := pdf.Dereference(p["Contents"])
	if err != nil {
		return err
	}
	var contents types.Array
	switch v := obj.(type) {
	case types.StreamDict:
		contents = types.Array{p["Contents"]}
	case types.Array:
		contents = v
	}
	if len(contents) == 0 {
		return errors.New("排版 PDF 缺少页面内容")
	}
	add := func(data string) (*types.IndirectRef, error) {
		sd, err := pdf.NewStreamDictForBuf([]byte(data))
		if err != nil {
			return nil, err
		}
		if err = sd.Encode(); err != nil {
			return nil, err
		}
		return pdf.IndRefForNewObject(*sd)
	}
	prefix := ""
	if white {
		prefix = fmt.Sprintf("q 1 g 0 0 %.12f %.12f re f Q\n", tr.width, tr.height)
	}
	start, err := add(prefix + fmt.Sprintf("q %.12f 0 0 %.12f %.12f %.12f cm\n", tr.scale, tr.scale, tr.tx, tr.ty))
	if err != nil {
		return err
	}
	end, err := add("\nQ\n")
	if err != nil {
		return err
	}
	p["Contents"] = append(append(types.Array{*start}, contents...), *end)
	return nil
}
