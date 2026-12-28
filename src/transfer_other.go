//go:build !darwin

package main

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errFileOnly = errors.New("当前平台请先导出文件，再从文件管理器插入")

func (exportFormat) copyToPasteboard([]byte, string) error                 { return errFileOnly }
func (exportFormat) drag(*application.WebviewWindow, []byte, func()) error { return errFileOnly }
