//go:build !darwin

package main

func (*DesktopService) settingsLayout([]string, int, int) bool { return false }
