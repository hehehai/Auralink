package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// One toast at a time, as 0.10 showed them: a new one takes the place of
// the one showing (MyGo's DefaultToastLimit, 1 since fork 2721a3e4a).
// AURALINK_TOAST_SHOT=DIR saves the window with them as toast-limit.png.
func TestToastOneAtATime(t *testing.T) {
	a, _, tt := newTestApp(t)
	a.navigate("/home")
	frames(tt)
	for _, m := range []string{"First note", "Second note", "Third note"} {
		a.toast(m)
		frames(tt)
	}
	if !has(tt, "Third note") {
		t.Fatalf("the newest toast does not show: %q", tt.Texts())
	}
	for _, m := range []string{"First note", "Second note"} {
		if hasExact(tt, m) {
			t.Errorf("%q still shows beside the newest", m)
		}
	}
	if dir := os.Getenv("AURALINK_TOAST_SHOT"); dir != "" {
		tt.SetScale(2)
		frames(tt)
		f, err := os.Create(filepath.Join(dir, "toast-limit.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		png.Encode(f, tt.Image())
	}
}
