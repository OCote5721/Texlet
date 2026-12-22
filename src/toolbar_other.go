//go:build !darwin && !windows

package main

func (s *DesktopService) syncToolbar(int, bool, string) bool { return false }

func (*DesktopService) openActionMenu(int, float64, float64, float64, []ActionMenuItem) int {
	return -2
}

func (*DesktopService) confirmAction(string, string, string, string, string, bool) int { return -2 }
