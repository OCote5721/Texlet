package latexit

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Synthetic binary plists produced with plistlib. They contain our test data,
// not files from a user's library. The extra engine path must be ignored.
const payload = "YnBsaXN0MDDYAQIDBAUGBwgJCgsMDQ4PEFhiYXNlbGluZVVjb2xvcl1tYWduaWZpY2F0aW9uWHByZWFtYmxlVnNvdXJjZVV0aXRsZVR0eXBlW3hlbGF0ZXhQYXRoIz/4AAAAAAAAXTAuMiAwLjQgMC42IDEjQDaAAAAAAABlACUAIG1Li9UACmsDsQAmAD0AeAArADEACgOyACYAPQB5Ynk6T4tRNFtpZ25vcmUtdGhpcwgZIig2P0ZMUV1mdH2In6SmAAAAAAAAAQEAAAAAAAAAEQAAAAAAAAAAAAAAAAAAALI="
const archived = "YnBsaXN0MDDTAQIDBAUkWSRhcmNoaXZlclgkb2JqZWN0c1QkdG9wXxAPTlNLZXllZEFyY2hpdmVyrAYHFhcYGRobHh8gIVUkbnVsbNIICQoQV05TLmtleXNaTlMub2JqZWN0c6ULDA0OD4ACgAOABIAFgAalERITFBWAB4AIgAmACoALVnNvdXJjZVhwcmVhbWJsZVRtb2RlXW1hZ25pZmljYXRpb25VY29sb3LRHB1ZTlMuc3RyaW5nUXhQEAIQDNEiI1dOUy5kYXRhTxCJYnBsaXN0MDDTAQIDBAUKWSRhcmNoaXZlclgkb2JqZWN0c1QkdG9wXxAPTlNLZXllZEFyY2hpdmVyogYHVSRudWxs0QgJV05TV2hpdGVEMC41ANELDFRyb290gAEIDxkiJzk8QkVNUlVaAAAAAAAAAQEAAAAAAAAADQAAAAAAAAAAAAAAAAAAAFzRJSZUcm9vdIABAAgADwAZACIAJwA5AEYATABRAFkAZABqAGwAbgBwAHIAdAB6AHwAfgCAAIIAhACLAJQAmQCnAK0AsAC6ALwAvQC/AMEAxADMAVgBWwFgAAAAAAAAAgEAAAAAAAAAJwAAAAAAAAAAAAAAAAAAAWI="

func fixture(content, extra string, more ...string) []byte {
	return fixtureWithResources(content, "<< >>", extra, more...)
}

func fixtureWithResources(content, resources, extra string, more ...string) []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Count 1 /Kids [3 0 R] /MediaBox [0 0 100 40] >>",
		"<< /Type /Page /Parent 2 0 R /Resources " + resources + " /Contents 4 0 R " + extra + " >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content)+1, content),
	}
	objs = append(objs, more...)
	var offsets []int
	for i, o := range objs {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	pos := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, pos)
	return buf.Bytes()
}

func tagFor(raw []byte, size int) string {
	var b bytes.Buffer
	b.Write(binary.BigEndian.AppendUint32(nil, uint32(size)))
	z := zlib.NewWriter(&b)
	z.Write(raw)
	z.Close()
	s := base64.StdEncoding.EncodeToString(b.Bytes())
	hash := sha1.Sum([]byte(s))
	return prefix + base64.StdEncoding.EncodeToString(hash[:]) + `">` + s + "</latexit>"
}

func pathFor(tag string) string {
	var out strings.Builder
	out.WriteString("q 0.000001 0 0 0.000001 30 10 cm 0 0 m\n")
	for i, v := range []byte(tag + strings.Repeat("\x00", (6-len(tag)%6)%6)) {
		fmt.Fprintf(&out, "%d ", v)
		if i%6 == 5 {
			out.WriteString("c\n")
		}
	}
	out.WriteString("h S Q")
	return out.String()
}

func TestReadGraphics(t *testing.T) {
	raw, _ := base64.StdEncoding.DecodeString(payload)
	tag := tagFor(raw, len(raw))
	for _, op := range []string{"3 Tr BT (" + tag + ") Tj ET", "BT (" + tag[:74] + ") Tj (" + tag[74:] + ") Tj ET", pathFor(tag)} {
		got, err := Read(t.Context(), fixture(op, ""))
		if err != nil || got.Body != "α&=x+1\nβ&=y" || got.Preamble != "% 测试\n" || got.Mode != "Align" || got.Size != 22.5 || got.Color != "#336699" || got.Baseline != 1.5 || got.Title != "示例" {
			t.Fatal(got, err)
		}
	}
}

