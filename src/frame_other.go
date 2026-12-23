//go:build !darwin && !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Other platforms use the initial WebviewWindowOptions dimensions directly.
func (s *DesktopService) restoreFrame(*application.WebviewWindow, windowSize, int) {}
