//go:build !darwin

package main

func (*DesktopService) settingsLayout([]string, int, int) bool { return false }

// WebView key events handle recording on platforms without an AppKit menu.
func (*DesktopService) recordShortcut(int) bool { return true }
