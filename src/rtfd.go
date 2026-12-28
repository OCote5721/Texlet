package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"texlet.local/app/internal/latexit"
)

// RTFD is a package. Let AppKit take the natural dimensions from the PDF.
// Never replace an existing directory (even one named *.rtfd).
func writeRTFD(path string, pdf []byte) error {
	if err := os.Mkdir(path, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("同名文件或目录已存在，请换一个名称")
		}
		return err
	}
	rtf := "{\\rtf1\\ansi\\cocoartf2907 {{\\NeXTGraphic TeXlet.pdf \\appleattachmentpadding0\n}\xac}}"
	for _, entry := range []struct {
		name string
		data []byte
	}{{"TeXlet.pdf", pdf}, {"TXT.rtf", []byte(rtf)}} {
		name := filepath.Join(path, entry.name)
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			_, err = f.Write(entry.data)
			err = errors.Join(err, f.Close())
			if err != nil {
				os.Remove(name)
			}
		}
		if err != nil {
			if entry.name == "TXT.rtf" {
				os.Remove(filepath.Join(path, "TeXlet.pdf"))
			}
			os.Remove(path)
			return err
		}
	}
	return nil
}

// Inspect only a single regular PDF attachment. Never interpret the RTF,
// resolve paths from its contents, or unarchive a foreign flat RTFD.
func readRTFD(path string) ([]byte, error) {
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, errChooseFormula
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return nil, errChooseFormula
	}
	defer dir.Close()
	entries, err := dir.ReadDir(65)
	if err != nil && err != io.EOF || len(entries) > 64 {
		return nil, errChooseFormula
	}
	var name string
	for _, e := range entries {
		if strings.EqualFold(filepath.Ext(e.Name()), ".pdf") {
			if name != "" {
				return nil, errors.New("请选择只含一个 PDF 附件的 RTFD")
			}
			name = e.Name()
		}
	}
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errChooseFormula
	}
	if info.Size() > latexit.MaxFile {
		return nil, latexit.ErrLimit
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, errChooseFormula
	}
	return readOpened(file)
}
