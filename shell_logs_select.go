package main

// The logs view's lines, chosen as in Finder (actnowkit's listsel, the
// ActNow family's log-selection spec): a click copies its line, Shift-
// click selects from that line, ⌘-click adds or takes out one, dragging
// selects the lines it passes, ⌘A every line shown and Esc none. Copying
// clears the selection. The context menu (right-click, Control-click)
// copies the line, the selection or every line shown.
//
// The rows' list takes the pointer (OnPointer) and resolves hits against
// the currently mounted rows' bounds. The list shows the newest line first
// (shell_logs_order.go); copies are in the log's order, the oldest first.

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/logs"
	"github.com/hehehai/actnowkit/listsel"
)

// logSelection is the logs view's selection, with the app's state.
type logSelection struct {
	m      listsel.Model[uint64] // by core.LogEntry.Seq
	selRev *ui.Signal[int]
	// rowEls maps currently mounted row Seq to its Element for hit-testing.
	rowEls map[uint64]ui.Element
	listEl ui.Element
	// spans are where the rows were in the list's box (top to bottom),
	// and origin where the list was in the window (used by hit and logs_check).
	spans  []logSpan
	origin ui.Rect
	// views are the page's and the panel's lists (shell_logs_order.go).
	views [2]logListView
	// drag is where the pointer was in the list's box, and the box's
	// height, while a drag selects: for logsAutoScroll.
	drag struct{ x, y, h float32 }
}

func (s *logSelection) ensureRev() *ui.Signal[int] {
	if s.selRev == nil {
		s.selRev = ui.NewSignal(0)
	}
	return s.selRev
}

func (s *logSelection) bump() {
	r := s.ensureRev()
	r.Set(r.Peek() + 1)
}

type logSpan struct {
	seq         uint64
	top, bottom float32
}

// logSeqs are the keys of lines, in their order.
func logSeqs(lines []core.LogEntry) []uint64 {
	out := make([]uint64, len(lines))
	for i, e := range lines {
		out[i] = e.Seq
	}
	return out
}

func entrySeq(e core.LogEntry) uint64 { return e.Seq }

// refreshSpans rebuilds s.spans and s.origin from the currently mounted rows.
func (s *logSelection) refreshSpans() {
	s.spans = s.spans[:0]
	if !s.listEl.Valid() {
		return
	}
	origin := s.listEl.Bounds()
	s.origin = origin
	for seq, el := range s.rowEls {
		if !el.Valid() {
			continue
		}
		if b := el.Bounds(); b.H > 0 {
			s.spans = append(s.spans, logSpan{seq: seq, top: b.Y - origin.Y, bottom: b.Y + b.H - origin.Y})
		}
	}
	slices.SortFunc(s.spans, func(a, b logSpan) int { return cmp.Compare(a.top, b.top) })
}

// logsPointer handles pointer press/move/release on the logs list.
func (a *app) logsPointer(c *ui.Context, getLines func() []core.LogEntry) func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		s := &a.logSel
		if ev.Button != 0 && ev.Kind != ui.PointerCancel {
			return
		}
		s.refreshSpans()
		lines := getLines()
		order := logSeqs(lines)
		switch ev.Kind {
		case ui.PointerPress:
			seq, ok := s.hit(ev.Y, false)
			if !ok {
				if !s.m.Empty() {
					s.m.Clear()
					s.bump()
				}
				return
			}
			var mods listsel.Mods
			if ev.Mods&ui.Shift != 0 {
				mods |= listsel.Extend
			}
			if ev.Mods&ui.Cmd != 0 {
				mods |= listsel.Toggle
			}
			s.m.Press(seq, ev.X, ev.Y, mods)
			s.drag.x, s.drag.y, s.drag.h = ev.X, ev.Y, s.origin.H
			s.bump()
		case ui.PointerMove:
			if !s.m.Pressed() {
				return
			}
			s.drag.x, s.drag.y, s.drag.h = ev.X, ev.Y, s.origin.H
			seq, ok := s.hit(ev.Y, true)
			if s.m.Move(ev.X, ev.Y, seq, ok, order) {
				s.bump()
			}
		case ui.PointerRelease:
			if !s.m.Pressed() {
				return
			}
			seq, ok := s.hit(ev.Y, true)
			s.m.Move(ev.X, ev.Y, seq, ok, order)
			in, k := s.m.Release(order)
			if in == listsel.CopyRow {
				for _, e := range lines {
					if e.Seq == k {
						a.copyLogLines(c, []core.LogEntry{e})
						break
					}
				}
			}
			s.bump()
		case ui.PointerCancel:
			if s.m.Cancel() {
				s.bump()
			}
		}
	}
}

