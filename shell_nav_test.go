package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/settings"
)

func TestAutoRail(t *testing.T) {
	a, _, tt := newTestApp(t)
	frames(tt)
	if a.railMode() {
		t.Fatal("rail at the default size")
	}
	tt.Resize(windowMinWidth, windowMinHeight)
	frames(tt)
	if !a.railMode() || !has(tt, "Show the sidebar") {
		t.Fatal("no rail in a narrow window")
	}
	if a.prefs.Appearance.Rail || a.prefs.Appearance.RailChosen {
		t.Error("the automatic rail was saved")
	}
	// The user's choice wins, at any width.
	click(t, tt, "Show the sidebar")
	if a.railMode() || !a.prefs.Appearance.RailChosen {
		t.Fatalf("chose the sidebar: rail %v %+v", a.railMode(), a.prefs.Appearance)
	}
	tt.Resize(windowWidth, windowHeight)
	frames(tt)
	click(t, tt, "Show icons only")
	if !a.railMode() {
		t.Fatal("chose the rail")
	}
	// Settings → Appearance: back to automatic.
	a.navigate("/settings/appearance")
	click(t, tt, "Automatic")
	if ap := a.settings.Get().Appearance; ap.Rail || ap.RailChosen || a.railMode() {
		t.Fatalf("automatic: %+v", ap)
	}
	click(t, tt, "Icons only")
	if ap := a.settings.Get().Appearance; !ap.Rail || !ap.RailChosen {
		t.Fatalf("icons only: %+v", ap)
	}
	click(t, tt, "Names and icons")
	if ap := a.settings.Get().Appearance; ap.Rail || !ap.RailChosen {
		t.Fatalf("names and icons: %+v", ap)
	}
	// An older document's rail stays a rail.
	if !(&app{shellState: shellState{prefs: settings.Settings{Appearance: settings.Appearance{Rail: true}}}}).railMode() {
		t.Error("older rail")
	}
}

func TestStartHidden(t *testing.T) {
	on := settings.General{MenuBar: true, CloseToTray: true}
	if startHidden(false, on) || !startHidden(true, on) {
		t.Error("menu bar and close to tray")
	}
	if startHidden(true, settings.General{MenuBar: false, CloseToTray: true}) || startHidden(true, settings.General{MenuBar: true}) {
		t.Error("a window that would not come back")
	}
}

// The sidebar's icons are grey, the chosen page's in the text colour on
// the pressed grey, also while the sidebar has the focus (a click gives
// it) and under the pointer: MyGo 1.0 draws a SidebarItem's icon in the
// accent, the chosen one's in the accent's text colour (white) while the
// sidebar has the focus (thread #205).
func TestSidebarIconColours(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, _, tt := newTestApp(t)
		tt.SetDark(dark)
		a.navigate("/home")
		frames(tt)
		home, ok := tt.Find(pageTitle("/home"))
		if !ok {
			t.Fatal("no Home in the sidebar")
		}
		tt.ClickAt(ui.Point{X: home.X + home.W/2, Y: home.Y + home.H/2}) // the focus, the pointer over it
		frames(tt)
		if !tt.Focused(pageTitle("/home")) && !tt.Focused("Sections") {
			t.Fatalf("dark %v: a click on the sidebar did not focus it", dark)
		}
		history, _ := tt.Find(pageTitle("/history"))
		img := tt.Image()
		text, grey := lightTokens.Text, lightTokens.Text2
		if dark {
			text, grey = darkTokens.Text, darkTokens.Text2
		}
		for _, c := range []struct {
			name string
			r    ui.Rect
			want [3]uint8
		}{{"Home (chosen)", home, [3]uint8{text.R, text.G, text.B}}, {"History", history, [3]uint8{grey.R, grey.G, grey.B}}} {
			got, ok := inkNear(img, c.r, c.want)
			if !ok {
				t.Errorf("dark %v: %s's icon is not in %v (its ink: %v)", dark, c.name, c.want, got)
			}
		}
	}
}

// rgb is a colour's channels, 0–255.
func rgb(c interface{ RGBA() (r, g, b, a uint32) }) [3]uint8 {
	r, g, b, _ := c.RGBA()
	return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

// inkNear looks in the icon's place of a sidebar item at r (left of its
// label) for a pixel within a few levels of want, and says which ink it
// found farthest from the ground otherwise.
func inkNear(img image.Image, r ui.Rect, want [3]uint8) ([3]uint8, bool) {
	sx := float32(img.Bounds().Dx()) / float32(windowWidth)
	var far [3]uint8
	for y := r.Y + r.H*0.25; y < r.Y+r.H*0.75; y++ {
		for x := r.X; x < r.X+32 && x < r.X+r.W; x++ {
			got := rgb(img.At(int(x*sx), int(y*sx)))
			d := 0
			for i := range 3 {
				d = max(d, abs(int(got[i])-int(want[i])))
			}
			if d <= 12 {
				return got, true
			}
			far = got
		}
	}
	return far, false
}
