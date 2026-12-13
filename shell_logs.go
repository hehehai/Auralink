package main

// Logs: the newest lines of the app and of the helper, as a page (/logs)
// and as a panel under any page, filtered by source and text. (From
// AudioSmith.) Lines are copied and selected as shell_logs_select.go says.

import (
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/core"
	"github.com/hehehai/Auralink/internal/helper"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/uitext"
	"github.com/hehehai/actnowkit/listsel"
)

// logLines is how many lines the logs view shows at most.
const logLines = 500

func (a *app) logsPage() {
	pageHeader(i18n.T("Logs"), nil)
	a.logsView(false)
}

// logSources are the filters of the logs view: "" every source.
var logSources = []string{"", "app", helper.LogSource}

// visibleLogs are the lines the filters select, the newest first: the
// order the view shows (copies go back to the log's order, copyLogLines).
func (a *app) visibleLogs() []core.LogEntry {
	a.logsRev.Get()
	src := a.logsSource.Get()
	lines := a.logs.Tail(logLines*4, src)
	q := strings.ToLower(strings.TrimSpace(a.logsQuery.Get()))
	var out []core.LogEntry
	for _, e := range slices.Backward(lines) {
		if q == "" || strings.Contains(strings.ToLower(e.Message), q) || strings.Contains(strings.ToLower(e.Source), q) {
			out = append(out, e)
			if len(out) == logLines {
				break
			}
		}
	}
	return out
}

// logsView shows the log; panel is the compact form under a page.
func (a *app) logsView(panel bool) {
	c := ui.Current()
	t := viewTheme()
	selRev := a.logSel.ensureRev()
	linesMemo := ui.NewMemoFunc(a.visibleLogs, nil)
	getLines := func() []core.LogEntry { return linesMemo.Get() }

	ui.Effect(func() {
		lines := linesMemo.Get()
		before := a.logSel.m.Count()
		a.logSel.m.Prune(logSeqs(lines))
		if a.logSel.m.Count() != before {
			a.logSel.bump()
		}
	})

	var labels []string
	for _, src := range logSources {
		labels = append(labels, uitext.LogSourceLabel(src))
	}
	chosen := ui.NewSignal(uitext.LogSourceLabel(a.logsSource.Peek()))
	ui.Watch(func() string { return a.logsSource.Get() }, func(src, _ string) {
		chosen.Set(uitext.LogSourceLabel(src))
	})

	ui.Row().Style(style.Padding(px(t, 6), px(t, sp3), px(t, 6), px(t, sp6)), style.Gap(px(t, 6)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		if panel {
			ui.Text(i18n.T("Logs")).Style(style.FontWeight(600), style.FontSize(px(t, fsCaption)), style.SingleLine(true), style.NoShrink(true))
		}
		ui.Select(chosen, labels).Key("logs-source").Label(i18n.T("Source")).Style(style.MinWidth(px(t, 110)), style.Shrink(1)).OnChange(func() {
			lbl := chosen.Peek()
			for _, src := range logSources {
				if uitext.LogSourceLabel(src) == lbl {
					a.logsSource.Set(src)
					break
				}
			}
		})
		ui.TextInput(a.logsQuery).Placeholder(i18n.T("Filter")).Key("logs-search").Style(style.Width(px(t, 200)), style.Shrink(1), style.MinWidth(px(t, 80))).Label(i18n.T("Filter the logs"))
		ui.Spacer()
		ui.Show(
			func() bool {
				selRev.Get()
				linesMemo.Get()
				return a.logSel.m.Count() > 0
			},
			func() {
				ui.Row().Style(style.Gap(px(t, 6)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					// While lines are selected: how many, Copy and Deselect.
					ui.Text(func() string {
						selRev.Get()
						n := a.logSel.m.Count()
						return i18n.N(n, "%d line selected", "%d lines selected", n)
					}).Style(style.FontSize(px(t, fsMicro)), style.FontWeight(600), style.TextColor(uiTok.AccentInk), style.SingleLine(true), style.NoShrink(true))
					quietButton(icons.Copy, i18n.T("Copy")).Key("logs-copy-sel").Tooltip(func() string {
						selRev.Get()
						n := a.logSel.m.Count()
						return i18n.N(n, "Copy %d selected line", "Copy %d selected lines", n)
					}).OnClick(func() {
						a.copyLogLines(c, listsel.Items(&a.logSel.m, getLines(), entrySeq))
					})
					quietButton(icons.Close, i18n.T("Deselect")).Key("logs-deselect").OnClick(func() {
						a.logSel.m.Clear()
						a.logSel.bump()
					})
				})
			},
			func() {
				ui.Row().Style(style.Gap(px(t, 6)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					ui.Text(func() string {
						n := len(linesMemo.Get())
						return i18n.N(n, "%d line", "%d lines", n)
					}).Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3), style.SingleLine(true))
					iconButton(icons.Copy, i18n.T("Copy all lines shown")).Key("logs-copy-all").Disabled(func() bool {
						return len(linesMemo.Get()) == 0
					}).OnClick(func() {
						a.copyLogLines(c, getLines())
					})
				})
			},
		)
		if path := a.logs.Path(); path != "" {
			iconButton(icons.FolderOpen, i18n.T("Open log file")).Key("logs-open-file").OnClick(func() {
				mygo.Shell.OpenPath(path)
			})
		}
		if panel {
			iconButton(icons.Close, i18n.T("Close")).Key("logs-panel-close").OnClick(func() {
				a.logsPanel.Set(false)
			})
		}
	})
	ui.Divider()
	ui.Show(
		func() bool { return len(linesMemo.Get()) == 0 },
		func() {
			ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Text(i18n.T("No log lines yet.")).Style(style.TextColor(style.Palette.TextMuted))
			})
		},
		func() {
			a.logRows(linesMemo, viewOf(panel))
		},
	)
}

