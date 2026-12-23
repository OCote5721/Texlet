package main

/*
#include <stdlib.h>
#include <stdint.h>
int texletCopyPDF(const void *data, size_t len, const char *board);
int texletDragPDF(void *window, const void *data, size_t len, uintptr_t token);
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func copyPDF(data []byte) error {
	return copyToPasteboard(data, "")
}

// A named pasteboard allows testing without replacing the user's clipboard.
func copyToPasteboard(data []byte, name string) error {
	return application.InvokeSyncWithError(func() error {
		board := C.CString(name)
		defer C.free(unsafe.Pointer(board))
		if C.texletCopyPDF(unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data)), board) == 0 {
			return errors.New("无法复制 PDF，请尝试导出文件")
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

func dragPDF(win *application.WebviewWindow, data []byte, completed func()) error {
	return application.InvokeSyncWithError(func() error {
		handle := cgo.NewHandle(completed)
		if C.texletDragPDF(win.NativeWindow(), unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data)), C.uintptr_t(handle)) == 0 {
			handle.Delete()
			return errors.New("未能开始拖出，请按住鼠标重试或使用复制")
		}
		return nil
	})
}
