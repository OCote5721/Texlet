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
		{"compile": "r", "history": "r"}, {"bogus": "b"}, {"open": "b"}, {"compile": "cmd+b"}, {"open": ""},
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

func TestClearedShortcutOverrides(t *testing.T) {
	dir := t.TempDir()
	v := defaults()
	// Multiple empty bindings must not collide, including after a restart.
	v.Shortcuts = map[string]string{"compile": "", "history": "", "duplicate": "t"}
	if err := writeSettings(dir, v); err != nil {
		t.Fatal(err)
	}
	got, err := readSettings(dir)
	if err != nil || !reflect.DeepEqual(got.Shortcuts, v.Shortcuts) {
		t.Fatal(got.Shortcuts, err)
	}
	if got.accelerator("compile") != "" || got.accelerator("history") != "" ||
		got.accelerator("duplicate") != "CmdOrCtrl+t" || got.shortcut("compile-enter") != "enter" {
		t.Fatal("cleared or reassigned shortcut did not survive reload")
	}
	delete(got.Shortcuts, "compile")
	if got.checkShortcuts() == nil {
		t.Fatal("restoring a single default would shadow another command")
	}
	got.Shortcuts = map[string]string{}
	if err := writeSettings(dir, got); err != nil {
		t.Fatal(err)
	}
	reset, err := readSettings(dir)
	if err != nil || reset.shortcut("compile") != "t" || reset.shortcut("history") != "shift+h" {
		t.Fatal("defaults did not restore cleared keys", err)
	}
}

func TestOptionShortcut(t *testing.T) {
	v := defaults()
	if v.accelerator("copy") != "CmdOrCtrl+Alt+c" {
		t.Fatal(v.accelerator("copy"))
	}
	v.Shortcuts = map[string]string{"compile": "alt+c"}
	if v.checkShortcuts() == nil {
		t.Fatal("option conflict missed")
	}
	v.Shortcuts["copy"] = "shift+c"
	if err := v.checkShortcuts(); err != nil || v.accelerator("copy") != "CmdOrCtrl+Shift+c" {
		t.Fatal(err)
	}
}

func TestFormatShortcuts(t *testing.T) {
	v := defaults()
	for _, f := range formatList {
		for _, action := range []string{"copy", "save"} {
			id := action + ":" + f.Value
			if !shortcuts[id].Editable || (v.shortcut(id) != "") != (f.Value == "pdf-outlined") {
				t.Fatal(id)
			}
		}
	}
	if v.accelerator("copy:pdf-outlined") != "CmdOrCtrl+Alt+Shift+c" || v.accelerator("save:pdf-outlined") != "CmdOrCtrl+Alt+Shift+s" {
		t.Fatal("missing outlined PDF accelerators")
	}
	v.Shortcuts["copy:svg"] = "alt+shift+c"
	if v.checkShortcuts() == nil {
		t.Fatal("accepted duplicate")
	}
	v.Shortcuts["copy:pdf-outlined"] = ""
	if err := v.checkShortcuts(); err != nil {
		t.Fatal(err)
	}
}

func TestFavoriteShortcutMigration(t *testing.T) {
	if defaults().accelerator("favorite") != "CmdOrCtrl+d" {
		t.Fatal("missing favorite shortcut")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{\"shortcuts\":{\"compile\":\"d\",\"history\":\"b\"}}"), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := readSettings(dir)
	if err != nil || v.shortcut("favorite") != "" || v.shortcut("compile") != "d" || v.shortcut("history") != "b" {
		t.Fatal(v.Shortcuts, err)
	}
	v.Shortcuts["favorite"] = "d"
	if v.checkShortcuts() == nil {
		t.Fatal("accepted a conflict")
	}
}
