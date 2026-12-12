package main

// Home (/home, plan §3.1): a slogan with Transcribe's shortcut in a key
// cap; what is still missing before Auralink can work (a speech service,
// a language model, the Microphone, Accessibility, the shortcut), each
// line the way to fix it, and nothing once all is ready; until Auralink
// has given a result once, a Try area that runs a whole transcription on
// the page (Start, or the shortcut pressed while Auralink is in front);
// today's count of results and characters; the last five results, to
// copy or open in History.
//
// Today's numbers and the recent results are read from the history in the
// background: when Home shows, and again when a session keeps an entry
// (historyChanged).

import (
	"context"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/store"
	"github.com/hehehai/Auralink/internal/uitext"
)

// homeRecent is how many recent results Home lists.
const homeRecent = 5

// homeState is Home's view state.
type homeState struct {
	hm struct {
		// read: the history was read once; loading a read is on its way
		// (seq numbers them: only the last lands); stale an entry was kept
		// since.
		read, loading, stale bool
		seq                  int
		today                dayStats
		recent               []store.Entry
		err                  string
		// block says why the Try area's Start did not start.
		block *sessionNotice
		// tryOn: the Try area showed in this visit to Home (homeShowsTry).
		tryOn bool
	}
}

// dayStats are a day's finished results: how many, and their characters
// (without spaces), by feature too.
type dayStats struct {
	count, chars int
	byKind       map[store.Kind]int
}

// readHome reads the recent results and today's numbers (since midnight
// at now) from the history: entries come newest first, so it reads pages
// until one is older than today.
func readHome(ctx context.Context, h store.History, now time.Time) (dayStats, []store.Entry, error) {
	y, m, d := now.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	st := dayStats{byKind: map[store.Kind]int{}}
	var recent []store.Entry
	const page = 200
	for off := 0; ; off += page {
		es, err := h.List(ctx, store.HistoryQuery{Limit: page, Offset: off})
		if err != nil {
			return st, recent, err
		}
		older := false
		for _, e := range es {
			done := e.Status == store.StatusDone && strings.TrimSpace(e.Result) != ""
			if done && len(recent) < homeRecent {
				recent = append(recent, e)
			}
			if e.CreatedAt.Before(midnight) {
				older = true
				continue
			}
			if done {
				st.count++
				st.chars += countChars(e.Result)
				st.byKind[e.Kind]++
			}
		}
		if len(es) < page || (older && len(recent) >= homeRecent) {
			return st, recent, nil
		}
	}
}

// loadHome reads Home's numbers and recent results in the background.
func (a *app) loadHome() {
	hm := &a.hm
	hm.seq++
	hm.loading, hm.stale = true, false
	seq := hm.seq
	h := a.lib.store.History()
	a.async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		st, recent, err := readHome(ctx, h, time.Now())
		a.post(func() {
			if seq != a.hm.seq {
				return
			}
			hm := &a.hm
			hm.loading, hm.read = false, true
			if err != nil {
				hm.err = err.Error()
				return
			}
			hm.today, hm.recent, hm.err = st, recent, ""
			if len(recent) > 0 {
				a.markTried() // a history from before the flag
			}
		})
	})
}

// homeChanged runs when the history changed: Home reads it again now
// when it shows, else when it shows next.
func (a *app) homeChanged() {
	if a.currentPage() == "home" && !a.settingsOpen.Peek() {
		a.loadHome()
		return
	}
	a.hm.stale = true
}

