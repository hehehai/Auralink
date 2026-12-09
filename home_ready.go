package main

// Home's readiness list (home_page.go): what is missing before the first
// session (permissions, services, shortcuts), shown until all of it is
// ready.

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/helper"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/permission"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/uitext"
)

// ---- The page ----

// readiness is one thing Auralink needs, as Home lists it.
type readiness struct {
	key   string
	title string // what it is
	ok    bool
	warn  bool   // ok, but it waits for something another line asks for
	text  string // ok: what is used; else what is missing
	kind  noticeKind
	// action names the way to fix it ("" for none), which fix takes: the
	// whole line is its button.
	action string
	fix    func()
}

// readinessList says what is ready and what is missing (memory only). A
// helper that is starting is neither: it is ready in a moment.
func (a *app) readinessList() []readiness {
	var out []readiness
	openProv := func() { a.navigate("/providers") }
	openPerms := func() { a.navigate("/settings/permissions") }
	f := a.prefs.Features.Transcribe.Feature
	pa, okA := providers.Choose(a.prefs, providers.ASR, f.ASR, a.hasKey)
	pl, okL := providers.Choose(a.prefs, providers.LLM, f.LLM, a.hasKey)
	switch {
	case !okA && !okL:
		// Nothing set up: one line, one way.
		out = append(out, readiness{key: "home-services", title: i18n.T("Services"), kind: noticeWarn,
			text: i18n.T("No speech service or language model is ready: set up one of each to start."), action: i18n.T("Open Model services"), fix: openProv})
	case !okA:
		out = append(out, readiness{key: "home-asr", title: i18n.T("Speech recognition"), kind: noticeWarn,
			text: i18n.T("No speech service is ready: set one up to transcribe, translate and rewrite by voice."), action: i18n.T("Open Model services"), fix: openProv})
	default:
		out = append(out, readiness{key: "home-asr", title: i18n.T("Speech recognition"), ok: true, text: uitext.ProviderName(providers.ASR, pa)})
	}
	switch {
	case !okA && !okL:
	case !okL:
		out = append(out, readiness{key: "home-llm", title: i18n.T("Language model"), kind: noticeWarn,
			text: i18n.T("No language model is ready: Translate and Rewrite need one, and Transcribe types the text as recognised."), action: i18n.T("Open Model services"), fix: openProv})
	default:
		out = append(out, readiness{key: "home-llm", title: i18n.T("Language model"), ok: true, text: uitext.ProviderName(providers.LLM, pl)})
	}
	// The Microphone.
	switch {
	case !a.perms.checked:
	case a.perms.mic == permission.Granted:
		out = append(out, readiness{key: "home-mic", title: i18n.T("Microphone"), ok: true, text: i18n.T("Allowed")})
	case a.perms.mic == permission.NotDetermined:
		out = append(out, readiness{key: "home-mic", title: i18n.T("Microphone"), kind: noticeInfo,
			text: i18n.T("macOS asks for the microphone the first time you record."), action: i18n.T("Ask now"),
			fix: func() { a.askPermission(proto.PermissionMicrophone) }})
	default:
		out = append(out, readiness{key: "home-mic", title: i18n.T("Microphone"), kind: noticeError,
			text: i18n.T("Auralink may not use the microphone: allow it in System Settings."), action: i18n.T("Open Permissions"), fix: openPerms})
	}
	// Accessibility.
	switch {
	case !a.perms.checked:
	case a.perms.access:
		out = append(out, readiness{key: "home-access", title: i18n.T("Accessibility"), ok: true, text: i18n.T("Allowed")})
	default:
		out = append(out, readiness{key: "home-access", title: i18n.T("Accessibility"), kind: noticeWarn,
			text: i18n.T("Without Accessibility results are copied for you to paste, and fn shortcuts do not work."), action: i18n.T("Open Permissions"), fix: openPerms})
	}
	// The shortcut.
	out = append(out, a.shortcutReadiness())
	// The helper.
	switch st := a.helperStatus(); {
	case st.State == helper.Ready, st.State == helper.Starting:
	case st.Reason == helper.FailUpdated:
		out = append(out, readiness{key: "home-helper", title: i18n.T("Helper"), kind: noticeWarn,
			text: uitext.HelperFailText(st), action: i18n.T("Restart Auralink"), fix: a.relaunch})
	default:
		out = append(out, readiness{key: "home-helper", title: i18n.T("Helper"), kind: noticeError,
			text: uitext.HelperFailText(st), action: i18n.T("Restart the helper"), fix: a.restartHelper})
	}
	return out
}

