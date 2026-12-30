package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"texlet.local/app/internal/formulaid"
	"texlet.local/app/internal/history"
	"texlet.local/app/internal/latexit"
)

func TestHistoryPreferences(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"dark","embedSource":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.Theme != "dark" || v.EmbedSource || v.HistoryMode != "smart" || v.HistoryDays != 0 {
		t.Fatal(v, err)
	}
	for _, mode := range []string{"all", "smart", "off"} {
		v.HistoryMode = mode
		v.HistoryDays = 60
		if err := writeSettings(dir, v); err != nil {
			t.Fatal(err)
		}
		if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
			t.Fatal(got, err)
		}
	}
	for _, days := range []int{-1, 3651} {
		v.HistoryDays = days
		if v.valid() {
			t.Fatal(days)
		}
	}
	v.HistoryDays = 0
	v.HistoryMode = "unknown"
	if v.valid() {
		t.Fatal("accepted unknown history mode")
	}
}

func TestHistoryTriggers(t *testing.T) {
	s := &DesktopService{prefs: defaults(), history: history.New(t.TempDir())}
	a := compiledPage{formulaID: formulaid.New()}
	a.Source.Body = "x^2"
	a.Source.Mode = "Display"
	a.SizePT = 20
	a.Auto = true
	check := func(want int) {
		t.Helper()
		p, err := s.HistoryPage("", a.formulaID, 0)
		if err != nil || p.Total != want {
			t.Fatal(p, err)
		}
	}
	s.recordHistory(a, false)
	check(0)
	s.recordHistory(a, true)
	s.recordHistory(a, true)
	check(1)
	a.Source.Body = "x^3"
	s.prefs.HistoryMode = "off"
	s.recordHistory(a, true)
	s.recordHistory(a, false)
	check(1)
	s.prefs.HistoryMode = "all"
	s.recordHistory(a, false)
	s.recordHistory(a, true)
	check(2)
	if err := s.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	check(0)
}

func TestHistoryCompileLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires XeLaTeX and Ghostscript")
	}
	s := &DesktopService{prefs: defaults(), history: history.New(t.TempDir())}
	defer s.jobs.shutdown()
	ctx, w := editorForTest(t, s)
	_, other := editorForTest(t, s)
	if s.jobs.sessions[w].defaultID == s.jobs.sessions[other].defaultID {
		t.Fatal("shared formula ID")
	}
	req := CompileRequest{Preamble: defaultPreamble, Body: "x^2", Mode: "Display", Size: 20, Color: "#000000", Auto: true}
	result := s.Compile(ctx, req)
	if result.Image == "" {
		t.Fatal(result.Message)
	}
	data, err := s.previewData(ctx, result.ResultID)
	if err != nil {
		t.Fatal(err)
	}
	f, err := latexit.Read(ctx, data)
	if err != nil || f.FormulaID != s.jobs.sessions[w].defaultID || f.Mode != "Auto" {
		t.Fatal(f, err)
	}
	if p, err := s.HistoryPage("", "", 0); err != nil || p.Total != 0 {
		t.Fatal("preview preparation was recorded", p.Total, err)
	}
	req.FormulaID = formulaid.New()
	req.Body = "x^3"
	req.Retain = []int{result.ResultID}
	next := s.Compile(ctx, req)
	if next.Image == "" {
		t.Fatal(next.Message)
	}
	old, err := s.jobs.page(w, result.ResultID)
	if err != nil {
		t.Fatal(err)
	}
	s.recordHistory(old, true)
	p, err := s.HistoryPage("", "", 0)
	if err != nil || p.Total != 1 || p.Items[0].Preview == "" || p.Items[0].Body != "x^2" || p.Items[0].Mode != "Auto" || p.Items[0].FormulaID != f.FormulaID {
		t.Fatal("wrong history snapshot", err)
	}
	s.prefs.HistoryMode = "all"
	req.FormulaID = f.FormulaID
	if got := s.Compile(ctx, req); got.Image == "" {
		t.Fatal(got.Message)
	}
	if p, err := s.HistoryPage("", "", 0); err != nil || p.Total != 1 || p.Items[0].Count != 2 {
		t.Fatal("ID lost", err)
	}
	req.Body = "\\badcommand"
	if got := s.Compile(ctx, req); got.Image != "" {
		t.Fatal("invalid TeX accepted")
	}
	if p, err := s.HistoryPage("", "", 0); err != nil || p.Total != 1 || p.Items[0].Count != 2 {
		t.Fatal("failed compile stored", err)
	}
}

