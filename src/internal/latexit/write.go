package latexit

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	bplist "howett.net/plist"
)

// Encode only our own primitive values. Imported plists still go through
// the bounded reader in plist.go, never an unrestricted archive decoder.
func fields(f Formula, version string) (dict, error) {
	if len(f.Preamble)+len(f.Body)+len(f.Title) > maxPayload {
		return nil, ErrLimit
	}
	if len(f.Color) != 7 || f.Color[0] != '#' || math.IsNaN(f.Baseline) || math.IsInf(f.Baseline, 0) {
		return nil, ErrUnsupported
	}
	rgb, err := hex.DecodeString(f.Color[1:])
	if err != nil {
		return nil, ErrUnsupported
	}
	color := fmt.Sprintf("%.6f %.6f %.6f 1", float64(rgb[0])/255, float64(rgb[1])/255, float64(rgb[2])/255)
	background := "1 1 1 0"
	if f.Background == "#ffffff" {
		background = "1 1 1 1"
	} else if f.Background != "" {
		return nil, ErrUnsupported
	}
	// 2.16.6 writes bkColor but its graphic reader looks up backgroundColor.
	d := dict{"version": version, "preamble": f.Preamble, "source": f.Body, "type": strconv.Itoa(slices.Index(modes[:], f.Mode)),
		"color": color, "bkColor": background, "backgroundColor": background, "magnification": f.Size,
		"baseline": f.Baseline, "title": f.Title}
	if f.FormulaID != "" {
		d["texletFormulaID"] = f.FormulaID
	}
	if _, err := formula(d); err != nil {
		return nil, err
	}
	return d, nil
}

func encode(f Formula, version string) (string, error) {
	d, err := fields(f, version)
	if err != nil {
		return "", err
	}
	text, err := pack(d)
	if err != nil {
		return "", err
	}
	// The original wire format checks the encoded text, not its provenance.
	hash := sha1.Sum([]byte(text))
	return prefix + base64.StdEncoding.EncodeToString(hash[:]) + "\">" + text + "</latexit>", nil
}

func pack(d dict) (string, error) {
	raw, err := bplist.Marshal(d, bplist.BinaryFormat)
	if err != nil {
		return "", err
	}
	if len(raw) > maxPayload {
		return "", ErrLimit
	}
	var packed bytes.Buffer
	packed.Write(binary.BigEndian.AppendUint32(nil, uint32(len(raw))))
	z := zlib.NewWriter(&packed)
	if _, err = z.Write(raw); err != nil {
		return "", err
	}
	if err = z.Close(); err != nil {
		return "", err
	}
	text := base64.StdEncoding.EncodeToString(packed.Bytes())
	return text, nil
}

func operators(tag, name string, outlined bool, box *types.Rectangle) []byte {
	var b bytes.Buffer
	x, y := (box.LL.X+box.UR.X)/2, (box.LL.Y+box.UR.Y)/2
	if outlined {
		fmt.Fprintf(&b, "q /%s gs 0.000001 0 0 0.000001 %.6f %.6f cm 0 0 m\n", name, x, y)
		// LaTeXiT scans the six raw coordinates of each cubic, up to h.
		tag += strings.Repeat("\x00", (6-len(tag)%6)%6)
		for i := 0; i < len(tag); i++ {
			b.WriteString(strconv.Itoa(int(tag[i])))
			b.WriteByte(' ')
			if i%6 == 5 {
				b.WriteString("c\n")
			}
		}
		b.WriteString("h S Q\n")
	} else {
		fmt.Fprintf(&b, "q BT 3 Tr /%s 1 Tf 0.000001 0 0 0.000001 %.6f %.6f Tm\n", name, x, y)
		// Keep each literal below PDF string limits. All input to Tj is
		// Base64 plus the fixed wrapper (no backslashes or parentheses).
		for len(tag) > 0 {
			n := len(tag)
			if n > 16384 {
				// Keep the closing tag in one Tj for both readers.
				n = min(16384, n-len("</latexit>"))
			}
			b.WriteString("(" + tag[:n] + ") Tj\n")
			tag = tag[n:]
		}
		b.WriteString("ET Q\n")
	}
	return b.Bytes()
}

func addResource(pdf *model.Context, resources types.Dict, outlined bool) (string, error) {
	group := "Font"
	obj := types.Dict{"Type": types.Name("Font"), "Subtype": types.Name("Type1"), "BaseFont": types.Name("Courier")}
	if outlined {
		group = "ExtGState"
		obj = types.Dict{"Type": types.Name("ExtGState"), "CA": types.Float(0), "ca": types.Float(0)}
	}
	entries, err := pdf.DereferenceDict(resources[group])
	if err != nil {
		return "", err
	}
	if entries == nil {
		entries = types.Dict{}
		resources[group] = entries
	}
	ref, err := pdf.IndRefForNewObject(obj)
	if err != nil {
		return "", err
	}
	for i := 0; ; i++ {
		name := "TeXlet" + strconv.Itoa(i)
		if entries.Insert(name, *ref) {
			return name, nil
		}
	}
}

// Embed prepends an isolated graphics stream to a trusted, fully transformed
// single-page export. It never changes the input PDF or the visible operators.
func Embed(ctx context.Context, data []byte, f Formula, outlined bool, version string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(data) > MaxFile {
		return nil, ErrLimit
	}
	tag, err := encode(f, version)
	if err != nil {
		return nil, err
	}
	cfg, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		return nil, err
	}
	pdf, err := api.ReadContext(ctx, bytes.NewReader(data), cfg)
	if err != nil {
		return nil, err
	}
	if pdf.Encrypt != nil || pdf.EnsurePageCount() != nil || pdf.PageCount != 1 {
		return nil, ErrPDF
	}
	page, _, attrs, err := pdf.PageDict(ctx, 1, false)
	if err != nil || page == nil || attrs == nil || attrs.MediaBox == nil {
		return nil, ErrPDF
	}
	resources := attrs.Resources
	if resources == nil {
		resources = types.Dict{}
	}
	name, err := addResource(pdf, resources, outlined)
	if err != nil {
		return nil, err
	}
	page["Resources"] = resources
	stream, err := pdf.NewStreamDictForBuf(operators(tag, name, outlined, attrs.MediaBox))
	if err != nil {
		return nil, err
	}
	if err = stream.Encode(); err != nil {
		return nil, err
	}
	ref, err := pdf.IndRefForNewObject(*stream)
	if err != nil {
		return nil, err
	}
	content, err := pdf.Dereference(page["Contents"])
	if err != nil {
		return nil, err
	}
	switch v := content.(type) {
	case types.StreamDict:
		page["Contents"] = types.Array{*ref, page["Contents"]}
	case types.Array:
		page["Contents"] = append(types.Array{*ref}, v...)
	default:
		return nil, ErrPDF
	}
	var out bytes.Buffer
	if err = api.WriteContext(ctx, pdf, &out); err != nil {
		return nil, err
	}
	// Refuse an export that the bounded importer cannot reopen.
	recovered, err := Read(ctx, out.Bytes())
	if err != nil {
		return nil, err
	}
	f.Color = strings.ToLower(f.Color)
	if recovered != f {
		return nil, ErrCorrupt
	}
	return out.Bytes(), nil
}
