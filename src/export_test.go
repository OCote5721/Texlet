package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"texlet.local/app/internal/tex"
)

func TestSavePDF(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "公式")
	data := []byte("%PDF-test")
	if err := writePDF(name, data); err != nil {
		t.Fatal(err)
	}
	if err := writePDF(name, []byte("second")); err == nil {
		t.Fatal("overwrote an unconfirmed destination")
	}
	if got, err := os.ReadFile(name + ".pdf"); err != nil || !bytes.Equal(got, data) {
		t.Fatal(string(got), err)
	}
	if err := writePDF(name+".pdf", []byte("replacement")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(name + ".pdf"); err != nil || string(got) != "replacement" {
		t.Fatal(string(got), err)
	}
	if err := writePDF(name+".txt", data); err == nil {
		t.Fatal("unexpected extension")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal("temporary files left behind")
	}
}

func TestPreviewIdentity(t *testing.T) {
	s := &DesktopService{prefs: defaults()}
	s.prefs.ExportFormat = "pdf"
	s.prefs.EmbedSource = false // Synthetic cache entries contain no TeX source.
	first, w := editorForTest(t, s)
	other, _ := editorForTest(t, s)
	session := s.jobs.sessions[w]
	session.latest.Artifact = tex.Artifact{PDF: []byte("first"), WidthBP: 40, HeightBP: 20}
	session.resultID = 1
	for range 2 {
		if got, err := s.previewPDF(first, 1); err != nil || string(got) != "first" {
			t.Fatal(got, err)
		}
	}
	if _, err := s.previewPDF(other, 1); !errors.Is(err, errNoPreview) {
		t.Fatal(err)
	}
	if _, err := s.previewPDF(first, 2); !errors.Is(err, errPreviewChanged) {
		t.Fatal(err)
	}
	s.prefs.ExportFormat = "png"
	if _, err := s.previewPDF(first, 1); err == nil {
		t.Fatal("saved a mislabeled PNG")
	}
	s.prefs.ExportFormat = "pdf-outlined"
	s.prefs.GhostscriptPath = filepath.Join(t.TempDir(), "missing")
	if _, err := s.previewPDF(first, 1); err == nil {
		t.Fatal("used plain PDF for missing outline engine")
	}
	s.prefs.ExportFormat = "pdf"
	s.prefs.ExportScale = 200
	if _, err := s.previewPDF(first, 1); err == nil {
		t.Fatal("used cached data after scale change")
	}
	s.jobs.close(w)
	if _, err := s.previewPDF(first, 1); !errors.Is(err, errNoPreview) {
		t.Fatal(err)
	}
}
