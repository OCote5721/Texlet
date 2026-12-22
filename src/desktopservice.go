package main

// SyncToolbar returns false when navigation should stay in the web view.
func (s *DesktopService) SyncToolbar(tab int, modal bool, theme string) bool {
	return s.syncToolbar(tab, modal, theme)
}

// ActionMenuItem contains presentation data only. Vue retains the actual actions.
type ActionMenuItem struct {
	Title    string `json:"title"`
	Icon     string `json:"icon"`
	Disabled bool   `json:"disabled"`
	Divider  bool   `json:"divider"`
}

// OpenActionMenu returns a zero-based index, -1 for dismissal, or -2 for web fallback.
func (s *DesktopService) OpenActionMenu(session int, right, top, bottom float64, items []ActionMenuItem) int {
	return s.openActionMenu(session, right, top, bottom, items)
}

// ConfirmAction returns 1 for primary approval, 2 for the optional alternative
// button, 0 for dismissal, and -2 when the frontend should present its own dialog.
func (s *DesktopService) ConfirmAction(title, message, confirm, cancel, alternative string, informational bool) int {
	return s.confirmAction(title, message, confirm, cancel, alternative, informational)
}