func (a *app) homePage() {

	t := viewTheme()
	hm := &a.hm
	if !hm.loading && (!hm.read || hm.stale) {
		a.loadHome()
	}
	if !a.perms.checked {
		a.recheckPermissions()
	}
	var elapsed time.Duration
	ui.OnFrame(func(f ui.Frame) bool {
		if a.sess.Try && a.sess.State == session.Recording {
			elapsed += f.Delta
			if elapsed >= 250*time.Millisecond {
				elapsed = 0
				a.bumpLive() // the clock (tryRecording)
			}
		} else {
			elapsed = 0
		}
		return true
	})
	pageHeader(i18n.T("Home"), func() {
		ghostIconButton(icons.Compass, i18n.T("Setup guide")).Key("home-onboarding").Label(i18n.T("Open the setup guide")).OnClick(func() {
			a.openOnboarding()
		})
	})
	ui.ScrollView().Key("home-scroll").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Column().Style(style.Padding(0, px(t, sp6), px(t, sp6), px(t, sp6)), style.Gap(px(t, sp3)), style.MaxWidth(px(t, 880))).Children(func() {
			ui.Dynamic(func() {
				a.rev.Get()
				a.homeSlogan()
				a.homeReadiness()
				mine := a.sess.Try && a.sess.ID != "" && !a.obOwns(a.sess.ID)
				if a.homeShowsTry(mine) {
					sectionTitle(i18n.T("Try it"))
					a.tryCard(tryOpts{
						prefix: "home", feature: hotkey.Transcribe, mine: mine,
						intro: a.tryIntro(hotkey.Transcribe), block: &hm.block,
						start: func() *sessionNotice { _, n := a.startTry(featureKind(hotkey.Transcribe)); return n },
					})
				}
				a.homeToday()
				a.homeRecentList()
			})
		})
	})
	a.historyDeleteDialog() // the recent results' Delete (history_menu.go)
}

// ---- The slogan ----

// sloganMark stands for the keys in a translated hint, which is cut
// around it to put a key cap there.
const sloganMark = "\x00"

// sloganHint is the slogan's second half, how to start Transcribe with
// its first shortcut (h, nil for none), cut around the keys: "Press ",
// "fn", " to start". keys is "" without a shortcut: then before is the
// whole hint.
func sloganHint(h *settings.Hotkey) (before, keys, after string) {
	if h == nil {
		return i18n.T("Add a shortcut to start"), "", ""
	}
	var hint string
	switch h.Trigger {
	case settings.TriggerDouble:
		hint = i18n.T("Double-press %s to start", sloganMark)
	case settings.TriggerLong:
		hint = i18n.T("Hold %s and speak", sloganMark)
	default:
		hint = i18n.T("Press %s to start", sloganMark)
	}
	before, after, _ = strings.Cut(hint, sloganMark)
	return before, uitext.HotkeyText(h.Keys), after
}

// homeSlogan is the line under Home's title: what Auralink does, then how
// to start it (Transcribe's shortcut in a key cap, or a link to add one).
func (a *app) homeSlogan() {
	c := ui.Current()
	t := c.Theme()
	var first *settings.Hotkey
	if hs := hotkey.HotkeysOf(a.prefs.Features, hotkey.Transcribe); len(hs) > 0 {
		first = &hs[0]
	}
	before, keys, after := sloganHint(first)
	text := func(s string, col style.Color) {
		if s = strings.TrimSpace(s); s != "" {
			ui.Text(s).Style(style.FontSize(px(t, fsBody)), style.TextColor(col), style.SingleLine(true))
		}
	}
	ui.Row().Key("home-slogan").Style(style.Wrap(true), style.GapX(px(t, 6)), style.GapY(px(t, sp1)), style.Align(style.Center)).Children(func() {
		text(i18n.T("Speak anywhere, it types at your cursor"), uiTok.Text)
		text("·", uiTok.Text3)
		if keys == "" {
			l := ui.ButtonBase().Key("home-slogan-add").Style(style.Hover(style.Underline(true))).Label(before)
			l.Children(func() {
				ui.Text(before).Style(style.FontSize(px(t, fsBody)), style.TextColor(uiTok.AccentInk), style.SingleLine(true))
			})
			l.OnClick(func() {
				a.navigate("/transcribe")
			})
			return
		}
		// The hint's words and its key cap, in one piece that wraps whole.
		ui.Row().Style(style.Gap(px(t, 6)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			text(before, uiTok.Text2)
			keycap(keys)
			text(after, uiTok.Text2)
		})
	})
}

