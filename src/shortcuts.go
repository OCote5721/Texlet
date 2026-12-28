package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The native menu and WebView share one catalog. Only overrides go into the profile.
//
//go:embed frontend/src/shortcuts.json
var shortcutJSON []byte

type shortcutSpec struct {
	ID, Label, Key string
	Editable       bool
}

var shortcuts = func() map[string]shortcutSpec {
	var items []shortcutSpec
	if err := json.Unmarshal(shortcutJSON, &items); err != nil {
		panic(err)
	}
	result := make(map[string]shortcutSpec, len(items))
	for _, item := range items {
		result[item.ID] = item
	}
	return result
}()

var customKey = regexp.MustCompile(`^(shift\+)?[a-z]$`)

func (v Settings) shortcut(id string) string {
	if key, ok := v.Shortcuts[id]; ok {
		return key
	}
	return shortcuts[id].Key
}

func (v Settings) checkShortcuts() error {
	for id, key := range v.Shortcuts {
		if !shortcuts[id].Editable || !customKey.MatchString(key) {
			return fmt.Errorf("快捷键无效")
		}
	}
	used := make(map[string]string)
	for id, item := range shortcuts {
		key := v.shortcut(id)
		if other, ok := used[key]; ok {
			return fmt.Errorf("「%s」与「%s」的快捷键冲突", other, item.Label)
		}
		used[key] = item.Label
	}
	return nil
}

func (v Settings) accelerator(id string) string {
	return "CmdOrCtrl+" + strings.Replace(v.shortcut(id), "shift+", "Shift+", 1)
}

func (s *DesktopService) syncShortcuts() {
	if len(s.shortcutItems) == 0 {
		return
	}
	application.InvokeSync(func() {
		current := s.Settings()
		for _, win := range s.editors.snapshot() {
			setHistoryKey(win, current.shortcut("history"))
		}
		for id, item := range s.shortcutItems {
			item.SetAccelerator(current.accelerator(id))
		}
	})
}
