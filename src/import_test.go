package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/latexit"
)

func TestImportIsolation(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	before := s.Settings()
	old, _ := editorForTest(t, s)
	w := new(application.WebviewWindow)
	ctx := context.WithValue(t.Context(), application.WindowKey, w)
	draft := &CompileRequest{Body: "x^2", Preamble: "", Size: 25, Color: "#335577", Mode: "Inline"}
	s.jobs.open(w, draft)
	defer s.jobs.close(w)
	if s.TakeImportedDraft(old) != nil || s.TakeImportedDraft(ctx) != draft || s.TakeImportedDraft(ctx) != nil {
		t.Fatal("not scoped to the receiving window")
	}
	session := s.jobs.sessions[w]
	if session.cancel != nil || session.latest.PDF != nil || session.resultID != 0 || before != s.Settings() {
		t.Fatal("a preview or preference was modified")
	}
	if err := s.ImportPDF(ctx, false); !errors.Is(err, errChoosePDF) {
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
	if err := os.Truncate(name, latexit.MaxPDF+1); err != nil {
		t.Fatal(err)
	}
	if _, err := readFormulaFile(name); !errors.Is(err, latexit.ErrLimit) {
		t.Fatal(err)
	}
	if _, err := readFormulaFile(dir); !errors.Is(err, errChoosePDF) {
		t.Fatal(err)
	}
}
