package main

import (
	"sort"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/uitext"
)

// VoxtMini's user's screenshot (threads/204-user-1213), from the same
// code here: a History row clicked took the keyboard itself (Focus), which drew
// a focus ring and scrolled the row into view, over the row under it. A
// row clicked keeps its place: the rows start at the list's top, do not
// overlap, no ring shows for a click, and ⌘C and ⌫ act on it.

// rowsInList fails unless rows (their bounds, any order) lie inside list
// from its top and do not overlap.
func rowsInList(t *testing.T, what string, list ui.Rect, rows []ui.Rect) {
	t.Helper()
	if len(rows) < 2 {
		t.Fatalf("%s: %d rows", what, len(rows))
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Y < rows[j].Y })
	if rows[0].Y < list.Y-0.5 {
		t.Errorf("%s: the first row at y %.1f, above the list's top %.1f", what, rows[0].Y, list.Y)
	}
	for i := 1; i < len(rows); i++ {
		if prev := rows[i-1]; rows[i].Y < prev.Y+prev.H-0.5 {
			t.Errorf("%s: row %d (y %.1f) overlaps the row above it (y %.1f, h %.1f)", what, i, rows[i].Y, prev.Y, prev.H)
		}
	}
}

// accentOn counts the pixels of the accent along the horizontal line y of
// r: a focus ring drawn there.
func accentOn(tt *ui.Tester, r ui.Rect, y float32) int {
	img := tt.Image()
	sx := float32(img.Bounds().Dx()) / float32(windowWidth)
	acc := lightTokens.Accent
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	n := 0
	for x := r.X + 2; x < r.X+r.W-2; x++ {
		c := img.RGBAAt(int(x*sx), int(y*sx))
		if d(c.R, acc.R)+d(c.G, acc.G)+d(c.B, acc.B) < 60 {
			n++
		}
	}
	return n
}

func TestHistoryRowClickedKeepsItsPlace(t *testing.T) {
	a, _, tt := newTestApp(t)
	tt.SetPreferences(ui.Preferences{TextScale: 1, FullKeyboardAccess: false})
	seedHistory(t, a)
	a.navigate("/history")
	frames(tt)
	list := a.hist.list
	if len(list) < 3 {
		t.Fatalf("%d entries", len(list))
	}
	first, _ := uitext.EntryTitle(list[0])
	click(t, tt, first)
	frames(tt)
	var rows []ui.Rect
	for _, e := range list[:3] {
		title, _ := uitext.EntryTitle(e)
		n, ok := tt.AccessByRole(ui.RoleButton, title)
		if !ok {
			t.Fatalf("no row %q", title)
		}
		rows = append(rows, n.Bounds)
	}
	l, ok := tt.AccessByRole(ui.RoleList, "History")
	if !ok {
		t.Fatal("no History list")
	}
	rowsInList(t, "History", l.Bounds, rows)
	r := rows[0]
	if n := accentOn(tt, r, r.Y+1) + accentOn(tt, r, r.Y-1) + accentOn(tt, r, r.Y-2); n > 20 {
		t.Errorf("a focus ring on the row clicked (%d accent pixels on its top edge)", n)
	}
	// The keys still act on it.
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	frames(tt)
	if !strings.Contains(tt.Clipboard(), "design review") {
		t.Errorf("⌘C copied %q", tt.Clipboard())
	}
	tt.Key(0, ui.KeyBackspace)
	frames(tt)
	if !a.hist.delAsk {
		t.Error("⌫ asked nothing")
	}
}
