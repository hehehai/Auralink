package main

// The logs' order (the family's log-selection spec, "Order"): the newest
// line first, at the top, so that the view opens on what just happened.
// A list showing its top follows the lines that come: they appear there.
// A list the user scrolled down, reading older lines, keeps them where
// they are as lines come above (List keeps its place by the line at
// its top, keyed by Seq), and a pill over its top says how many came since
// it last showed its top; a click goes back there.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// logView is which list: the Logs page's or the panel's, each with its own
// place.
type logView int

const (
	logPage logView = iota
	logPanel
)

func viewOf(panel bool) logView {
	if panel {
		return logPanel
	}
	return logPage
}

// logListView is a list's place.
type logListView struct {
	// scroll is the list's offset (TrackScroll): 0 at the top. A drag
	// near the edges moves it (logsAutoScroll).
	scroll *ui.ScrollState
	// seen is the newest line the list showed at its top: the lines
	// after it are new to the user.
	seen *ui.Signal[uint64]
	// scrollTop scrolls the active list back to row 0.
	scrollTop func()
}

func (o *logListView) init() {
	if o.scroll == nil {
		o.scroll = ui.NewScrollState()
	}
	if o.seen == nil {
		o.seen = ui.NewSignal[uint64](0)
	}
}

// logAtTop is how far from the top (DIPs) the list still shows it.
const logAtTop = 1

// logsFollow keeps the list at its top when new lines arrive while the list
// is already at the top.
func (a *app) logsFollow(o *logListView, lines []core.LogEntry) {
	o.init()
	if len(lines) == 0 || o.scroll.Y() > logAtTop {
		return
	}
	if newest := lines[0].Seq; newest > o.seen.Peek() {
		if o.scrollTop != nil {
			o.scrollTop()
		}
		o.seen.Set(newest)
	}
}

// newLines is how many lines came since the list last showed its top.
func newLines(o *logListView, lines []core.LogEntry) int {
	o.init()
	seen := o.seen.Get()
	n := 0
	for _, e := range lines {
		if e.Seq <= seen {
			break
		}
		n++
	}
	return n
}

// newLinesPill shows, over the top of a list scrolled down, how many lines
// came since it showed its top; a click scrolls back up. Inside the
// list's area, after the list.
func (a *app) newLinesPill(o *logListView, getLines func() []core.LogEntry) {
	o.init()

	t := viewTheme()
	ui.Show(
		func() bool {
			lines := getLines()
			return o.scroll.Y() > logAtTop && newLines(o, lines) > 0
		},
		func() {
			label := func() string {
				n := newLines(o, getLines())
				return i18n.N(n, "%d new line", "%d new lines", n)
			}
			// The row spans the list's width to centre the pill, and lets the
			// pointer through to the lines beside it.
			ui.Row().Style(s.Position(s.Absolute), s.Top(px(t, 8)), s.Left(0), s.Right(0), s.Justify(s.Center)).PassThrough(true).Children(func() {
				b := ui.ButtonBase().Key("logs-new-lines").Style(
					s.Padding(px(t, 4), px(t, 10)),
					s.Gap(px(t, 4)),
					s.Align(s.Center),
					s.Radius(px(t, 12)),
					s.Background(uiTok.Ink),
					s.Hover(s.Background(uiTok.InkHover)),
				).Label(label).Tooltip(i18n.T("Show the newest lines"))
				b.Children(func() {
					ui.Icon(icons.AltArrowUp.Linear).Style(s.Width(px(t, 12)), s.Height(px(t, 12)), s.TextColor(uiTok.OnInk))
					ui.Text(label).Style(s.FontSize(px(t, fsMicro)), s.FontWeight(600), s.TextColor(uiTok.OnInk), s.SingleLine(true))
				})
				b.OnClick(func() {
					if o.scrollTop != nil {
						o.scrollTop()
					}
					if lines := getLines(); len(lines) > 0 {
						o.seen.Set(lines[0].Seq)
					}
				})
			})
		},
	)
}