// hit returns the row at y in the column (a row takes the gap above it).
// Above the first row and under the last, clamp gives those (a drag's
// rows); else there is none.
func (s *logSelection) hit(y float32, clamp bool) (uint64, bool) {
	n := len(s.spans)
	if n == 0 {
		return 0, false
	}
	if y < s.spans[0].top {
		return s.spans[0].seq, clamp
	}
	for _, sp := range s.spans {
		if y < sp.bottom {
			return sp.seq, true
		}
	}
	return s.spans[n-1].seq, clamp
}

// logsAutoScroll scrolls the list (its ScrollState st) while a drag holds
// the pointer within 24 DIPs of its top or bottom edge (or past them),
// faster farther on.
func logsAutoScroll(t *ui.Theme, y, h float32, st *ui.ScrollState) bool {
	if h <= 0 || st == nil {
		return false
	}
	edge := px(t, 24)
	var dy float32
	switch {
	case y < edge:
		dy = y - edge
	case y > h-edge:
		dy = y - (h - edge)
	default:
		return false
	}
	step := min(max(abs32(dy)/3, 2), 24)
	if dy < 0 {
		step = -step
	}
	curY := st.Y()
	nextY := min(max(curY+step, 0), st.MaxY())
	if nextY == curY {
		return false
	}
	st.ScrollTo(st.X(), nextY)
	return true
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// copyLogLines copies lines as the log file has them, the oldest first
// whatever order they show in, says how many, and clears the selection.
func (a *app) copyLogLines(c *ui.Context, lines []core.LogEntry) {
	if len(lines) == 0 {
		return
	}
	lines = slices.SortedFunc(slices.Values(lines), func(x, y core.LogEntry) int { return cmp.Compare(x.Seq, y.Seq) })
	c.WriteClipboard(listsel.Text(lines, logs.Format))
	a.toast(i18n.N(len(lines), "Copied %d line", "Copied %d lines", len(lines)))
	a.logSel.m.Clear()
	a.logSel.bump()
}

// logsKeys gives the rows' list ⌘A, ⌘C and Esc while it has the focus
// (on macOS the Edit menu takes ⌘A and ⌘C via ObserveInput).
func (a *app) logsKeys(c *ui.Context, col ui.Element, getLines func() []core.LogEntry) {
	s := &a.logSel
	col.OnShortcut(ui.Cmd, ui.KeyA, func() {
		if lines := getLines(); len(lines) > 0 {
			s.m.SelectAll(logSeqs(lines))
			s.bump()
		}
	})
	col.OnShortcut(ui.Cmd, ui.KeyC, func() {
		if !s.m.Empty() {
			a.copyLogLines(c, listsel.Items(&s.m, getLines(), entrySeq))
		}
	})
	col.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEscape && ev.Mods == 0 && (s.m.Pressed() || !s.m.Empty()) {
			if !s.m.Cancel() {
				s.m.Clear()
			}
			s.bump()
			return true
		}
		return false
	})
	col.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputCommand {
			return
		}
		lines := getLines()
		switch {
		case ev.Text == "copy" && !s.m.Empty():
			a.copyLogLines(c, listsel.Items(&s.m, lines, entrySeq))
		case ev.Text == "selectAll" && len(lines) > 0:
			s.m.SelectAll(logSeqs(lines))
			s.bump()
		}
	})
}

// logRowMenu is a row's context menu: this line, the lines selected, every
// line shown.
func (a *app) logRowMenu(c *ui.Context, row ui.Element, e core.LogEntry, getLines func() []core.LogEntry) {
	row.ContextMenu(func(m *ui.Menu) {
		s := &a.logSel
		lines := getLines()
		m.Item(i18n.T("Copy this line")).OnClick(func() {
			a.copyLogLines(c, []core.LogEntry{e})
		})
		if n := s.m.Count(); n > 0 {
			m.Item(i18n.N(n, "Copy %d selected line", "Copy %d selected lines", n)).Shortcut(ui.Cmd, ui.KeyC).OnClick(func() {
				a.copyLogLines(c, listsel.Items(&s.m, lines, entrySeq))
			})
		}
		m.Item(i18n.T("Copy all lines shown")).OnClick(func() {
			a.copyLogLines(c, lines)
		})
	})
}

// logsCheck is the logs' screenshot run of -tags logscheck builds
// (logs_check.go, scripts/mac-logs-shots.sh); nil in the others.
var logsCheck func(dir string)
