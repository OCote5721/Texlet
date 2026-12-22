package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettings(t *testing.T) {
	old := product
	defer func() { product = old }()
	product.Tray = true
	dir := t.TempDir()
	read := func(want Settings) {
		t.Helper()
		got, err := readSettings(dir)
		if err != nil || got != want {
			t.Fatalf("got %+v %v, want %+v", got, err, want)
		}
	}
	read(defaults())
	file := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(file, []byte(`{"theme":"dark"}`), 0600); err != nil {
		t.Fatal(err)
	}
	read(Settings{"dark", true})
	for _, v := range []Settings{{"light", false}, {"system", true}} {
		if err := writeSettings(dir, v); err != nil {
			t.Fatal(err)
		}
		read(v)
	}
	if err := writeSettings(dir, Settings{"none", false}); err == nil {
		t.Fatal("invalid theme accepted")
	}
	read(defaults())
	product.Tray = false
	read(Settings{"system", false})
	if err := os.WriteFile(file, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := readSettings(dir); err == nil || got != defaults() {
		t.Fatal("corruption not reported")
	}
}
