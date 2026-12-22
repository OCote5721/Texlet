package main

/*
#include <stdbool.h>
bool updateTeXletToolbar(void*, int, bool, int);
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func (s *DesktopService) syncToolbar(tab int, modal bool, theme string) bool {
	appearance := map[string]int{"light": 1, "dark": 2}[theme]
	return application.InvokeSyncWithResult(func() bool {
		return bool(C.updateTeXletToolbar(s.window.NativeWindow(), C.int(tab), C.bool(modal), C.int(appearance)))
	})
}

//export texletNavigate
func texletNavigate(index C.int) {
	pages := [...]string{"home", "gallery", "settings", "about", "quit"}
	if index >= 0 && int(index) < len(pages) {
		go application.Get().Event.Emit("navigation:open", pages[index])
	}
}
