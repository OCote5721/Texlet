package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestEditorWindowLifecycle(t *testing.T) {
	size := windowSize{384, 628}
	r := editorWindows{size: size}
	first, second, settings := new(application.WebviewWindow), new(application.WebviewWindow), new(application.WebviewWindow)
	for i, w := range []*application.WebviewWindow{first, second} {
		n, got := r.allocate()
		if n != i+1 || got != size {
			t.Fatal(n, got)
		}
		r.add(w)
	}
	snapshot := r.snapshot()
	if r.contains(settings) || r.closeLast(settings) {
		t.Fatal("settings counted as editor")
	}
	if r.closeLast(first) || r.contains(first) || !r.contains(second) {
		t.Fatal("closing first affected another editor")
	}
	if snapshot[0] != first || snapshot[1] != second {
		t.Fatal("snapshot changed after close")
	}
	if !r.closeLast(second) || !r.contains(second) {
		t.Fatal("last editor must remain for hide/quit policy")
	}
	if n, _ := r.allocate(); n != 3 {
		t.Fatal("reused editor number")
	}
}
