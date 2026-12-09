package main

// A feature page's Shortcuts section (feature_page.go): its rows of
// shortcuts with their triggers, choosing or typing a chord, and Transcribe's
// paste-the-last-result row.

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/hotkey"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// keyRow is a shortcut's controls.
type keyRow struct {
	sel    string // the select's label
	custom bool   // "Custom…" chosen: the keys are typed
	text   string // the typed keys
	trig   int    // 0 tap, 1 double tap, 2 long press
	edited bool   // the typed keys are not saved yet
}

// keyPresets are the shortcuts the selects offer, in the grammar of
// internal/hotkey.
var keyPresets = []string{
	"Fn", "Fn+Shift", "Fn+Control", "Fn+Option",
	"RightCommand", "RightOption", "RightShift", "RightControl",
	"Option+Space", "Control+Option+Space",
}

// triggers are the settings' triggers in the segmented control's order.
var triggers = []string{settings.TriggerTap, settings.TriggerDouble, settings.TriggerLong}

func triggerIndex(t string) int {
	if i := slices.Index(triggers, t); i >= 0 {
		return i
	}
	return 0
}

// ---- Shortcuts ----

// featureSync sets a feature's shortcut controls from the settings when
// they changed elsewhere (or the language did: the labels are
// translated).
func (a *app) featureSync(feature string) {
	u := a.fui(feature)
	seen := a.featureKeysKey(feature)
	if seen == u.seen {
		return
	}
	u.seen = seen
	hs := hotkey.HotkeysOf(a.prefs.Features, feature)
	u.rows = make([]keyRow, len(hs))
	for i, h := range hs {
		u.rows[i] = keyRow{sel: chordLabel(h.Keys), text: h.Keys, trig: triggerIndex(h.Trigger)}
	}
	pl := a.prefs.Features.PasteLast.Keys
	u.paste = keyRow{sel: chordLabel(pl), text: pl}
	if pl == "" {
		u.paste.sel = i18n.T("Off")
	}
}

func (a *app) featureKeysKey(feature string) string {
	f := a.prefs.Features
	return fmt.Sprint(hotkey.HotkeysOf(f, feature), f.PasteLast, i18n.Locale())
}

// chordLabel is the select's label of keys: the preset they are, or their
// own glyphs.
func chordLabel(keys string) string {
	if p := presetOf(keys); p != "" {
		return uitext.HotkeyText(p)
	}
	return uitext.HotkeyText(keys)
}

// presetOf is the preset keys are, "" for none.
func presetOf(keys string) string {
	c, err := hotkey.Parse(keys)
	if err != nil {
		return ""
	}
	for _, p := range keyPresets {
		if pc, _ := hotkey.Parse(p); pc.Equal(c) {
			return p
		}
	}
	return ""
}

// keyOptions are a select's options for a binding whose keys are cur:
// the presets, cur when it is none of them, then "Custom…" (and "Off"
// first with off). byLabel maps each label to its keys.
func keyOptions(cur string, off bool) (opts []string, byLabel map[string]string) {
	byLabel = map[string]string{}
	if off {
		opts = append(opts, i18n.T("Off"))
		byLabel[i18n.T("Off")] = ""
	}
	for _, p := range keyPresets {
		l := uitext.HotkeyText(p)
		opts = append(opts, l)
		byLabel[l] = p
	}
	if cur != "" && presetOf(cur) == "" {
		l := uitext.HotkeyText(cur)
		if _, dup := byLabel[l]; !dup {
			opts = append(opts, l)
			byLabel[l] = cur
		}
	}
	opts = append(opts, i18n.T("Custom…"))
	return opts, byLabel
}

