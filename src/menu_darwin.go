package main

/*
#include <stdlib.h>
#include <stdint.h>
void showTeXletAlert(void*, const char*, const char*, const char*, const char*, const char*, int, uintptr_t);
int showTeXletActionMenu(void*, int, double, double, double, const char*);
void updateTeXletActionMenu(int, int, const char*);
*/
import "C"

import (
	"encoding/json"
	"runtime/cgo"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (s *DesktopService) openActionMenu(parent *application.WebviewWindow, session int, right, top, bottom float64, items []ActionMenuItem) int {
	data, err := json.Marshal(items)
	if err != nil || len(items) == 0 {
		return -2
	}
	payload := C.CString(string(data))
	defer C.free(unsafe.Pointer(payload))
	return application.InvokeSyncWithResult(func() int {
		// Right-clicking a background editor need not change the key window.
		if parent == nil || (parent != s.historyWindow && !s.editors.contains(parent)) {
			return -1
		}
		return int(C.showTeXletActionMenu(parent.NativeWindow(), C.int(session), C.double(right), C.double(top), C.double(bottom), payload))
	})
}

// UpdateActionMenu sends only eligibility changes. An empty list dismisses the menu.
func (*DesktopService) UpdateActionMenu(session, revision int, disabled []bool) {
	data, err := json.Marshal(disabled)
	if err != nil {
		return
	}
	payload := C.CString(string(data))
	defer C.free(unsafe.Pointer(payload))
	C.updateTeXletActionMenu(C.int(session), C.int(revision), payload)
}

func (s *DesktopService) confirmAction(title, message, confirm, cancel, alternative string, informational bool) int {
	result := make(chan int, 1)
	handle := cgo.NewHandle(result)
	defer handle.Delete()
	application.InvokeSync(func() {
		t, m, yes, no, alt := C.CString(title), C.CString(message), C.CString(confirm), C.CString(cancel), C.CString(alternative)
		defer C.free(unsafe.Pointer(t))
		defer C.free(unsafe.Pointer(m))
		defer C.free(unsafe.Pointer(yes))
		defer C.free(unsafe.Pointer(no))
		defer C.free(unsafe.Pointer(alt))
		var info C.int
		if informational {
			info = 1
		}
		parent := s.app.Window.Current()
		if parent == nil {
			parent = s.preferences
		}
		C.showTeXletAlert(parent.NativeWindow(), t, m, yes, no, alt, info, C.uintptr_t(handle))
	})
	// Wait on the binding goroutine, leaving the AppKit event loop responsive.
	return <-result
}

//export texletAlertResult
func texletAlertResult(handle C.uintptr_t, confirmed C.int) {
	cgo.Handle(handle).Value().(chan int) <- int(confirmed)
}
