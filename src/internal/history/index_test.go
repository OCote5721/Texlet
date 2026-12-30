package history

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"texlet.local/app/internal/formulaid"
)

func TestMigrate28AndRecover(t *testing.T) {
	dir := t.TempDir()
	s := NewLibrary(dir)
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		t.Fatal(err)
	}
	f := sample()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	preview := base64.StdEncoding.EncodeToString(buf.Bytes())
	pdf := []byte("%PDF-1.4\nsaved-page")
	originals := map[string][]byte{}
	for i := 0; i < 2; i++ {
		f.FormulaID = formulaid.New()
		e := Entry{ID: formulaid.New(), Formula: f, Used: 1000 + int64(i)}
		if i == 0 {
			e.Folder = "数学"
			e.Preview = preview
			e.PDF = pdf
			e.Outlined = true
		}
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		originals[e.ID+".json"] = b
		if err = os.WriteFile(filepath.Join(s.dir, e.ID+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.Library("", "数学", 0)
	if err != nil || p.Total != 1 || !p.Items[0].Vector || p.Items[0].Preview != preview {
		t.Fatal(p, err)
	}
	for file, orig := range originals {
		got, err := os.ReadFile(filepath.Join(s.dir, "backup-build28", file))
		if err != nil || !bytes.Equal(got, orig) {
			t.Fatal("lost migration backup", err)
		}
	}
	index := filepath.Join(s.dir, "index.json")
	data, err := os.ReadFile(index)
	if err != nil || bytes.Contains(data, []byte(preview)) || bytes.Contains(data, []byte(base64.StdEncoding.EncodeToString(pdf))) {
		t.Fatal("embedded data in index", err)
	}
	if err = os.WriteFile(index, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	s = NewLibrary(dir)
	id := p.Items[0].ID
	e, err := s.Metadata(id)
	if err != nil || len(e.PDF) != 0 || e.Preview != "" || e.Formula != f {
		t.Fatal("metadata recovery", err)
	}
	e, err = s.Get(id)
	if err != nil || !e.Outlined || !bytes.Equal(e.PDF, pdf) || e.Preview != preview {
		t.Fatal("missing migrated files", err)
	}
	if err = s.Delete(id, false); err != nil {
		t.Fatal(err)
	}
	if p, err = NewLibrary(dir).Library("", "", 0); err != nil || p.Total != 0 {
		t.Fatal("deleted entry reappeared", p, err)
	}
	for _, sub := range []string{"artifacts", "previews"} {
		files, err := os.ReadDir(filepath.Join(s.dir, sub))
		if err != nil || len(files) != 0 {
			t.Fatal(sub, err)
		}
	}
}

func TestIndependentHistoryAndLibraryKeys(t *testing.T) {
	dir := t.TempDir()
	h, lib := New(dir), NewLibrary(dir)
	a, b := sample(), sample()
	now := time.Now()
	for _, s := range []*Store{h, lib} {
		if err := s.Record(a, "", now.AddDate(1, 0, 0)); err != nil {
			t.Fatal(err)
		}
		if s == lib {
			if err := lib.Move(s.rows[0].ID, "常用"); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Save(b, "", Snapshot{Baseline: 3.25}, now); err != nil {
			t.Fatal(err)
		}
		if s.rows[0].Used != now.UnixMilli() {
			t.Fatal("future clock leaked")
		}
	}
	if p := list(t, h, "", ""); p.Total != 2 {
		t.Fatal(p)
	}
	p, err := NewLibrary(dir).Library("", "", 0)
	if err != nil || p.Total != 1 || p.Items[0].Folder != "常用" {
		t.Fatal(p, err)
	}
	e, err := NewLibrary(dir).Get(p.Items[0].ID)
	if err != nil || e.Baseline != 3.25 {
		t.Fatal(e, err)
	}
	b.Preamble += " changed"
	if err = lib.Record(b, "", now); err != nil || len(lib.rows) != 2 {
		t.Fatal("merged distinct preambles", err)
	}
}

func TestRefuseDamagedIndexes(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	if err := s.Record(sample(), "", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.json", "index.bak"} {
		if err := os.WriteFile(filepath.Join(s.dir, name), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := New(dir).Record(sample(), "", time.Now()); err == nil {
		t.Fatal("overwrote corrupted indexes")
	}
}

func TestFailedSaveKeepsPreviousVersion(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	f := sample()
	old := Snapshot{PDF: []byte("%PDF-old")}
	if err := s.Save(f, "", old, time.Now()); err != nil {
		t.Fatal(err)
	}
	id := s.rows[0].ID
	if err := os.Mkdir(filepath.Join(s.dir, ".index-backup.pending"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(f, "", Snapshot{PDF: []byte("%PDF-new")}, time.Now()); err == nil {
		t.Fatal("expected staging failure")
	}
	e, err := New(dir).Get(id)
	if err != nil || !bytes.Equal(e.PDF, old.PDF) {
		t.Fatal("previous snapshot lost", err)
	}
	files, err := os.ReadDir(filepath.Join(s.dir, "artifacts"))
	if err != nil || len(files) != 1 {
		t.Fatal("orphaned file", err)
	}
}