// setHotkeys changes a feature's shortcuts with fn, on the settings' own
// copy.
func (a *app) setHotkeys(feature string, resync bool, fn func(hs []settings.Hotkey) []settings.Hotkey) {
	a.updateSettings(func(s *settings.Settings) {
		hs := &s.Features.Transcribe.Hotkeys
		switch feature {
		case hotkey.Translate:
			hs = &s.Features.Translate.Hotkeys
		case hotkey.Rewrite:
			hs = &s.Features.Rewrite.Hotkeys
		}
		*hs = fn(slices.Clone(*hs))
	})
	u := a.fui(feature)
	if resync {
		u.seen = ""
	} else {
		u.seen = a.featureKeysKey(feature) // the controls already show it
	}
}

// newHotkey is the shortcut "Add a shortcut" adds: the first preset no
// feature uses.
func newHotkey(f settings.Features) settings.Hotkey {
	for _, p := range keyPresets {
		pc, _ := hotkey.Parse(p)
		used := false
		for _, feat := range append(slices.Clone(hotkey.Features), hotkey.PasteLast) {
			for _, h := range hotkey.HotkeysOf(f, feat) {
				if hc, err := hotkey.Parse(h.Keys); err == nil && hc.Overlaps(pc) {
					used = true
				}
			}
		}
		if !used {
			return settings.Hotkey{Keys: p, Trigger: settings.TriggerTap}
		}
	}
	return settings.Hotkey{Keys: keyPresets[0], Trigger: settings.TriggerDouble}
}

func (a *app) featureShortcuts(feature string) {

	t := viewTheme()
	p := uitext.FeaturePrefix(feature)
	u := a.fui(feature)
	sectionTitleAdd(p+"-key-add", i18n.T("Shortcuts"), i18n.T("Tap: press to start, press again to stop. Double tap: press twice quickly. Long press: record while you hold the keys. Escape cancels."), i18n.T("Add a shortcut"), func() {
		h := newHotkey(a.prefs.Features)
		a.setHotkeys(feature, true, func(hs []settings.Hotkey) []settings.Hotkey { return append(hs, h) })
	})
	ui.Dynamic(func() {
		a.rev.Get()
		a.featureSync(feature)
		if !a.hotkeys.Installed {
			notice(p+"-no-tap", noticeWarn,
				i18n.T("Without Accessibility only plain shortcuts work (⌃⌥⇧⌘ with a key); fn, a single modifier, double taps and long presses need it."),
				"", func() {
					ui.Button(i18n.T("Open Permissions")).Key(p + "-open-perms").OnClick(func() {
						a.navigate("/settings/permissions")
					})
				}, nil)
		}
		problems := uitext.HotkeyProblems(a.prefs.Features, feature)
		card().Key(p + "-keys").Style(style.Gap(px(t, sp2))).Children(func() {
			hs := hotkey.HotkeysOf(a.prefs.Features, feature)
			if len(hs) == 0 {
				if feature == hotkey.Transcribe {
					caption(i18n.T("No shortcut: start from the menu bar, or add one."))
				} else {
					caption(i18n.T("No shortcut: add one to use this feature."))
				}
			}
			for i := range hs {
				if i >= len(u.rows) {
					break
				}
				if i > 0 {
					ui.Box().Style(style.Height(1), style.Background(uiTok.Line), style.NoShrink(true))
				}
				a.keyRowView(feature, i, hs[i], append(problems[i], a.familyHits(hs[i].Keys)...)) // family_shortcuts.go
			}
		})
		switch feature {
		case hotkey.Transcribe:
			a.trPasteRow()
		case hotkey.Rewrite:
			caption(i18n.T("While the answer card shows an answer, the shortcut records a follow-up that changes it (\"shorter\", \"in English\")."))
		}
	})
}

