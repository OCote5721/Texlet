package main

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (s *DesktopService) OpenSettings(about bool) {
	w := s.preferences
	w.UnMinimise()
	w.Show()
	w.Focus()
	s.app.Event.Emit("settings:open", about)
}

func (s *DesktopService) SyncAppearance() {
	theme := s.Settings().Theme
	for _, win := range s.editors.snapshot() {
		s.applyTheme(win, theme)
	}
	s.applyTheme(s.preferences, theme)
	s.applyTheme(s.historyWindow, theme)
}

// ActionMenuItem contains presentation data only. Vue retains the actual actions.
type ActionMenuItem struct {
	Shortcut string       `json:"shortcut,omitempty"`
	Title    string       `json:"title"`
	Icon     string       `json:"icon"`
	Disabled bool         `json:"disabled"`
	Divider  bool         `json:"divider"`
	Choices  []MenuChoice `json:"choices,omitempty"`
}

type MenuChoice struct {
	Title    string `json:"title"`
	Divider  bool   `json:"divider"`
	Shortcut string `json:"shortcut"`
}

// OpenActionMenu returns a zero-based leaf index in display order, -1 for dismissal, or -2 for web fallback.
func (s *DesktopService) OpenActionMenu(ctx context.Context, session int, right, top, bottom float64, items []ActionMenuItem) int {
	return s.openActionMenu(caller(ctx), session, right, top, bottom, items)
}

// ConfirmAction returns 1 for primary approval, 2 for the optional alternative
// button, 0 for dismissal, and -2 when the frontend should present its own dialog.
func (s *DesktopService) ConfirmAction(title, message, confirm, cancel, alternative string, informational bool) int {
	return s.confirmAction(title, message, confirm, cancel, alternative, informational)
}

// Only the settings WebView can change its native toolbar and content size.
func (s *DesktopService) SettingsLayout(ctx context.Context, labels []string, index, height int) bool {
	if caller(ctx) != s.preferences || index < 0 || index >= len(labels) {
		return false
	}
	return s.settingsLayout(labels, index, min(max(height, 160), 900))
}

// Send a copy to the preferences window only. The user still has to save it.
func (s *DesktopService) OpenPreambles(ctx context.Context, saveAs bool, source string) {
	if !s.editors.contains(caller(ctx)) {
		return
	}
	w := s.preferences
	w.UnMinimise()
	w.Show()
	w.Focus()
	w.DispatchWailsEvent(&application.CustomEvent{Name: "settings:preambles", Data: map[string]any{"saveAs": saveAs, "source": source}})
}

// Only the preferences window may temporarily intercept its own menu equivalents.
func (s *DesktopService) RecordShortcut(ctx context.Context, session int) bool {
	if s.preferences == nil || caller(ctx) != s.preferences || session < 0 || session > 1<<30 {
		return false
	}
	return s.recordShortcut(session)
}

// The Wails JS clipboard wrapper discards SetText's success flag.
func (s *DesktopService) CopyCompileLog(ctx context.Context, log string) bool {
	return s.editors.contains(caller(ctx)) && log != "" && s.app.Clipboard.SetText(log)
}
