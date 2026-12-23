//go:build !darwin

package main

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errFileOnly = errors.New("当前平台请先导出 PDF，再从文件管理器插入")

func copyPDF([]byte) error                                     { return errFileOnly }
func dragPDF(*application.WebviewWindow, []byte, func()) error { return errFileOnly }
