package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

const defaultPreamble = `\documentclass[10pt]{article}
\usepackage{amsmath}
\usepackage{amssymb}
\usepackage{xcolor}`

type Settings struct {
	XeLaTeXPath       string  `json:"xelatexPath"`
	GhostscriptPath   string  `json:"ghostscriptPath"`
	DefaultPreamble   string  `json:"defaultPreamble"`
	DefaultMode       string  `json:"defaultMode"`
	DefaultSize       float64 `json:"defaultSize"`
	DefaultColor      string  `json:"defaultColor"`
	ExportFormat      string  `json:"exportFormat"`
	ExportScale       int     `json:"exportScale"`
	IncludeBackground bool    `json:"includeBackground"`
	EmbedSource       bool    `json:"embedSource"`
	Theme             string  `json:"theme"`
	HideOnClose       bool    `json:"hideOnClose"`
}

func defaults() Settings {
	return Settings{
		DefaultPreamble: defaultPreamble,
		DefaultMode:     "Display", DefaultSize: 20, DefaultColor: "#000000",
		ExportFormat: "pdf-outlined", ExportScale: 100, EmbedSource: true,
		Theme: "system", HideOnClose: product.Tray,
	}
}

func (s *DesktopService) DefaultSettings() Settings { return defaults() }

var formulaColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (v Settings) valid() bool {
	switch v.DefaultMode {
	case "Auto", "Display", "Inline", "Align", "Text":
	default:
		return false
	}
	if v.DefaultSize < 1 || v.DefaultSize > 512 || math.Mod(v.DefaultSize, 0.5) != 0 || !formulaColor.MatchString(v.DefaultColor) {
		return false
	}
	return (v.Theme == "light" || v.Theme == "system" || v.Theme == "dark") &&
		(v.ExportFormat == "pdf-outlined" || v.ExportFormat == "pdf" || v.ExportFormat == "png") &&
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
	if err := json.Unmarshal(data, &v); err != nil {
		return defaults(), err
	}
	if !v.valid() {
		return defaults(), fmt.Errorf("公式默认值、主题或导出选项无效")
	}
	if !product.Tray {
		v.HideOnClose = false
	}
	return v, nil
}

func writeSettings(dir string, v Settings) error {
	if !v.valid() {
		return fmt.Errorf("公式默认值、主题或导出选项无效")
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

func (s *DesktopService) Settings() Settings { s.mu.RLock(); defer s.mu.RUnlock(); return s.prefs }
func (s *DesktopService) SaveSettings(v Settings) error {
	if !product.Tray {
		v.HideOnClose = false
	}
	s.mu.Lock()
	err := writeSettings(s.profile, v)
	if err == nil {
		s.prefs = v
	}
	s.mu.Unlock()
	if err == nil {
		s.SyncAppearance()
		s.app.Event.Emit("settings:changed", v)
	}
	return err
}

func (s *DesktopService) Product() Product       { return product }
func (s *DesktopService) StartupWarning() string { return s.startupWarning }
func (*DesktopService) Platform() string         { return runtime.GOOS }
func (s *DesktopService) MicaEnabled() bool      { return s.mica && transparencyEnabled() }
func (s *DesktopService) Quit()                  { s.app.Quit() }
