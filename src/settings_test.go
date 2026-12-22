package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	old := product
	defer func() { product = old }()
	product.Tray = true
	dir := t.TempDir()
	read := func(want Settings) {
		t.Helper()
		got, err := readSettings(dir)
		if err != nil || got != want {
			t.Fatalf("got %+v %v, want %+v", got, err, want)
		}
	}
	read(defaults())
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte(`{"theme":"dark"}`), 0600); err != nil {
		t.Fatal(err)
	}
	dark := defaults()
	dark.Theme = "dark"
	read(dark)
	light := defaults()
	light.Theme = "light"
	light.HideOnClose = false
	for _, v := range []Settings{light, defaults()} {
		if err := writeSettings(dir, v); err != nil {
			t.Fatal(err)
		}
		read(v)
	}
	invalid := defaults()
	invalid.Theme = "none"
	if err := writeSettings(dir, invalid); err == nil {
		t.Fatal("invalid theme accepted")
	}
	read(defaults())
	product.Tray = false
	read(defaults())
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := readSettings(dir); err == nil || got != defaults() {
		t.Fatal("corruption not reported")
	}
}

func TestExportPreferences(t *testing.T) {
	dir := t.TempDir()
	want := defaults()
	if want.ExportFormat != "pdf-outlined" || want.ExportScale != 100 || !want.EmbedSource || want.IncludeBackground {
		t.Fatal(want)
	}
	want.ExportFormat = "png"
	want.ExportScale = 250
	want.IncludeBackground = true
	want.EmbedSource = false
	if err := writeSettings(dir, want); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		format string
		scale  int
	}{{"svg", 100}, {"pdf", 0}, {"png", 1001}} {
		bad := want
		bad.ExportScale, bad.ExportFormat = tc.scale, tc.format
		if writeSettings(dir, bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if got, err := readSettings(dir); err != nil || got != want {
		t.Fatalf("got %+v %v", got, err)
	}
}

func TestWindowSize(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ input, expected windowSize }{
		{windowSize{360, 400}, windowSize{360, 400}},
		{windowSize{700, 820}, windowSize{700, 820}},
		{windowSize{359, 600}, windowSize{384, 628}},
		{windowSize{600, -1}, windowSize{384, 628}},
		{windowSize{600, 50000}, windowSize{384, 628}},
	} {
		if err := writeJSON(dir, "window.json", tc.input); err != nil {
			t.Fatal(err)
		}
		if err := writeSettings(dir, defaults()); err != nil {
			t.Fatal(err)
		}
		if got := readWindowSize(dir); got != tc.expected {
			t.Errorf("%+v -> %+v", tc.input, got)
		}
	}
}

func TestDefaultPreamble(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"light","exportScale":150}`), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := readSettings(dir)
	if err != nil || got.DefaultPreamble != defaultPreamble || got.Theme != "light" || got.ExportScale != 150 {
		t.Fatalf("migration failed: %+v %v", got, err)
	}
	for _, text := range []string{"", defaultPreamble + "\n% 注释\n\\newcommand{\\R}{\\mathbb{R}}"} {
		got.DefaultPreamble = text
		if err := writeSettings(dir, got); err != nil {
			t.Fatal(err)
		}
		if saved, err := readSettings(dir); err != nil || saved != got {
			t.Errorf("preamble round trip: %+v %v", saved, err)
		}
	}
}
