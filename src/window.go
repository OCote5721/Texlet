package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	minWidth  = 360
	minHeight = 400
)

type windowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (v windowSize) valid() bool {
	return v.Width >= minWidth && v.Height >= minHeight && v.Width <= 8192 && v.Height <= 8192
}

func readWindowSize(dir string) windowSize {
	var size windowSize
	data, err := os.ReadFile(filepath.Join(dir, "window.json"))
	if err != nil || json.Unmarshal(data, &size) != nil || !size.valid() {
		return windowSize{384, 628}
	}
	return size
}

// Keep normal bounds independent of settings updates and transient zoom/fullscreen frames.
func (s *DesktopService) rememberSize(initial windowSize) {
	win := s.window
	var mu sync.Mutex
	last := initial
	win.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		if win.IsMinimised() || win.IsMaximised() || win.IsFullscreen() {
			return
		}
		w, h := win.Size()
		if size := (windowSize{w, h}); size.valid() {
			mu.Lock()
			last = size
			mu.Unlock()
		}
	})
	s.app.OnShutdown(func() {
		mu.Lock()
		defer mu.Unlock()
		if last != initial {
			if err := writeJSON(s.profile, "window.json", last); err != nil {
				log.Printf("保存窗口尺寸失败: %v", err)
			}
		}
	})
}