// shortcutReadiness says whether Transcribe's shortcut works: there is
// one, nothing else takes its keys, and the event tap it may need runs.
func (a *app) shortcutReadiness() readiness {
	r := readiness{key: "home-keys", title: i18n.T("Shortcut")}
	openTr := func() { a.navigate("/transcribe") }
	hs := hotkey.HotkeysOf(a.prefs.Features, hotkey.Transcribe)
	if len(hs) == 0 {
		r.kind, r.text, r.action, r.fix = noticeWarn, i18n.T("Transcribe has no shortcut: add one, or start from the menu bar."), i18n.T("Open Transcribe"), openTr
		return r
	}
	// Its own problems only: a clash is reported on the later binding,
	// and the first one (Transcribe's) wins.
	for _, p := range hotkey.Check(a.prefs.Features) {
		if p.Feature == hotkey.Transcribe && p.Index == 0 {
			r.kind, r.text, r.action, r.fix = noticeWarn, i18n.T("Transcribe's shortcut %s: %s", uitext.HotkeyText(hs[0].Keys), uitext.HotkeyProblemText(p)), i18n.T("Open Transcribe"), openTr
			return r
		}
	}
	r.ok, r.text = true, uitext.HotkeyText(hs[0].Keys)
	if hotkey.NeedsTap(hs[0]) && !a.hotkeys.Installed {
		// The Accessibility line says what to do; this one says it waits.
		r.warn = true
		r.text = i18n.T("%s (once Accessibility is allowed)", uitext.HotkeyText(hs[0].Keys))
	}
	return r
}

// homeMissing is what is still missing, from the readiness list.
func homeMissing(list []readiness) (missing, ready []readiness) {
	for _, r := range list {
		if r.ok {
			ready = append(ready, r)
		} else {
			missing = append(missing, r)
		}
	}
	return missing, ready
}

// homeReadiness is what is still missing, a line each (the whole line
// fixes it), and below it, quieter, what is ready. Nothing when all is
// ready: Home is then the day's numbers and the recent results.
func (a *app) homeReadiness() {
	c := ui.Current()
	t := c.Theme()
	missing, ready := homeMissing(a.readinessList())
	if len(missing) == 0 {
		return
	}
	sectionTitle(i18n.N(len(missing), "%d step to go", "%d steps to go", len(missing)))
	card().Key("home-missing").Style(s.Padding(px(t, sp1)), s.Gap(0)).Children(func() {
		for _, item := range missing {
			r := item
			ic, col := icons.InfoCircle, uiTok.Text2
			switch r.kind {
			case noticeWarn:
				ic, col = icons.DangerTriangle, uiTok.Warning
			case noticeError:
				ic, col = icons.DangerCircle, uiTok.Danger
			}
			attrs := []s.Attr{s.Padding(px(t, sp2), px(t, sp3)), s.Radius(px(t, radiusControl)), s.Gap(px(t, sp3)), s.Align(s.Center)}
			if r.fix != nil {
				attrs = append(attrs, s.Hover(s.Background(uiTok.Hover)))
			}
			row := ui.ButtonBase().Key(r.key).Style(attrs...).Label(i18n.T("%s: %s", r.title, r.action)).Tooltip(r.action).Disabled(r.fix == nil)
			row.Children(func() {
				ui.Icon(ic.Linear).Style(s.Width(px(t, 16)), s.Height(px(t, 16)), s.TextColor(col), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(px(t, 2))).Children(func() {
					ui.Text(r.title).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
					ui.Text(r.text).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2), s.MinWidth(0))
				})
				if r.fix != nil {
					ui.Row().Style(s.Gap(px(t, 2)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
						ui.Text(r.action).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2), s.SingleLine(true))
						ui.Icon(icons.AltArrowRight.Linear).Style(s.Width(px(t, 14)), s.Height(px(t, 14)), s.TextColor(uiTok.Text3))
					})
				}
			})
			if r.fix != nil {
				row.OnClick(r.fix)
			}
		}
	})
	if len(ready) == 0 {
		return
	}
	// What is ready, quieter: a mark and a name each.
	ui.Row().Key("home-ready").Style(s.Wrap(true), s.GapX(px(t, sp4)), s.GapY(px(t, sp1)), s.Padding(0, px(t, sp1))).Children(func() {
		for _, r := range ready {
			ic, col := icons.CheckCircle, uiTok.Success
			if r.warn {
				ic, col = icons.DangerTriangle, uiTok.Warning
			}
			ui.Row().Key(r.key).Style(s.Gap(px(t, 6)), s.Align(s.Center), s.MinWidth(0)).Tooltip(r.text).Children(func() {
				ui.Icon(ic.Linear).Style(s.Width(px(t, 14)), s.Height(px(t, 14)), s.TextColor(col), s.NoShrink(true))
				ui.Text(r.title).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text3), s.SingleLine(true))
				ui.Text(r.text).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.MaxWidth(px(t, 220)))
			})
		}
	})
}