// homeToday is today's numbers.
func (a *app) homeToday() {
	c := ui.Current()
	t := c.Theme()
	hm := &a.hm
	sectionTitle(i18n.T("Today"))
	if !a.prefs.Privacy.KeepHistory {
		caption(i18n.T("History is off, so nothing is counted."))
		return
	}
	st := hm.today
	tile := func(key, value, label string) {
		fillCard().Key(key).Style(style.Gap(px(t, 2)), style.Grow(1), style.Basis(px(t, 140)), style.MinWidth(px(t, 120)), style.Padding(px(t, sp3), px(t, sp4))).Children(func() {
			ui.Text(value).Style(style.FontSize(px(t, fsTitle)), style.FontWeight(600), style.SingleLine(true))
			ui.Text(label).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
		})
	}
	ui.Row().Key("home-today").Style(style.Wrap(true), style.Gap(px(t, sp3))).Children(func() {
		tile("home-count", itoa(st.count), i18n.N(st.count, "result", "results"))
		tile("home-chars", groupDigits(st.chars), i18n.N(st.chars, "character", "characters"))
		// By feature: each one's icon and count.
		fillCard().Key("home-kinds").Style(style.Gap(px(t, 2)), style.Grow(1), style.Basis(px(t, 140)), style.MinWidth(px(t, 120)), style.Padding(px(t, sp3), px(t, sp4))).Children(func() {
			ui.Row().Style(style.Gap(px(t, sp3)), style.Align(style.Center), style.Height(px(t, fsTitle*1.3))).Children(func() {
				for _, kd := range store.Kinds {
					ui.Row().Key("kind-"+string(kd)).Style(style.Gap(px(t, 4)), style.Align(style.Center)).Label(uitext.KindTitle(kd) + " " + itoa(st.byKind[kd])).Tooltip(uitext.KindTitle(kd)).Children(func() {
						ui.Icon(kindIcon(kd).Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Text2))
						ui.Text(itoa(st.byKind[kd])).Style(style.FontSize(px(t, fsSection)), style.FontWeight(600), style.SingleLine(true))
					})
				}
			})
			ui.Text(i18n.T("By feature")).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
		})
	})
}

// homeRecentList is the last results: each copies, or opens in History;
// its context menu copies, opens or deletes it.
func (a *app) homeRecentList() {
	c := ui.Current()
	t := c.Theme()
	hm := &a.hm
	// No margin above, unlike sectionTitle's: Open History's face makes
	// the row taller than its title, which keeps Today's distance.
	ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
		sectionTitleText(i18n.T("Recent results")).Style(style.Grow(1))
		ghostButton(i18n.T("Open History")).Key("home-open-history").OnClick(func() {
			a.navigate("/history")
		})
	})
	if hm.err != "" {
		notice("home-err", noticeError, i18n.T("Could not read the history."), hm.err, nil, nil)
		return
	}
	if len(hm.recent) == 0 {
		if hm.read {
			caption(i18n.T("Results show here once you use a shortcut."))
		}
		return
	}
	card().Key("home-recent").Style(style.Padding(px(t, sp1)), style.Gap(0)).Children(func() {
		for _, entry := range hm.recent {
			e := entry
			title, _ := uitext.EntryTitle(e)
			row := ui.ButtonBase().Key("home-recent-"+e.ID).Style(
				style.Padding(px(t, sp2), px(t, sp3)),
				style.Radius(px(t, radiusControl)),
				style.Gap(px(t, sp3)),
				style.Align(style.Center),
				style.Hover(style.Background(uiTok.Hover)),
			).Label(title).Tooltip(i18n.T("Open in History"))
			row.Children(func() {
				ui.Icon(kindIcon(e.Kind).Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Text2), style.NoShrink(true)).Label(uitext.KindTitle(e.Kind))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 2))).Children(func() {
					ui.Text(title).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
					ui.Text(uitext.EntryMeta(e)).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
				})
				iconButton(icons.Copy, i18n.T("Copy")).Key("copy-" + e.ID).Label(i18n.T("Copy: %s", title)).OnClick(func() {
					c.WriteClipboard(e.Result)
					a.toast(i18n.T("Copied"))
				})
			})
			row.OnClick(func() {
				a.openHistoryEntry(e)
			})
			a.entryMenu(row, e, false, func() { a.openHistoryEntry(e) }) // history_menu.go
		}
	})
}

// openHistoryEntry shows an entry in History: its feature's tab, its
// details open.
func (a *app) openHistoryEntry(e store.Entry) {
	h := &a.hist
	for i, kd := range store.Kinds {
		if kd == e.Kind {
			if h.tab != i {
				h.tab, h.listFor = i, ""
			}
		}
	}
	h.query = ""
	h.setSel(e.ID)
	a.bump()
	a.navigate("/history")
}

// countChars counts the characters of s that are not spaces.
func countChars(s string) int {
	n := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

// groupDigits writes n with thousands separators: 12,345.
func groupDigits(n int) string {
	s := itoa(n)
	if n < 0 || len(s) <= 3 {
		return s
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return b.String()
}