// keyRowView is the i-th shortcut: its keys, its trigger, a mark when it
// needs Accessibility, Remove; the typed keys when custom; its problems.
func (a *app) keyRowView(feature string, i int, h settings.Hotkey, problems []string) {

	t := viewTheme()
	r := &a.fui(feature).rows[i]
	n := i + 1
	ui.Column().Key(fmt.Sprintf("%s-key-%d", uitext.FeaturePrefix(feature), i)).Style(style.Gap(px(t, 6))).Children(func() {
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.Wrap(true), style.Gap(px(t, sp2)), style.Align(style.Center), style.Grow(1), style.MinWidth(0)).Children(func() {
				opts, byLabel := keyOptions(h.Keys, false)
				if !slices.Contains(opts, r.sel) {
					r.sel = chordLabel(h.Keys)
				}
				if r.custom {
					r.sel = i18n.T("Custom…")
				}
				selSig := ui.NewSignal(r.sel)
				ui.Select(selSig, opts).Key("sel").Label(i18n.T("Keys of shortcut %d", n)).Style(style.Width(px(t, 180)), style.Shrink(1), style.MinWidth(px(t, 120))).OnChange(func() {
					v := selSig.Peek()
					r.sel = v
					a.chooseKeys(feature, i, r, byLabel)
				})
				tips := []string{
					i18n.T("Press to start, press again to stop."),
					i18n.T("Press twice quickly to start; once more to stop."),
					i18n.T("Record while you hold the keys; release to stop."),
				}
				trigSig := ui.NewSignal(r.trig)
				segmentedSome(trigSig, []string{i18n.T("Tap"), i18n.T("Double tap"), i18n.T("Long press")}, nil, tips).
					Key("trig").
					Label(i18n.T("Trigger of shortcut %d", n)).
					OnChange(func() {
						r.trig = trigSig.Peek()
						trig := triggers[r.trig]
						a.setHotkeys(feature, false, func(hs []settings.Hotkey) []settings.Hotkey {
							if i < len(hs) {
								hs[i].Trigger = trig
							}
							return hs
						})
					})
			})
			if hotkey.NeedsTap(h) {
				col := uiTok.Text3
				if !a.hotkeys.Installed {
					col = uiTok.Warning
				}
				iconMark(icons.Accessibility, col, i18n.T("Works only while Auralink may use Accessibility."))
			}
			iconButton(icons.TrashBinMinimalistic, i18n.T("Remove shortcut %d", n)).Key("rm").OnClick(func() {
				a.setHotkeys(feature, true, func(hs []settings.Hotkey) []settings.Hotkey {
					if i < len(hs) {
						hs = slices.Delete(hs, i, i+1)
					}
					return hs
				})
			})
		})
		if r.custom {
			a.customKeys(r, i18n.T("Custom keys of shortcut %d", n), func(keys string) {
				a.setHotkeys(feature, false, func(hs []settings.Hotkey) []settings.Hotkey {
					if i < len(hs) {
						hs[i].Keys = keys
					}
					return hs
				})
			})
		}
		problemLines(problems)
	})
}

// chooseKeys applies a choice of a feature's i-th shortcut select.
func (a *app) chooseKeys(feature string, i int, r *keyRow, byLabel map[string]string) {
	if r.sel == i18n.T("Custom…") {
		r.custom = true
		if hs := hotkey.HotkeysOf(a.prefs.Features, feature); i < len(hs) {
			r.text = hs[i].Keys
		}
		a.bump()
		return
	}
	keys, ok := byLabel[r.sel]
	if !ok {
		return
	}
	r.custom, r.text = false, keys
	a.setHotkeys(feature, false, func(hs []settings.Hotkey) []settings.Hotkey {
		if i < len(hs) {
			hs[i].Keys = keys
		}
		return hs
	})
}

