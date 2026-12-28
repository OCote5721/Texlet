package main

import (
	"os"
	"path/filepath"
	"reflect"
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
		if err != nil || !reflect.DeepEqual(got, want) {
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
	if got, err := readSettings(dir); err == nil || !reflect.DeepEqual(got, defaults()) {
		t.Fatal("corruption not reported")
	}
}

func TestExportPreferences(t *testing.T) {
	dir := t.TempDir()
	want := defaults()
	if want.ExportFormat != "pdf-outlined" || want.ExportScale != 100 || want.PNGDPI != 300 || !want.EmbedSource || want.IncludeBackground {
		t.Fatal(want)
	}
	want.ExportFormat = "png"
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"exportFormat":"png","exportScale":150}`), 0600); err != nil {
		t.Fatal(err)
	}
	if old, err := readSettings(dir); err != nil || old.PNGDPI != 300 || old.ExportScale != 150 || old.ExportFormat != "png" {
		t.Fatal(old, err)
	}
	for _, dpi := range []int{71, 1201} {
		bad := want
		bad.PNGDPI = dpi
		if writeSettings(dir, bad) == nil {
			t.Fatalf("accepted invalid dpi %d", dpi)
		}
	}
	want.PNGDPI = 600
	want.ExportScale = 250
	want.IncludeBackground = true
	want.EmbedSource = false
	if err := writeSettings(dir, want); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		format string
		scale  int
	}{{"bogus", 100}, {"pdf", 0}, {"png", 1001}} {
		bad := want
		bad.ExportScale, bad.ExportFormat = tc.scale, tc.format
		if writeSettings(dir, bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, want) {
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
	if err != nil || got.Preambles[0].Source != defaultPreamble || got.Theme != "light" || got.ExportScale != 150 {
		t.Fatalf("migration failed: %+v %v", got, err)
	}
	for _, text := range []string{"", defaultPreamble + "\n% 注释\n\\newcommand{\\R}{\\mathbb{R}}"} {
		got.Preambles[0].Source = text
		if err := writeSettings(dir, got); err != nil {
			t.Fatal(err)
		}
		if saved, err := readSettings(dir); err != nil || !reflect.DeepEqual(saved, got) {
			t.Errorf("preamble round trip: %+v %v", saved, err)
		}
	}
}

func TestFormulaDefaults(t *testing.T) {
	dir := t.TempDir()
	// Build 4 preferences, including an intentionally blank preamble.
	old := `{"defaultPreamble":"","theme":"dark","exportScale":125,"xelatexPath":"/tools/xelatex"}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.DefaultMode != "Display" || v.DefaultSize != 20 || v.DefaultColor != "#000000" ||
		v.Preambles[0].Source != "" || v.Theme != "dark" || v.ExportScale != 125 || v.XeLaTeXPath != "/tools/xelatex" {
		t.Fatal(v, err)
	}
	for _, mode := range []string{"Align", "Display", "Inline", "Text", "Auto"} {
		v.DefaultMode, v.DefaultSize, v.DefaultColor = mode, 22.5, "#A9b6F2"
		if err := writeSettings(dir, v); err != nil {
			t.Fatal(err)
		}
		if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
			t.Fatal(got, err)
		}
	}
	for _, bad := range []struct {
		mode  string
		size  float64
		color string
	}{
		{"auto", 20, "#123456"}, {"", 20, "#123456"}, {"Text", 0, "#123456"}, {"Inline", 512.5, "#123456"},
		{"Align", 14.25, "#123456"}, {"Display", 20, "#abcdef00"}, {"Display", 20, "#12345z"}, {"Auto", 20, "ffffff"},
	} {
		invalid := v
		invalid.DefaultMode, invalid.DefaultSize, invalid.DefaultColor = bad.mode, bad.size, bad.color
		if writeSettings(dir, invalid) == nil {
			t.Errorf("saved invalid settings %+v", bad)
		}
	}
	if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal("invalid update replaced saved settings")
	}
}