func TestLibraryTransfers(t *testing.T) {
	dir := t.TempDir()
	s := &DesktopService{history: history.New(dir), library: history.NewLibrary(dir), prefs: defaults()}
	ctx, win := editorForTest(t, s)
	data := testPNG(t)
	f, err := latexit.Read(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	f.FormulaID = formulaid.New()
	evt, err := s.makeImport(ctx, win, f, data, latexit.PageInfo{}, false)
	if err != nil || evt.Preview == nil {
		t.Fatal(err)
	}
	s.prefs.HistoryMode = "off"
	if _, err = s.FavoritePreview(ctx, evt.Preview.ResultID); err != nil {
		t.Fatal(err)
	}
	p, err := s.LibraryPage("", "", 0)
	if err != nil || p.Total != 1 {
		t.Fatal(err)
	}
	e, err := s.library.Get(p.Items[0].ID)
	if err != nil || len(e.PDF) != 0 {
		t.Fatal(err)
	}
	format, b, err := storedTransfer(ctx, e, true)
	if err != nil || format.Value != "png" {
		t.Fatal(err)
	}
	restored, err := latexit.Read(ctx, b)
	if err != nil || restored.Body != f.Body || restored.Preamble != f.Preamble {
		t.Fatal(err)
	}
	e.Preview = ""
	format, b, err = storedTransfer(ctx, e, true)
	if err != nil || format.Value != "text" || string(b) != f.Body {
		t.Fatal(err)
	}
	if err = s.DragStored(ctx, e.ID, true); err == nil {
		t.Fatal("editor initiated library drag")
	}
}

func TestLibraryCompiledLocal(t *testing.T) {
	if os.Getenv("TEXLET_TEST_COMPILE") != "1" {
		t.Skip("requires XeLaTeX and Ghostscript")
	}
	dir := t.TempDir()
	s := &DesktopService{history: history.New(dir), library: history.NewLibrary(dir), prefs: defaults()}
	s.prefs.HistoryMode = "all"
	defer s.jobs.shutdown()
	ctx, _ := editorForTest(t, s)
	req := CompileRequest{FormulaID: formulaid.New(), Revision: 1, Body: "x^2", Preamble: defaultPreamble, Mode: "Display", Size: 20, Color: "#123456"}
	r := s.Compile(ctx, req)
	if r.Image == "" {
		t.Fatal(r.Message)
	}
	h, err := s.HistoryPage("", "", 0)
	if err != nil || h.Total != 1 || !h.Items[0].Vector {
		t.Fatal("snapshot missing", err)
	}
	if err = s.FavoriteVersion(h.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.FavoritePreview(ctx, r.ResultID); err != nil {
		t.Fatal(err)
	}
	if err = s.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	s.library = history.NewLibrary(dir)
	p, err := s.LibraryPage("", "", 0)
	if err != nil || p.Total != 1 {
		t.Fatal("lost or duplicate favorite", err)
	}
	e, err := s.library.Get(p.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, embed := range []bool{true, false} {
		format, b, err := storedTransfer(ctx, e, embed)
		if err != nil || format.Value != "pdf" {
			t.Fatal(err)
		}
		got, err := latexit.Read(ctx, b)
		if embed && (err != nil || got.Body != req.Body || got.Preamble != req.Preamble || e.Baseline <= 0 || got.Baseline != e.Baseline) {
			t.Fatal("source or baseline lost", e.Baseline, got.Baseline, err)
		}
		if !embed && err != latexit.ErrMissing {
			t.Fatal("unexpected source", err)
		}
	}
}
