package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Settings struct {
	Theme       string `json:"theme"`
	HideOnClose bool   `json:"hideOnClose"`
}

func defaults() Settings { return Settings{Theme: "system", HideOnClose: product.Tray} }

func (v Settings) valid() bool { return v.Theme == "light" || v.Theme == "system" || v.Theme == "dark" }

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
		return defaults(), fmt.Errorf("未知主题")
	}
	if !product.Tray {
		v.HideOnClose = false
	}
	return v, nil
}

func writeSettings(dir string, v Settings) error {
	if !v.valid() {
		return fmt.Errorf("未知主题")
	}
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
	return os.Rename(f.Name(), filepath.Join(dir, "settings.json"))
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
		s.app.Event.Emit("settings:changed")
	}
	return err
}

func (s *DesktopService) Product() Product       { return product }
func (s *DesktopService) StartupWarning() string { return s.startupWarning }
func (*DesktopService) Platform() string         { return runtime.GOOS }
func (s *DesktopService) MicaEnabled() bool      { return s.mica && transparencyEnabled() }
func (s *DesktopService) ChooseFile() (string, error) {
	return s.app.Dialog.OpenFile().AttachToWindow(s.window).SetTitle("选择文件").PromptForSingleSelection()
}
func (s *DesktopService) Quit() { s.app.Quit() }
