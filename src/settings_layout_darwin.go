package main

/*
#include <stdint.h>
#include <stdlib.h>
int texletRecordShortcut(void*, int);
int texletSettingsLayout(void*, const char*, int, int, uintptr_t);
*/
import "C"

import (
	"encoding/json"
	"runtime/cgo"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (s *DesktopService) settingsLayout(labels []string, index, height int) bool {
	data, err := json.Marshal(labels)
	if err != nil {
		return false
	}
	names := C.CString(string(data))
	defer C.free(unsafe.Pointer(names))
	return application.InvokeSyncWithResult(func() bool {
		handle := cgo.NewHandle(s.preferences)
		result := C.texletSettingsLayout(s.preferences.NativeWindow(), names, C.int(index), C.int(height), C.uintptr_t(handle))
		// Only the first call transfers ownership to the toolbar delegate.
		if result != 2 {
			handle.Delete()
		}
		return result != 0
	})
}

//export texletSettingsSelected
func texletSettingsSelected(handle C.uintptr_t, index C.int) {
	w := cgo.Handle(handle).Value().(*application.WebviewWindow)
	w.DispatchWailsEvent(&application.CustomEvent{Name: "settings:select", Data: int(index)})
}

//export texletReleaseSettings
func texletReleaseSettings(handle C.uintptr_t) { cgo.Handle(handle).Delete() }

func (s *DesktopService) recordShortcut(session int) bool {
	return application.InvokeSyncWithResult(func() bool {
		return C.texletRecordShortcut(s.preferences.NativeWindow(), C.int(session)) != 0
	})
}

//export texletShortcutPressed
func texletShortcutPressed(handle C.uintptr_t, session C.int, key *C.char, shift, option C.int) {
	w := cgo.Handle(handle).Value().(*application.WebviewWindow)
	w.DispatchWailsEvent(&application.CustomEvent{Name: "settings:shortcut", Data: map[string]any{
		"session": int(session), "key": C.GoString(key), "shift": shift != 0, "option": option != 0,
	}})
}
