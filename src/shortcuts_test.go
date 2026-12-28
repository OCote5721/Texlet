package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestShortcutPreferences(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"theme":"dark"}`), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.accelerator("compile") != "CmdOrCtrl+t" || v.accelerator("preamble") != "CmdOrCtrl+Shift+p" {
		t.Fatal(v.Shortcuts, err)
	}
	before, _ := v.exportKey()
	v.Shortcuts["compile"] = "shift+b"
	v.Shortcuts["history"] = "t"
	if err = writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	got, err := readSettings(dir)
	if err != nil || !reflect.DeepEqual(got, v) || got.accelerator("compile") != "CmdOrCtrl+Shift+b" {
		t.Fatal(got.Shortcuts, err)
	}
	if after, _ := got.exportKey(); before != after {
		t.Fatal("shortcut changed export")
	}
	s := DesktopService{prefs: got}
	delete(s.Settings().Shortcuts, "compile")
	if s.Settings().shortcut("compile") != "shift+b" {
		t.Fatal("shortcut overrides shared with caller")
	}
	for _, bad := range []map[string]string{
		{"compile": "s"}, {"compile": "shift+p"}, {"compile": "c"}, {"compile": "j"}, {"compile": "u"}, {"compile": "q"},
		{"compile": "r", "history": "r"}, {"bogus": "b"}, {"open": "b"}, {"compile": "cmd+b"}, {"compile": ""},
	} {
		got.Shortcuts = bad
		if err = writeSettings(dir, got); err == nil {
			t.Errorf("accepted invalid shortcuts: %v", bad)
		}
	}
	if kept, err := readSettings(dir); err != nil || !reflect.DeepEqual(kept, v) {
		t.Fatal("invalid save replaced settings")
	}
	if err = os.WriteFile(path, []byte(`{"theme":"dark","defaultPreamble":"custom","shortcuts":{"compile":"shift+h"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	fixed, err := readSettings(dir)
	if err == nil || fixed.shortcut("compile") != "t" || fixed.Theme != "dark" || fixed.Preambles[0].Source != "custom" {
		t.Fatal("shortcut recovery lost unrelated settings", fixed, err)
	}
}

func TestRecorderAndLogWindowScope(t *testing.T) {
	s := &DesktopService{}
	settings, prefs := editorForTest(t, s)
	editor, w := editorForTest(t, s)
	s.preferences = prefs
	s.editors.add(w)
	if s.RecordShortcut(editor, 1) || s.RecordShortcut(t.Context(), 1) || s.RecordShortcut(settings, -1) || s.RecordShortcut(settings, 1<<31-1) {
		t.Fatal("accepted a recording outside settings or with an invalid session")
	}
	if s.CopyCompileLog(settings, "log") || s.CopyCompileLog(t.Context(), "log") || s.CopyCompileLog(editor, "") {
		t.Fatal("copied an empty log or a log outside the editor")
	}
}
