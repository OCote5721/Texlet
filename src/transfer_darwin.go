package main

/*
#include <stdlib.h>
#include <stdint.h>
int texletCopy(const void *data, size_t len, const char *uti, const char *board);
int texletDrag(void *window, const void *data, size_t len, const char *uti, const char *filename, uintptr_t token);
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// A named pasteboard allows testing without replacing the user's clipboard.
func (format exportFormat) copyToPasteboard(data []byte, name string) error {
	return application.InvokeSyncWithError(func() error {
		uti := C.CString(format.UTI)
		defer C.free(unsafe.Pointer(uti))
		board := C.CString(name)
		defer C.free(unsafe.Pointer(board))
		if C.texletCopy(unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data)), uti, board) == 0 {
			return errors.New("无法复制预览，请尝试导出文件")
		}
		return nil
	})
}

//export texletDragEnded
func texletDragEnded(token C.uintptr_t, success C.int) {
	handle := cgo.Handle(token)
	defer handle.Delete()
	if success != 0 {
		go handle.Value().(func())()
	}
}

func (format exportFormat) drag(win *application.WebviewWindow, data []byte, completed func()) error {
	return application.InvokeSyncWithError(func() error {
		uti := C.CString(format.UTI)
		defer C.free(unsafe.Pointer(uti))
		filename := C.CString("TeXlet" + format.Extension)
		defer C.free(unsafe.Pointer(filename))
		handle := cgo.NewHandle(completed)
		if C.texletDrag(win.NativeWindow(), unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data)), uti, filename, C.uintptr_t(handle)) == 0 {
			handle.Delete()
			return errors.New("未能开始拖出，请按住鼠标重试或使用复制")
		}
		return nil
	})
}
