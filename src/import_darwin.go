package main

/*
#include <stdint.h>
#include <stdlib.h>
int texletPaste(void **bytes, int limit,int *plain);
void texletRegisterDrop(void *window, uintptr_t handle, int limit);
*/
import "C"

import (
	"runtime/cgo"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"texlet.local/app/internal/latexit"
)

func pasteFormula() ([]byte, bool, error) {
	var plain C.int
	var data []byte
	err := application.InvokeSyncWithError(func() error {
		var p unsafe.Pointer
		n := C.texletPaste(&p, latexit.MaxFile, &plain)
		if n < 0 {
			return latexit.ErrLimit
		}
		if n == 0 {
			return errNoClipboard
		}
		defer C.free(p)
		data = C.GoBytes(p, n)
		return nil
	})
	return data, plain != 0, err
}

type formulaDrop struct {
	service *DesktopService
	win     *application.WebviewWindow
}

func (s *DesktopService) registerFormulaDrop(win *application.WebviewWindow) {
	var once sync.Once
	win.OnWindowEvent(events.Mac.WebViewDidFinishNavigation, func(*application.WindowEvent) {
		once.Do(func() {
			application.InvokeSync(func() {
				if ptr := win.NativeWindow(); ptr != nil {
					h := cgo.NewHandle(formulaDrop{s, win})
					C.texletRegisterDrop(ptr, C.uintptr_t(h), latexit.MaxFile)
				}
			})
		})
	})
}

//export texletReleaseDrop
func texletReleaseDrop(h C.uintptr_t) { cgo.Handle(h).Delete() }

//export texletDropped
func texletDropped(h C.uintptr_t, p unsafe.Pointer, n C.int, path *C.char) {
	target := cgo.Handle(h).Value().(formulaDrop)
	var data []byte
	var name string
	var err error
	switch {
	case n < 0 || n > latexit.MaxFile:
		err = latexit.ErrLimit
	case path != nil:
		name = C.GoString(path)
	case n > 0:
		data = C.GoBytes(p, n)
	default:
		err = errChooseFormula
	}
	go target.service.droppedFormula(target.win, data, name, err)
}
