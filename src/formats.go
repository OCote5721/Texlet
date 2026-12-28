package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// The settings picker, native file dialogs, pasteboard and export cache share
// the same closed list. No file type or native identifier comes from a document.
type exportFormat struct {
	Value, Label, Extension, Name, UTI string
}

//go:embed frontend/src/formats.json
var formatJSON []byte

var formats = func() map[string]exportFormat {
	var list []exportFormat
	if err := json.Unmarshal(formatJSON, &list); err != nil {
		panic(err)
	}
	result := make(map[string]exportFormat, len(list))
	for _, f := range list {
		result[f.Value] = f
	}
	return result
}()

func supportedExtension(ext string) bool {
	for _, f := range formats {
		if strings.EqualFold(ext, f.Extension) {
			return true
		}
	}
	return false
}
