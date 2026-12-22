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
		case "gallery", "settings":
			show()
			s.app.Event.Emit("navigation:open", command)
		case "show":
			show()
		case "quit":
			s.app.Quit()
		}
	}
}
