//go:build !darwin && !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func (*DesktopService) applyTheme(*application.WebviewWindow, string) {}

func (*DesktopService) trackPreferencesLevel() {}

func (*DesktopService) openActionMenu(*application.WebviewWindow, int, float64, float64, float64, []ActionMenuItem) int {
	return -2
}

func (*DesktopService) confirmAction(string, string, string, string, string, bool) int { return -2 }
