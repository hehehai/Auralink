package main

// Settings → Shortcuts (/settings/shortcuts, M6): every global shortcut
// in one table (Transcribe's, Translate's and Rewrite's, and Paste the
// last result), with their trigger and what hotkey.Check finds wrong:
// clashes, keys macOS uses, keys that need Accessibility while the event
// tap is missing. A row opens its feature's page, where it changes.

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// featurePath is the page a shortcut changes on.
func featurePath(feature string) string {
	switch feature {
	case hotkey.Translate:
		return "/translate"
	case hotkey.Rewrite:
		return "/rewrite"
	}
	return "/transcribe" // Transcribe, and Paste the last result
}

// shortcutsSettings is the Shortcuts section of the settings dialog.
func (a *app) shortcutsSettings() {

	t := viewTheme()
	caption(i18n.T("The shortcuts work in every app. Click one to change it on its feature's page. Escape cancels a recording."))
	ui.Dynamic(func() {
		a.rev.Get()
		if !a.hotkeys.Installed {
			notice("sc-no-tap", noticeWarn,
				i18n.T("Without Accessibility only plain shortcuts work (⌃⌥⇧⌘ with a key); fn, a single modifier, double taps and long presses need it."),
				"", func() {
					ui.Button(i18n.T("Open Permissions")).Key("sc-open-perms").OnClick(func() {
						a.navigate("/settings/permissions")
					})
				}, nil)
		}
		f := a.prefs.Features
		keysW := px(t, 96)
		card().Key("sc-card").Style(style.Gap(0), style.Padding(px(t, sp2))).Children(func() {
			// The head.
			ui.Row().Style(style.Gap(px(t, sp2)), style.Padding(px(t, sp1), px(t, sp2)), style.Align(style.Center)).Children(func() {
				head := func(s string, attrs ...style.Attr) ui.Element {
					base := []style.Attr{style.FontSize(px(t, fsMicro)), style.FontWeight(600), style.TextColor(uiTok.Text3), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)}
					return ui.Text(s).Style(append(base, attrs...)...)
				}
				head(i18n.T("Feature"), style.Grow(1))
				head(i18n.T("Shortcut"), style.Width(keysW), style.NoShrink(true))
				ui.Box().Style(style.Width(px(t, shortcutMarksW+14+sp2)), style.NoShrink(true)) // the marks and the chevron
			})
			for _, feat := range append(append([]string{}, hotkey.Features...), hotkey.PasteLast) {
				hs := hotkey.HotkeysOf(f, feat)
				problems := uitext.HotkeyProblems(f, feat) // feature_keys_text.go
				if len(hs) == 0 {
					a.shortcutRow(feat, 0, nil, nil, keysW)
					continue
				}
				for i := range hs {
					a.shortcutRow(feat, i, &hs[i], append(problems[i], a.familyHits(hs[i].Keys)...), keysW)
				}
			}
		})
		a.conflictLinks() // family_shortcuts.go: the other ActNow apps on the same keys
	})
}

// shortcutMarksW is the room of a row's marks (Accessibility, a problem).
const shortcutMarksW = 16 + sp2 + 16

// shortcutRow is a row of the table: feature's i-th shortcut h (nil: it
// has none), its keys over its trigger, its problems under it; a click
// opens the feature's page.
func (a *app) shortcutRow(feature string, i int, h *settings.Hotkey, problems []string, keysW float32) {

	t := viewTheme()
	title := uitext.FeatureTitle(feature)
	keys := i18n.T("None")
	if h != nil {
		keys = uitext.HotkeyText(h.Keys)
	}
	b := ui.ButtonBase().Key("sc-"+feature+"-"+itoa(i)).Style(
		style.Padding(px(t, 6), px(t, sp2)),
		style.Radius(px(t, radiusControl)),
		style.Align(style.Stretch),
		style.Hover(style.Background(uiTok.Hover)),
	).Label(title + " " + keys).Tooltip(i18n.T("Change on the %s page", pageTitle(featurePath(feature))))
	b.Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 4))).Children(func() {
			ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
				ic := kindIcon(featureKind(feature))
				if feature == hotkey.PasteLast {
					ic = icons.Copy
				}
				ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
					if i == 0 {
						ui.Icon(ic.Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Text2), style.NoShrink(true))
						truncText(title)
					}
				})
				ui.Column().Style(style.Width(keysW), style.NoShrink(true), style.Gap(px(t, 2)), style.Align(style.Start)).Children(func() {
					if h == nil {
						ui.Text(keys).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.SingleLine(true))
						return
					}
					kbd(keys).Style(style.MinWidth(0), style.Ellipsis("…")) // shell_commands.go
					trig := uitext.TriggerText(h.Trigger)
					if feature == hotkey.PasteLast {
						trig = uitext.TriggerText(settings.TriggerTap) // always a tap
					}
					ui.Text(trig).Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text2), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
				})
				ui.Row().Style(style.Width(px(t, shortcutMarksW)), style.NoShrink(true), style.Gap(px(t, sp2)), style.Justify(style.End)).Children(func() {
					if h != nil && hotkey.NeedsTap(*h) {
						col := uiTok.Text3
						if !a.hotkeys.Installed {
							col = uiTok.Warning
						}
						iconMark(icons.Accessibility, col, i18n.T("Works only while Auralink may use Accessibility."))
					}
					if len(problems) > 0 {
						iconMark(icons.DangerTriangle, uiTok.Warning, strings.Join(problems, "\n"))
					}
				})
				ui.Icon(icons.AltArrowRight.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(uiTok.Text3), style.NoShrink(true))
			})
			if len(problems) > 0 {
				ui.Column().Style(style.Padding(0, 0, 0, px(t, 16+sp2)), style.Gap(px(t, 2))).Children(func() {
					problemLines(problems) // feature_keys.go
				})
			}
		})
	})
	b.OnClick(func() {
		a.navigate(featurePath(feature))
	})
}
