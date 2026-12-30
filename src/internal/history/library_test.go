package history

import (
	"testing"
	"time"
)

func TestFavoriteManagement(t *testing.T) {
	dir := t.TempDir()
	h, lib := New(dir), NewLibrary(dir)
	f := sample()
	f.Preamble = "\\usepackage{physics}\n% common"
	now := time.Now()
	if err := h.Record(f, "", now); err != nil {
		t.Fatal(err)
	}
	other := f
	other.Preamble = "\\usepackage{tensor}\n% common"
	if err := h.Record(other, "", now); err != nil {
		t.Fatal(err)
	}
	// Same contents as the older version but created in a different window.
	copy := f
	copy.FormulaID = sample().FormulaID
	added, err := lib.AddFavorite(copy, "", Snapshot{}, now)
	if !added || err != nil {
		t.Fatal(added, err)
	}
	p := list(t, h, "physics", "")
	if p.Total != 1 || p.Items[0].Count != 2 {
		t.Fatal(p)
	}
	versions := list(t, h, "physics", f.FormulaID)
	if err = lib.MarkFavorites(&versions); err != nil {
		t.Fatal(err)
	}
	newer, older := versions.Items[0], versions.Items[1]
	if !older.Matched || newer.Matched || older.FavoriteID == "" || newer.FavoriteID != "" || older.PreambleHint == "" {
		t.Fatal(versions)
	}
	plain, err := h.List("", f.FormulaID, 0)
	if err != nil || len(plain.Items) != 2 || plain.Items[0].PreambleHint == plain.Items[1].PreambleHint {
		t.Fatal(plain, err)
	}
	id := older.FavoriteID
	if err = lib.Edit(id, "  Maxwell  ", "物理"); err != nil {
		t.Fatal(err)
	}
	if added, err = lib.AddFavorite(f, "", Snapshot{}, now); added || err != nil {
		t.Fatal("duplicate", added, err)
	}
	lib = NewLibrary(dir)
	results, err := lib.Library("maxW", "物理", 0)
	if err != nil || results.Total != 1 || results.Items[0].Name != "Maxwell" || results.Items[0].ID != id {
		t.Fatal(results, err)
	}
	if err = lib.RenameFolder("物理", "经典物理"); err != nil {
		t.Fatal(err)
	}
	if err = lib.Record(other, "", now); err != nil {
		t.Fatal(err)
	}
	unfiled, err := lib.Unfiled("", 0)
	if err != nil || unfiled.Total != 1 || unfiled.Items[0].ID == id {
		t.Fatal(unfiled, err)
	}
	if err = lib.Edit(unfiled.Items[0].ID, "", "数学"); err != nil {
		t.Fatal(err)
	}
	if lib.RenameFolder("经典物理", "数学") == nil {
		t.Fatal("implicit merge")
	}
	if err = lib.RenameFolder("经典物理", ""); err != nil {
		t.Fatal(err)
	}
	unfiled, err = NewLibrary(dir).Unfiled("physics", 0)
	if err != nil || unfiled.Total != 1 || unfiled.Items[0].Name != "Maxwell" {
		t.Fatal(unfiled, err)
	}
	if err = lib.Delete(id, false); err != nil {
		t.Fatal(err)
	}
	if err = lib.MarkFavorites(&versions); err != nil || versions.Items[1].FavoriteID != "" || versions.Items[0].FavoriteID == "" {
		t.Fatal(versions, err)
	}
}
