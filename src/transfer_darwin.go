package main

/*
#include <stdlib.h>
int texletCopyPDF(const void *data, size_t len, const char *board);
int texletDragPDF(void *window, const void *data, size_t len);
*/
import "C"

import (
	"errors"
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

func dragPDF(win *application.WebviewWindow, data []byte) error {
	return application.InvokeSyncWithError(func() error {
		if C.texletDragPDF(win.NativeWindow(), unsafe.Pointer(unsafe.SliceData(data)), C.size_t(len(data))) == 0 {
			return errors.New("未能开始拖出，请按住鼠标重试或使用复制")
		}
		return nil
	})
}
