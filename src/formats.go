package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// The settings picker, native file dialogs, pasteboard and export cache share
// the same closed list. No file type or native identifier comes from a document.
type exportFormat struct {
	Value, Label, Extension, Alias, Name, UTI string
	Bitmap                                    bool
}

//go:embed frontend/src/formats.json
var formatJSON []byte

var formatList = func() []exportFormat {
	var list []exportFormat
	if err := json.Unmarshal(formatJSON, &list); err != nil {
		panic(err)
	}
	return list
}()

var formats = func() map[string]exportFormat {
	result := make(map[string]exportFormat, len(formatList))
	for _, f := range formatList {
		result[f.Value] = f
	}
	return result
}()

func (f exportFormat) accepts(ext string) bool {
	return ext != "" && (strings.EqualFold(ext, f.Extension) || strings.EqualFold(ext, f.Alias))
}

func (f exportFormat) filter() string {
	if f.Alias != "" {
		return "*" + f.Extension + ";*" + f.Alias
	}
	return "*" + f.Extension
}

func supportedExtension(ext string) bool {
	for _, f := range formats {
		if f.accepts(ext) {
			return true
		}
	}
	return false
}
