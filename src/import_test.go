package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"texlet.local/app/internal/latexit"
	"texlet.local/app/internal/tex"
)

func TestImportIsolation(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	before := s.Settings()
	ctx, w := editorForTest(t, s)
	other, _ := editorForTest(t, s)
	session := s.jobs.sessions[w]
	session.latest.Artifact = tex.Artifact{PDF: []byte("first"), WidthBP: 40, HeightBP: 20}
	session.resultID = 1
	session.retain([]int{1, 99})
	session.latest.Artifact = tex.Artifact{PDF: []byte("second"), WidthBP: 40, HeightBP: 20}
	session.resultID = 2
	if session.cancel != nil || !reflect.DeepEqual(before, s.Settings()) {
		t.Fatal("compile or settings changed")
	}
	s.prefs.ExportFormat = "pdf"
	s.prefs.EmbedSource = false // Synthetic cache entries contain no TeX source.
	for _, id := range []int{2, 1, 2} {
		got, err := s.previewData(ctx, id)
		if err != nil || string(got) != []string{"", "first", "second"}[id] {
			t.Fatal(id, err, string(got))
		}
	}
	if _, err := s.previewData(other, 1); !errors.Is(err, errNoPreview) {
		t.Fatal(err)
	}
	session.retain(nil)
	if _, err := s.previewData(ctx, 1); !errors.Is(err, errPreviewChanged) {
		t.Fatal(err)
	}
	if err := s.ImportFormula(ctx, false); !errors.Is(err, errChooseFormula) {
		t.Fatal(err)
	}
}

func TestImportFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "公式.PDF")
	if err := os.WriteFile(name, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := readFormulaFile(name); err != nil || string(got) != "data" {
		t.Fatal(err)
	}
	if err := os.Truncate(name, latexit.MaxFile+1); err != nil {
		t.Fatal(err)
	}
	if _, err := readFormulaFile(name); !errors.Is(err, latexit.ErrLimit) {
		t.Fatal(err)
	}
	if _, err := readFormulaFile(dir); !errors.Is(err, errChooseFormula) {
		t.Fatal(err)
	}
}

func TestTextAndAttachmentIsolation(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	for _, bad := range []string{"  ", "a\x00b", "\xff"} {
		if _, err := s.decodeFormula(t.Context(), []byte(bad), true, nil); err == nil {
			t.Fatal("invalid body")
		}
	}
	if _, err := s.decodeFormula(t.Context(), []byte("x^2"), false, nil); err == nil {
		t.Fatal("silently treated document as source")
	}
	path := filepath.Join(t.TempDir(), "test.rtfd")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "other.pdf")
	if err := os.WriteFile(src, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(src, filepath.Join(path, "file.pdf")); err == nil {
		if _, err = readFormulaFile(path); err == nil {
			t.Fatal("followed attachment symlink")
		}
	}
	for _, name := range []string{"first.pdf", "second.pdf"} {
		if err := os.WriteFile(filepath.Join(path, name), []byte("data"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := readFormulaFile(path); err == nil {
		t.Fatal("accepted ambiguous attachment")
	}
}
