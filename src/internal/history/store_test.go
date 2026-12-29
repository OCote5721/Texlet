package history

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"texlet.local/app/internal/formulaid"
)

func sample() Formula {
	return Formula{FormulaID: formulaid.New(), Body: "x^2", Preamble: "% 中文", Mode: "Display", Size: 20, Color: "#112233"}
}

func list(t *testing.T, s *Store, query, group string) Page {
	t.Helper()
	p, err := s.List(query, group, 0)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGroupVersionsAndPersistence(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	now := time.Now()
	f := sample()
	record := func(draft Formula) {
		t.Helper()
		if err := s.Record(draft, "", now); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Second)
	}
	record(f)
	first := list(t, s, "", "").Items[0]
	record(f)
	if latest := list(t, s, "", "").Items[0]; latest.Count != 1 || latest.ID != first.ID || latest.Used <= first.Used {
		t.Fatal(latest)
	}
	for _, change := range []func(*Formula){
		func(v *Formula) { v.Body = "Y^3" }, func(v *Formula) { v.Preamble += " test" },
		func(v *Formula) { v.Mode = "Auto" }, func(v *Formula) { v.Color = "#ffffff" }, func(v *Formula) { v.Size++ },
	} {
		v := f
		change(&v)
		record(v)
	}
	other := sample()
	record(other)
	s = New(dir)
	p := list(t, s, "", "")
	if p.Total != 2 || p.Items[0].FormulaID != other.FormulaID || p.Items[1].Count != 6 || p.Items[1].Size != 21 {
		t.Fatal(p)
	}
	if hits := list(t, s, " y^3 ", ""); hits.Total != 1 || hits.Items[0].Body != "Y^3" {
		t.Fatal(hits)
	}
	record(f)
	if top := list(t, s, "", "").Items[0]; top.ID != first.ID || top.Count != 6 {
		t.Fatal(top)
	}
	if got, err := s.Get(first.ID); err != nil || got.Formula != f {
		t.Fatal(got, err)
	}
	if err := s.Delete(first.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(first.ID); err == nil {
		t.Fatal("deleted record still present")
	}
	if page := list(t, s, "", f.FormulaID); page.Total != 5 || page.Items[0].Size != 21 {
		t.Fatal(page)
	}
	if err := s.Delete(f.FormulaID, true); err != nil {
		t.Fatal(err)
	}
	if left := list(t, New(dir), "", ""); left.Total != 1 || left.Items[0].FormulaID != other.FormulaID {
		t.Fatal(left)
	}
}

func TestExpireAndClear(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	f := sample()
	now := time.Now()
	if err := s.Record(f, "", now.AddDate(0, 0, -31)); err != nil {
		t.Fatal(err)
	}
	f.Body = "y"
	if err := s.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	if err := s.Prune(0, now); err != nil || list(t, s, "", f.FormulaID).Total != 2 {
		t.Fatal(err)
	}
	if err := s.Prune(30, now); err != nil || list(t, s, "", f.FormulaID).Total != 1 {
		t.Fatal(err)
	}
	if err := s.Delete("../settings", false); err == nil {
		t.Fatal("accepted a path")
	}
	for _, file := range []string{formulaid.New() + ".json", "unrelated.json"} {
		if err := os.WriteFile(filepath.Join(s.dir, file), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s = New(dir)
	if page := list(t, s, "", ""); page.Skipped != 1 || page.Total != 1 {
		t.Fatal(page)
	}
	if err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	if p := list(t, New(dir), "", ""); p.Skipped != 0 || p.Total != 0 {
		t.Fatal(p)
	}
	if _, err := os.Stat(filepath.Join(s.dir, "unrelated.json")); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentAndPaged(t *testing.T) {
	s := New(t.TempDir())
	var wg sync.WaitGroup
	now := time.Now()
	for i := 0; i < PageSize+2; i++ {
		f := sample()
		f.Body = fmt.Sprint(i)
		for range 2 {
			wg.Go(func() {
				if err := s.Record(f, "", now); err != nil {
					t.Error(err)
				}
			})
		}
	}
	wg.Wait()
	first := list(t, s, "", "")
	last, err := s.List("", "", PageSize)
	if err != nil || first.Total != PageSize+2 || len(first.Items) != PageSize || len(last.Items) != 2 {
		t.Fatal(first, last, err)
	}
	for _, row := range append(first.Items, last.Items...) {
		if row.Count != 1 {
			t.Fatal(row)
		}
	}
}

func TestThumbnail(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2000, 100))); err != nil {
		t.Fatal(err)
	}
	data, err := base64.StdEncoding.DecodeString(Thumbnail(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 640 || cfg.Height != 32 {
		t.Fatal(cfg, err)
	}
}

func TestSkipInvalidSnapshots(t *testing.T) {
	s := New(t.TempDir())
	if err := s.Record(sample(), "", time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, corrupt := range []func(*Entry){
		func(e *Entry) { e.Used = 1<<63 - 1 },
		func(e *Entry) { e.Formula.Mode = "" },
		func(e *Entry) { e.Formula.FormulaID = "../other" },
		func(e *Entry) { e.Formula.Color = "url(x)" },
		func(e *Entry) { e.Formula.Size = 999 },
	} {
		e := Entry{ID: formulaid.New(), Formula: sample(), Used: time.Now().UnixMilli()}
		corrupt(&e)
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(s.dir, e.ID+".json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if p := list(t, New(filepath.Dir(s.dir)), "", ""); p.Total != 1 || p.Skipped != 5 {
		t.Fatal(p)
	}
}

func TestLibraryFoldersAndLifetime(t *testing.T) {
	dir := t.TempDir()
	lib, h := NewLibrary(dir), New(dir)
	f := sample()
	now := time.Now()
	if err := h.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	if err := lib.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	p, err := lib.Library("", "", 0)
	if err != nil || p.Total != 1 {
		t.Fatal(p, err)
	}
	id := p.Items[0].ID
	if err = lib.Move(id, "  物理  "); err != nil {
		t.Fatal(err)
	}
	if err = lib.Move(id, "bad\nfolder"); err == nil {
		t.Fatal("invalid folder")
	}
	if err = lib.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	f.Body = "x^3"
	if err = lib.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	if err = h.Clear(); err != nil {
		t.Fatal(err)
	}
	lib = NewLibrary(dir)
	p, err = lib.Library("", "", 0)
	if err != nil || p.Total != 2 || len(p.Folders) != 1 || p.Folders[0] != "物理" {
		t.Fatal(p, err)
	}
	for _, q := range []string{"X^2", "物理"} {
		p, err = lib.Library(q, "物理", 0)
		if err != nil || p.Total != 1 || p.Items[0].ID != id || p.Items[0].Count != 1 {
			t.Fatal(p, err)
		}
	}
	if err = lib.Move(id, ""); err != nil {
		t.Fatal(err)
	}
	if err = lib.Delete(id, false); err != nil {
		t.Fatal(err)
	}
	p, err = lib.Library("", "", 0)
	if err != nil || p.Total != 1 || len(p.Folders) > 0 {
		t.Fatal(p, err)
	}
}
