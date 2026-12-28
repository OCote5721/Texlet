package main

import (
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestEditorWindowLifecycle(t *testing.T) {
	size := windowSize{384, 628}
	r := editorWindows{size: size}
	first, second, settings := new(application.WebviewWindow), new(application.WebviewWindow), new(application.WebviewWindow)
	for i, w := range []*application.WebviewWindow{first, second} {
		id, n, got := r.allocate()
		if id != i+1 || n != i+1 || got != size {
			t.Fatal(n, got)
		}
		r.add(w)
	}
	snapshot := r.snapshot()
	if r.contains(settings) || r.closeLast(settings, true) {
		t.Fatal("settings counted as editor")
	}
	if r.closeLast(first, true) || r.contains(first) || !r.contains(second) {
		t.Fatal("closing first affected another editor")
	}
	if snapshot[0] != first || snapshot[1] != second {
		t.Fatal("snapshot changed after close")
	}
	third := new(application.WebviewWindow)
	if id, n, _ := r.allocate(); id != 3 || n != 3 {
		t.Fatal("closing a non-final editor reset the counter")
	}
	r.add(third)
	r.closeLast(third, false)
	if !r.closeLast(second, true) || !r.contains(second) {
		t.Fatal("last editor must remain for hide/quit policy")
	}
	if r.closeLast(second, false) || len(r.snapshot()) != 0 {
		t.Fatal("macOS must release the last editor without quitting")
	}
	if id, n, got := r.allocate(); id != 4 || n != 1 || got != size {
		t.Fatal("reopening must reset only the display number", id, n, got)
	}
}

func TestEditorPlacement(t *testing.T) {
	work := image.Rect(0, 0, 1440, 900)
	frame := image.Rect(528, 100, 912, 728)
	right := image.Rect(924, 100, 1308, 728)
	for _, tc := range []struct {
		name        string
		work, frame image.Rectangle
		pins        []image.Rectangle
		want        int
	}{
		{"no pins", work, frame, nil, 528},
		{"clear", work, frame, []image.Rectangle{right}, 528},
		{"pinned centre", work, frame, []image.Rectangle{frame}, 924},
		{"two pins", work, frame, []image.Rectangle{frame, right}, 132},
		{"narrow screen", image.Rect(0, 0, 720, 850), image.Rect(168, 100, 552, 728), []image.Rectangle{image.Rect(168, 100, 552, 728)}, 336},
		{"left monitor", work.Sub(image.Pt(1440, 0)), frame.Sub(image.Pt(1440, 0)), []image.Rectangle{frame.Sub(image.Pt(1440, 0))}, -516},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := editorLeft(tc.frame, tc.work, tc.pins, 12); got != tc.want {
				t.Fatalf("left=%d want %d", got, tc.want)
			}
		})
	}
}