// logRows are the lines, the newest first, in a list that keeps its place
// as lines come (shell_logs_order.go) and that the pointer selects
// (shell_logs_select.go): the line under it lit, the lines selected in the
// accent's tint.
func (a *app) logRows(linesMemo *ui.Memo[[]core.LogEntry], v logView) {
	c := ui.Current()
	t := c.Theme()
	s := &a.logSel
	selRev := s.ensureRev()
	o := &s.views[v]
	o.init()
	if s.rowEls == nil {
		s.rowEls = map[uint64]ui.Element{}
	}
	getLines := func() []core.LogEntry { return linesMemo.Get() }

	ui.Column().Key("logs-area").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		listEl := ui.List(linesMemo, entrySeq, func(e core.LogEntry, r ui.ListRow) {
			color := style.Palette.Text
			switch e.Level {
			case core.SeverityError:
				color = style.Palette.Danger
			case core.SeverityWarning:
				color = style.Palette.Warning
			case core.SeverityDebug:
				color = uiTok.Text3
			}
			seq := e.Seq
			row := ui.Row().Style(
				style.Gap(px(t, 8)),
				style.Padding(px(t, 1), px(t, 4)),
				style.Radius(px(t, 4)),
				style.Dynamic(func() style.Attr {
					selRev.Get()
					pressing := s.m.Pressed()
					selected := s.m.IsSelected(seq)
					if selected {
						if pressing {
							return style.Background(uiTok.Selected)
						}
						return style.Of(style.Background(uiTok.Selected), style.Hover(style.Background(uiTok.SelectedHover)))
					}
					if pressing {
						return style.Attr{}
					}
					return style.Hover(style.Background(uiTok.Hover))
				}),
			)
			s.rowEls[seq] = row
			ui.OnCleanup(func() {
				if s.rowEls[seq] == row {
					delete(s.rowEls, seq)
				}
			})
			a.logRowMenu(c, row, e, getLines)
			row.Children(func() {
				ui.Text(e.Time.Format("15:04:05")).Style(style.Font("monospace"), style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3), style.NoShrink(true))
				ui.Text(e.Source).Style(style.Font("monospace"), style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text2), style.Width(px(t, 80)), style.NoShrink(true), style.SingleLine(true), style.Ellipsis("…"))
				// Not Selectable: the pointer chooses lines, not characters.
				ui.Text(e.Message).Style(style.Font("monospace"), style.FontSize(px(t, 11)), style.TextColor(color), style.Grow(1), style.MinWidth(0))
			})
		}).KeepOffset(func() bool { return o.scroll.Y() <= logAtTop })
		list := listEl.Key("logs-rows")

		// No ring: a click on the lines focuses the list (for ⌘C, ⌘A), and
		// a click is not keyboard navigation, which macOS draws none for.
		list.TrackScroll(o.scroll).Style(
			style.Grow(1),
			style.MinHeight(0),
			style.Padding(px(t, 5), px(t, sp3-4), px(t, 5), px(t, sp6-4)),
		).Focusable().FocusRing(false).Label(i18n.T("Log lines"))

		o.scrollTop = func() { listEl.ScrollTo(0, style.Start) }
		s.listEl = list
		list.OnPointer(a.logsPointer(c, getLines))
		a.logsKeys(c, list, getLines)

		ui.Watch(func() uint64 {
			lines := linesMemo.Get()
			if len(lines) == 0 {
				return 0
			}
			return lines[0].Seq
		}, func(_, _ uint64) {
			a.logsFollow(o, linesMemo.Peek())
		})

		ui.OnFrame(func(ui.Frame) bool {
			if s.m.Dragging() {
				if logsAutoScroll(t, s.drag.y, s.drag.h, o.scroll) {
					s.refreshSpans()
					lines := getLines()
					seq, ok := s.hit(s.drag.y, true)
					if s.m.Move(s.drag.x, s.drag.y, seq, ok, logSeqs(lines)) {
						s.bump()
					}
				}
			}
			return true
		})

		a.newLinesPill(o, getLines) // over the list's top
	})
}

// mygoClipboard copies text through the window's context.
func mygoClipboard(text string) {
	ui.Current().WriteClipboard(text)
}
