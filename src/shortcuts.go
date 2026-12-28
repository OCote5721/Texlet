package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The native menu and WebView share one catalog. Missing overrides use defaults.
// An explicit empty value removes the binding without removing the menu action.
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

var customKey = regexp.MustCompile(`^(alt\+)?(shift\+)?[a-z]$`)

func (v Settings) shortcut(id string) string {
	if key, ok := v.Shortcuts[id]; ok {
		return key
	}
	return shortcuts[id].Key
}

func (v Settings) checkShortcuts() error {
	for id, key := range v.Shortcuts {
		if !shortcuts[id].Editable || (key != "" && !customKey.MatchString(key)) {
			return fmt.Errorf("快捷键无效")
		}
	}
	used := make(map[string]string)
	for id, item := range shortcuts {
		key := v.shortcut(id)
		if key == "" {
			continue
		}
		if other, ok := used[key]; ok {
			return fmt.Errorf("「%s」与「%s」的快捷键冲突", other, item.Label)
		}
		used[key] = item.Label
	}
	return nil
}

func (v Settings) accelerator(id string) string {
	key := v.shortcut(id)
	if key == "" {
		return ""
	}
	return "CmdOrCtrl+" + strings.NewReplacer("shift+", "Shift+", "alt+", "Alt+").Replace(key)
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
		rebuild := false
		for id, item := range s.shortcutItems {
			if key := current.accelerator(id); key != "" {
				item.SetAccelerator(key)
			} else if item.GetAccelerator() != "" {
				item.RemoveAccelerator()
				rebuild = true
			}
		}
		// Wails 3.0 removes the Go binding but leaves AppKit's key equivalent
		// attached until the application menu is refreshed.
		if rebuild {
			s.app.Menu.GetApplicationMenu().Update()
		}
	})
}