// customKeys is the field for typed keys: they are saved (in canonical
// spelling) on Return or when the field loses the focus, if they parse;
// until then it says why not. Not on every key: on the way to
// "Control+Option+K" the field says "Control", a shortcut of its own.
func (a *app) customKeys(r *keyRow, label string, save func(keys string)) {

	t := viewTheme()
	textSig := ui.NewSignal(r.text)
	editedSig := ui.NewSignal(r.edited)
	commit := func() {
		if !r.edited {
			return
		}
		ch, err := hotkey.Parse(r.text)
		if err != nil {
			return
		}
		r.edited = false
		r.text = ch.String()
		editedSig.Set(false)
		textSig.Set(r.text)
		save(r.text)
	}
	ui.TextInput(textSig).
		Placeholder("Control+Option+Space").
		OnChange(func() {
			r.text = textSig.Peek()
			r.edited = true
			editedSig.Set(true)
		}).
		OnSubmit(commit).
		Key("custom").
		Label(label).
		Style(style.Font("monospace"), style.MaxWidth(px(t, 360))).
		OnFocus(func(focused bool) {
			if !focused {
				commit()
			}
		})
	ui.Dynamic(func() {
		cur := textSig.Get()
		edited := editedSig.Get()
		_, err := hotkey.Parse(cur)
		switch {
		case err != nil:
			warnLine(uitext.ParseErrorText(err))
		case edited:
			caption(i18n.T("Press Return to use %s.", uitext.HotkeyText(cur)))
			problemLines(a.familyHits(cur)) // family_shortcuts.go: another ActNow app's keys
		default:
			caption(i18n.T("Modifiers first, then one key: Fn, RightCommand, Control+Option+Space, Fn+F5."))
		}
	})
}

// problemLines are a binding's problems, in the warning colour.
func problemLines(problems []string) {
	for _, p := range problems {
		warnLine(p)
	}
}

// warnLine is a caption in the warning colour, with its icon.
func warnLine(text string) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Style(style.Gap(px(t, 4)), style.Align(style.Start)).Children(func() {
		ui.Icon(icons.DangerTriangle.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(uiTok.Warning), style.NoShrink(true), style.Margin(px(t, 1), 0, 0, 0))
		ui.Text(text).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Warning), style.Grow(1), style.MinWidth(0))
	})
}

// trPasteRow is "Paste the last result": its keys only (always a tap).
func (a *app) trPasteRow() {
	c := ui.Current()
	t := c.Theme()
	r := &a.fui(hotkey.Transcribe).paste
	cur := a.prefs.Features.PasteLast.Keys
	problems := append(uitext.HotkeyProblems(a.prefs.Features, hotkey.PasteLast)[0], a.familyHits(cur)...)
	ui.Column().Key("tr-paste").Style(style.Gap(px(t, 6))).Children(func() {
		settingRow("tr-paste-row", i18n.T("Paste the last result"), i18n.T("Pastes the latest result again where you type, whichever feature made it."), func() {
			opts, byLabel := keyOptions(cur, true)
			if !slices.Contains(opts, r.sel) {
				r.sel = chordLabel(cur)
			}
			if r.custom {
				r.sel = i18n.T("Custom…")
			}
			selSig := ui.NewSignal(r.sel)
			ui.Select(selSig, opts).Key("tr-paste-sel").Label(i18n.T("Keys to paste the last result")).Style(style.Width(px(t, 180))).OnChange(func() {
				v := selSig.Peek()
				r.sel = v
				if r.sel == i18n.T("Custom…") {
					r.custom, r.text = true, cur
					a.bump()
					return
				}
				keys, ok := byLabel[r.sel]
				if !ok {
					return
				}
				r.custom, r.text = false, keys
				a.setPasteLast(keys)
			})
		})
		if r.custom {
			a.customKeys(r, i18n.T("Custom keys to paste the last result"), a.setPasteLast)
		}
		problemLines(problems)
	})
}

func (a *app) setPasteLast(keys string) {
	a.updateSettings(func(s *settings.Settings) {
		s.Features.PasteLast = settings.Hotkey{Keys: keys, Trigger: settings.TriggerTap}
	})
	u := a.fui(hotkey.Transcribe)
	u.seen = a.featureKeysKey(hotkey.Transcribe)
}
