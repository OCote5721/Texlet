//go:build !darwin

package main

// Non-macOS clients update their Vue menu directly.
func (*DesktopService) UpdateActionMenu(int, int, []bool) {}

func (*DesktopService) syncCompletionDefault(bool) {}