func TestWorkspacePreferences(t *testing.T) {
	dir := t.TempDir()
	old := []byte(`{"theme":"dark","defaultPreamble":"","defaultMode":"Inline","exportScale":125,"embedSource":false}`)
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.PreviewFit || v.CustomPaper || v.PreviewContrast || v.PreviewPaper != "" || v.CompactEditor ||
		v.EditorAppearance != "auto" || v.HighlightLight != "texlet" || v.HighlightDark != "texlet" || !v.PairBrackets || v.ActiveLine || !v.LineWrapping ||
		v.EditorFont != "JetBrains Mono NL" || v.EditorSize != 12 || !v.SyntaxHighlight || !v.AutoComplete || !v.TabSpaces || v.TabWidth != 2 ||
		v.Margins.Top != 0 || v.Margins.Bottom != 0 || v.Margins.Left != 0 || v.Margins.Right != 0 ||
		v.Preambles[0].Source != "" || v.Theme != "dark" || v.DefaultMode != "Inline" || v.ExportScale != 125 || v.EmbedSource {
		t.Fatal(v, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != string(old) {
		t.Fatal("migration rewrote settings")
	}
	before, _ := v.exportKey()
	v.PreviewFit, v.PreviewContrast, v.PreviewPaper, v.CompactEditor = true, true, "#012ABc", true
	if err := writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	if got, err := readSettings(dir); err != nil || got.CustomPaper || got.PreviewPaper != v.PreviewPaper {
		t.Fatal("forgot custom paper while following theme", got, err)
	}
	v.CustomPaper = true
	v.EditorAppearance, v.HighlightLight, v.HighlightDark = "dark", "github", "one"
	v.PairBrackets, v.ActiveLine, v.LineWrapping = false, true, false
	v.AutoComplete = false
	v.EditorFont, v.EditorSize, v.SyntaxHighlight, v.TabSpaces, v.TabWidth = "monospace", 18, false, false, 4
	if after, _ := v.exportKey(); after != before {
		t.Fatal("display settings modified PDF")
	}
	v.Margins.Top, v.Margins.Right, v.Margins.Bottom, v.Margins.Left = 2.5, 4, 5, 1
	if after, _ := v.exportKey(); after == before || after.opts.Margins != v.Margins {
		t.Fatal("missing margins in export cache key")
	}
	if err := writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Settings){
		func(p *Settings) { p.PreviewPaper = "#abc" },
		func(p *Settings) { p.PreviewPaper = "" },
		func(p *Settings) { p.EditorFont = "unknown" },
		func(p *Settings) { p.EditorAppearance = "invalid" },
		func(p *Settings) { p.HighlightDark = "invalid" },
		func(p *Settings) { p.HighlightLight = "" },
		func(p *Settings) { p.EditorSize = 8 }, func(p *Settings) { p.EditorSize = 33 },
		func(p *Settings) { p.TabWidth = 0 }, func(p *Settings) { p.TabWidth = 9 },
		func(p *Settings) { p.Margins.Top = -1 }, func(p *Settings) { p.Margins.Right = 145 },
		func(p *Settings) { p.Margins.Bottom = .25 }, func(p *Settings) { p.Margins.Left = -.5 },
	} {
		bad := v
		change(&bad)
		if writeSettings(dir, bad) == nil {
			t.Errorf("saved invalid setting %+v", bad)
		}
	}
	if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal(got, err)
	}
}

func TestPreambleMigrationAndIsolation(t *testing.T) {
	dir := t.TempDir()
	legacy := `{"defaultPreamble":"% 自定义\n\\usepackage{amsmath}\n","theme":"dark","historyMode":"off"}`
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || len(v.Preambles) != 1 || v.Preambles[0].Source != "% 自定义\n\\usepackage{amsmath}\n" ||
		v.DefaultPreambleIndex != 0 || v.Theme != "dark" || v.HistoryMode != "off" {
		t.Fatal(v, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != legacy {
		t.Fatal("migration modified original preferences")
	}
	v.Preambles = append(v.Preambles, Preamble{Name: "空白"}, Preamble{Name: "自定义", Source: v.Preambles[0].Source})
	v.DefaultPreambleIndex = 1
	if err := writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	loaded, err := readSettings(dir)
	if err != nil || !reflect.DeepEqual(v, loaded) {
		t.Fatal(loaded, err)
	}
	s := &DesktopService{prefs: loaded}
	copy := s.Settings()
	copy.Preambles[0].Source = "unsaved"
	if !reflect.DeepEqual(s.Settings(), v) {
		t.Fatal("modified stored template via a settings snapshot")
	}
	for _, change := range []func(*Settings){
		func(v *Settings) { v.Preambles = nil },
		func(v *Settings) { v.DefaultPreambleIndex = -1 },
		func(v *Settings) { v.DefaultPreambleIndex = len(v.Preambles) },
		func(v *Settings) { v.Preambles[0].Name = " " },
		func(v *Settings) { v.Preambles[0].Name = "one\ntwo" },
		func(v *Settings) { v.Preambles[0].Name = v.Preambles[1].Name },
	} {
		bad := s.Settings()
		change(&bad)
		if writeSettings(dir, bad) == nil {
			t.Error("invalid preamble configuration saved")
		}
	}
	if got, err := readSettings(dir); err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal("invalid save destroyed templates")
	}
}
