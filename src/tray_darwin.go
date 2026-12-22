package main

/*
#include <stdlib.h>
void installTeXletTray(const char *title);
*/
import "C"

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"unsafe"
)

var macTrayAction func(string)

func (s *DesktopService) installTray(show func()) {
	macTrayAction = s.trayAction(show)
	s.app.Event.OnApplicationEvent(events.Mac.ApplicationDidFinishLaunching, func(*application.ApplicationEvent) {
		application.InvokeSync(func() {
			title := C.CString(product.Name)
			defer C.free(unsafe.Pointer(title))
			C.installTeXletTray(title)
		})
	})
}

//export texletTrayCommand
func texletTrayCommand(command *C.char) { go macTrayAction(C.GoString(command)) }
