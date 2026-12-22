package main

type trayState struct {
	Theme       string `json:"theme"`
	Translucent bool   `json:"translucent"`
}

func (s *DesktopService) traySummary() (trayState, string) {
	return trayState{Theme: s.Settings().Theme}, product.Name
}

func (s *DesktopService) trayAction(show func()) func(string) {
	return func(command string) {
		switch command {
		case "settings":
			s.OpenSettings(false)
		case "show":
			show()
		case "quit":
			s.app.Quit()
		}
	}
}
