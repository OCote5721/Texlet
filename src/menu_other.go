//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Non-macOS clients update their Vue menu directly.
func (*DesktopService) UpdateActionMenu(int, int, []bool) {}

func (*DesktopService) syncCompletionDefault(bool) {}

func setHistoryKey(*application.WebviewWindow, string) {}
