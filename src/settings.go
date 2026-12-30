package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"texlet.local/app/internal/tex"
)

const defaultPreamble = `\documentclass[10pt]{article}
\usepackage{amsmath}
\usepackage{amssymb}
\usepackage{xcolor}`

type Preamble struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

type Settings struct {
	Shortcuts map[string]string `json:"shortcuts"`

	HistoryMode          string      `json:"historyMode"`
	HistoryDays          int         `json:"historyDays"`
	XeLaTeXPath          string      `json:"xelatexPath"`
	GhostscriptPath      string      `json:"ghostscriptPath"`
	Preambles            []Preamble  `json:"preambles"`
	DefaultPreambleIndex int         `json:"defaultPreambleIndex"`
	DefaultMode          string      `json:"defaultMode"`
	DefaultSize          float64     `json:"defaultSize"`
	DefaultColor         string      `json:"defaultColor"`
	ExportFormat         string      `json:"exportFormat"`
	PNGDPI               int         `json:"pngDpi"`
	ExportScale          int         `json:"exportScale"`
	IncludeBackground    bool        `json:"includeBackground"`
	EmbedSource          bool        `json:"embedSource"`
	PreviewFit           bool        `json:"previewFit"`
	CustomPaper          bool        `json:"customPaper"`
	PreviewPaper         string      `json:"previewPaper"`
	PreviewContrast      bool        `json:"previewContrast"`
	CompactEditor        bool        `json:"compactEditor"`
	EditorFont           string      `json:"editorFont"`
	EditorSize           int         `json:"editorSize"`
	EditorAppearance     string      `json:"editorAppearance"`
	HighlightLight       string      `json:"highlightLight"`
	HighlightDark        string      `json:"highlightDark"`
	PairBrackets         bool        `json:"pairBrackets"`
	ActiveLine           bool        `json:"activeLine"`
	LineWrapping         bool        `json:"lineWrapping"`
	AutoComplete         bool        `json:"autoComplete"`
	SyntaxHighlight      bool        `json:"syntaxHighlight"`
	TabSpaces            bool        `json:"tabSpaces"`
	TabWidth             int         `json:"tabWidth"`
	Margins              tex.Margins `json:"margins"`
	Theme                string      `json:"theme"`
	HideOnClose          bool        `json:"hideOnClose"`
}

func defaults() Settings {
	return Settings{
		Shortcuts:   map[string]string{},
		HistoryMode: "smart",
		Preambles:   []Preamble{{Name: "默认", Source: defaultPreamble}},
		DefaultMode: "Display", DefaultSize: 20, DefaultColor: "#000000",
		ExportFormat: "pdf-outlined", ExportScale: 100, PNGDPI: 300, EmbedSource: true,
		EditorFont: "JetBrains Mono NL", EditorSize: 12, SyntaxHighlight: true, AutoComplete: true,
		EditorAppearance: "auto", HighlightLight: "texlet", HighlightDark: "texlet",
		PairBrackets: true, LineWrapping: true, TabSpaces: true, TabWidth: 2,
		Theme: "system", HideOnClose: product.Tray,
	}
}

func (s *DesktopService) DefaultSettings() Settings { return defaults() }

var formulaColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func validHighlight(name string) bool {
	switch name {
	case "texlet", "one", "github", "dracula", "tokyo", "catppuccin":
		return true
	}
	return false
}

