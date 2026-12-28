package tex

import (
	"bytes"
	"testing"
)

func TestMathDocument(t *testing.T) {
	start := "<math xmlns=\"http://www.w3.org/1998/Math/MathML\">"
	for _, s := range []string{"<script>1</script>", "<mi onclick=\"bad\">x</mi>", "<annotation>private</annotation>", "<mi href=\"https://example.com\">x</mi>", "<mi>x</mi></math><math>", "<!--comment-->", "<mrow xmlns=\"urn:foreign\"/>", "<mi>"} {
		if _, err := MathDocument(start + s + "</math>"); err == nil {
			t.Fatal("accepted unsafe markup", s)
		}
	}
	got, err := MathDocument(start + "<mfrac><mi>x</mi><mn>2</mn></mfrac></math>")
	if err != nil || !bytes.Contains(got, []byte("<blockquote>"+start+"<mfrac>")) {
		t.Fatal(string(got), err)
	}
}