func TestLegacy(t *testing.T) {
	const fields = "/Type (EEtype1EEtypeend) /Color (EEcol0 0 1 1EEcolend) /Magnification (EEmag17EEmagend)"
	const leeText = "/EscapedPreamble (ESannoepESannoepend) /EscapedSubject (ESannoesx+%CE%B1ESannoesend) " + fields
	for _, s := range []string{leeText, "<![CDATA[" + base64.StdEncoding.EncodeToString([]byte(leeText)) + "]]>"} {
		f, err := Read(t.Context(), fixture("q Q", "/Metadata 5 0 R", fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(s)+1, s)))
		if err != nil || f.Preamble != "" || f.Body != "x+α" || f.Mode != "Inline" || f.Size != 17 || f.Color != "#0000ff" {
			t.Fatal(f, err)
		}
	}
	f, err := lee([]byte("/Preamble (ESannopESannopend) /Subject (ESannotESslashalphaESleftbrackESdollarESrightbrackESannotend) " + fields))
	if err != nil || f.Body != `\alpha{$}` {
		t.Fatal(f, err)
	}
	f, err = Read(t.Context(), fixture("q Q", "/Annots [<< /Type /Annot /Subtype /Text /T (fr.chachatelier.pierre.LaTeXiT) /Contents ("+archived+") >>]"))
	if err != nil || f.Body != "x" || f.Mode != "Text" || f.Color != "#808080" {
		t.Fatal(f, err)
	}
}

func TestReject(t *testing.T) {
	raw, _ := base64.StdEncoding.DecodeString(payload)
	tag := tagFor(raw, len(raw))
	bad := strings.Replace(tag, "AA", "AB", 1)
	if tag == bad {
		t.Fatal("unchanged test input")
	}
	for _, tc := range []struct {
		data []byte
		want error
	}{
		{[]byte("garbage"), ErrPDF},
		{fixture("q Q", ""), ErrMissing},
		{fixture(pathFor(bad), ""), ErrCorrupt},
		{fixture(pathFor(tag[:50]), ""), ErrCorrupt},
		{fixture(tagFor(raw, len(raw)-1), ""), ErrCorrupt},
		{fixture(tagFor(raw, maxPayload+1), ""), ErrLimit},
		{fixture(tagFor([]byte("bad"), 3), ""), ErrCorrupt},
		{fixture("q Q", "/EscapedSubject (ESannoes%ZZESannoesend)"), ErrCorrupt},
		{bytes.Replace(fixture("q Q", ""), []byte("/Count 1"), []byte("/Count 2"), 1), ErrPDF},
	} {
		if f, err := Read(t.Context(), tc.data); !errors.Is(err, tc.want) || f != (Formula{}) {
			t.Fatalf("got %+v %v, want %v", f, err, tc.want)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Read(ctx, fixture("q Q", "")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestParameters(t *testing.T) {
	d := dict{"color": "0 0 0 1", "source": "a=b", "preamble": "", "magnification": 20.0}
	for i, mode := range []string{"Display", "Inline", "Text", "Text", "Align", "Auto"} {
		d["type"] = uint64(i)
		f, err := formula(d)
		if err != nil || f.Mode != mode || strings.HasPrefix(f.Body, `\begin{eqnarray*}`) != (i == 3) {
			t.Fatal(i, f, err)
		}
	}
	for k, v := range map[string]string{"type": "6", "magnification": "NaN", "color": "2 0 0", "source": "\x00"} {
		old := d[k]
		d[k] = v
		if _, err := formula(d); err == nil {
			t.Fatal(k)
		}
		d[k] = old
	}
}

func TestUTF16Source(t *testing.T) {
	for _, tc := range []struct {
		data []byte
		want string
	}{
		{[]byte{0x62, 0xd8, 0x35, 0xdc, 0x00}, "𝐀"},
		{[]byte{0x61, 0xd8, 0x35}, ""},
		{[]byte{0x62, 0xd8, 0x35, 0, 65}, ""},
		{[]byte{0x61, 0xdc, 0x00}, ""},
	} {
		r := plistReader{data: tc.data, offsets: []int{0}, budget: 100, nodes: 1}
		got, err := r.object(0, 0)
		if tc.want == "" {
			if !errors.Is(err, ErrCorrupt) {
				t.Fatal(got, err)
			}
		} else if err != nil || got != tc.want {
			t.Fatal(got, err)
		}
	}
}

func FuzzPlist(f *testing.F) {
	for _, s := range []string{payload, archived} {
		raw, _ := base64.StdEncoding.DecodeString(s)
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = plist(b); _, _ = annotation(b) })
}