func (v Settings) valid() bool {
	if (v.EditorAppearance != "auto" && v.EditorAppearance != "light" && v.EditorAppearance != "dark") ||
		!validHighlight(v.HighlightLight) || !validHighlight(v.HighlightDark) {
		return false
	}
	if v.DefaultPreambleIndex < 0 || v.DefaultPreambleIndex >= len(v.Preambles) {
		return false
	}
	names := make(map[string]bool)
	for _, p := range v.Preambles {
		name := strings.TrimSpace(p.Name)
		if name == "" || name != p.Name || strings.ContainsAny(name, "\r\n\x00") || names[name] {
			return false
		}
		names[name] = true
	}
	if (v.HistoryMode != "smart" && v.HistoryMode != "all" && v.HistoryMode != "off") || v.HistoryDays < 0 || v.HistoryDays > 3650 {
		return false
	}
	switch v.EditorFont {
	case "JetBrains Mono NL", "monospace", "Monaco", "Menlo", "Consolas", "Courier New":
	default:
		return false
	}
	if v.EditorSize < 9 || v.EditorSize > 32 || v.TabWidth < 1 || v.TabWidth > 8 ||
		((v.CustomPaper || v.PreviewPaper != "") && !formulaColor.MatchString(v.PreviewPaper)) || !v.Margins.Valid() {
		return false
	}
	switch v.DefaultMode {
	case "Auto", "Display", "Inline", "Align", "Text":
	default:
		return false
	}
	if v.DefaultSize < 1 || v.DefaultSize > 512 || math.Mod(v.DefaultSize, 0.5) != 0 || !formulaColor.MatchString(v.DefaultColor) {
		return false
	}
	return (v.Theme == "light" || v.Theme == "system" || v.Theme == "dark") &&
		formats[v.ExportFormat].Value != "" && v.PNGDPI >= 72 && v.PNGDPI <= 1200 &&
		v.ExportScale >= 1 && v.ExportScale <= 1000
}

func readSettings(dir string) (Settings, error) {
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return defaults(), nil
	}
	if err != nil {
		return defaults(), err
	}
	v := defaults()
	// A missing preamble in older profiles means factory defaults. An explicit
	// empty string is a user preference. Migrate in memory until the next save.
	v.Preambles = nil
	profile := struct {
		*Settings
		Legacy *string `json:"defaultPreamble"`
	}{Settings: &v}
	if err := json.Unmarshal(data, &profile); err != nil {
		return defaults(), err
	}
	if v.Preambles == nil {
		v.Preambles = defaults().Preambles
		if profile.Legacy != nil {
			v.Preambles[0].Source = *profile.Legacy
		}
	}
	if !v.valid() {
		return defaults(), fmt.Errorf("设置或导言区模板无效")
	}
	if !product.Tray {
		v.HideOnClose = false
	}
	// Earlier versions allowed assigning D to another action.
	if _, set := v.Shortcuts["favorite"]; !set {
		for _, key := range v.Shortcuts {
			if key == "d" {
				v.Shortcuts["favorite"] = ""
				break
			}
		}
	}
	if err := v.checkShortcuts(); err != nil {
		v.Shortcuts = defaults().Shortcuts
		return v, fmt.Errorf("%w，已恢复默认快捷键", err)
	}
	return v, nil
}

func writeSettings(dir string, v Settings) error {
	if err := v.checkShortcuts(); err != nil {
		return err
	}
	if !v.valid() {
		return fmt.Errorf("设置或导言区模板无效")
	}
	return writeJSON(dir, "settings.json", v)
}

func writeJSON(dir, name string, v any) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".settings-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}

func (s *DesktopService) Settings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v := s.prefs
	v.Shortcuts = maps.Clone(v.Shortcuts)
	v.Preambles = slices.Clone(v.Preambles)
	return v
}

func (s *DesktopService) SaveSettings(v Settings) error {
	if !product.Tray {
		v.HideOnClose = false
	}
	s.mu.Lock()
	keysChanged := !maps.Equal(s.prefs.Shortcuts, v.Shortcuts)
	previousDays := s.prefs.HistoryDays
	previousCompletion := s.prefs.AutoComplete
	err := writeSettings(s.profile, v)
	if err == nil {
		v.Shortcuts = maps.Clone(v.Shortcuts)
		v.Preambles = slices.Clone(v.Preambles)
		s.prefs = v
	}
	s.mu.Unlock()
	if err == nil {
		s.SyncAppearance()
		if keysChanged {
			s.syncShortcuts()
		}
		if previousCompletion != v.AutoComplete {
			s.syncCompletionDefault(v.AutoComplete)
		}
		s.app.Event.Emit("settings:changed", v)
		if previousDays != v.HistoryDays {
			s.expireHistory()
		}
	}
	return err
}

func (s *DesktopService) Product() Product       { return product }
func (s *DesktopService) StartupWarning() string { return s.startupWarning }
func (*DesktopService) Platform() string         { return runtime.GOOS }
func (s *DesktopService) MicaEnabled() bool      { return s.mica && transparencyEnabled() }
func (s *DesktopService) Quit()                  { s.app.Quit() }
