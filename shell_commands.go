package main

// Commands: one registry behind the ⌘K palette, the native menu and the
// window's shortcuts, plus the "?" sheet listing the shortcuts, and
// auralink:// deep links. (From AudioSmith.)

import (
	"net/url"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// command is something the user can do from anywhere.
type command struct {
	id      string
	group   string // translated
	title   string // translated
	en      string // English title, so English words find it in any language
	keys    string // shortcut as shown, "⌘1"
	run     func()
	enabled bool
}

// commands lists the commands, in the palette's order.
func (a *app) commands() []command {
	nav := i18n.T("Go to")
	var cmds []command
	add := func(id, group, title, en, keys string, enabled bool, run func()) {
		cmds = append(cmds, command{id: id, group: group, title: title, en: en, keys: keys, run: run, enabled: enabled})
	}
	for _, p := range pages { // every sidebar page (shell_pages.go navGroups)
		path := p.path
		add("go"+path, nav, pageTitle(path), p.title, pageKeys(path), true, func() { a.navigate(path) })
	}
	add("go/settings", nav, i18n.T("Settings"), "Settings", "⌘,", true, func() { a.navigate("/settings") })
	for _, sec := range settingsSections() {
		id := sec.id
		add("go/settings/"+id, i18n.T("Settings"), sec.title, sec.en, "", true, func() { a.navigate("/settings/" + id) })
	}

	view := i18n.T("View")
	add("palette", view, i18n.T("Command palette"), "Command palette", "⌘K", true, a.openPalette)
	add("logs-panel", view, i18n.T("Show or hide the logs panel"), "Show or hide the logs panel", "⇧⌘L", true, func() {
		a.logsPanel.Set(!a.logsPanel.Peek())
	})
	add("shortcuts", view, i18n.T("Keyboard shortcuts"), "Keyboard shortcuts", "?", true, func() { a.sheetOpen.Set(true) })
	add("helper-restart", view, i18n.T("Restart the helper"), "Restart the helper", "", true, a.restartHelper)
	add("check-updates", view, i18n.T("Check for Updates…"), "Check for Updates", "", a.upd != nil, a.checkForUpdates)
	add("send-feedback", view, i18n.T("Send Feedback…"), "Send Feedback bug report contact support", "", true, a.sendFeedback)
	add("setup-guide", view, i18n.T("Open the setup guide"), "Open the setup guide onboarding", "", true, a.openOnboarding)

	look := i18n.T("Appearance")
	for _, th := range []struct{ id, title, en string }{
		{"system", i18n.T("Theme: follow the system"), "Theme: follow the system"},
		{"light", i18n.T("Theme: light"), "Theme: light"},
		{"dark", i18n.T("Theme: dark"), "Theme: dark"},
	} {
		id := th.id
		add("theme/"+id, look, th.title, th.en, "", a.prefs.Appearance.Theme != id, func() {
			a.updateSettings(func(s *settings.Settings) { s.Appearance.Theme = id })
		})
	}
	lang := i18n.T("Language")
	for _, tag := range append([]string{""}, i18n.Supported()...) {
		t := tag
		title := i18n.T("Follow the system language")
		if t != "" {
			title = i18n.Name(t)
		}
		add("lang/"+t, lang, title, "Language "+t, "", a.prefs.General.Language != t, func() {
			a.updateSettings(func(s *settings.Settings) { s.General.Language = t })
		})
	}
	return cmds
}

// matches reports whether every word of q is in the command's words.
func (cmd command) matches(q string) bool {
	hay := strings.ToLower(cmd.title + " " + cmd.group + " " + cmd.en + " " + cmd.id)
	for _, w := range strings.Fields(strings.ToLower(q)) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func (a *app) paletteItems() []command {
	q := a.paletteQuery.Get()
	var out []command
	for _, cmd := range a.commands() {
		if cmd.enabled && cmd.matches(q) {
			out = append(out, cmd)
		}
	}
	return out
}

func (a *app) openPalette() {
	if !a.paletteOpen.Peek() {
		a.paletteQuery.Set("")
		a.paletteSel.Set(0)
		a.paletteOpen.Set(true)
	}
}

// runCommand closes the overlays and runs cmd.
func (a *app) runCommand(cmd command) {
	a.paletteOpen.Set(false)
	a.sheetOpen.Set(false)
	cmd.run()
}

// shortcuts handles the window's keys. Each opens rather than toggles
// what the native menu's items also open, so a key that reaches both
// does the same thing once.
func (a *app) shortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		a.openPalette()
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		a.navigate("/settings")
	})
	for i, path := range shortcutPages {
		p := path
		ui.Shortcut(ui.Cmd, ui.Key1+ui.Key(i), func() {
			a.navigate(p)
		})
	}
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyL, func() {
		a.logsPanel.Set(!a.logsPanel.Peek())
	})
	ui.Shortcut(ui.Shift, ui.KeySlash, func() {
		a.sheetOpen.Set(true)
	})
}

// commandIcon is a command's icon in the palette: its page's for "Go
// to" commands, a settings section's, or nil.
func commandIcon(id string) *icons.Icon {
	if rest, ok := strings.CutPrefix(id, "go/settings"); ok {
		ic := icons.Settings
		if sec := strings.TrimPrefix(rest, "/"); sec != "" {
			ic = settingsSectionIcon(sec)
		}
		return &ic
	}
	if rest, ok := strings.CutPrefix(id, "go"); ok {
		for _, p := range pages {
			if p.path == rest {
				ic := p.icon
				return &ic
			}
		}
	}
	return nil
}

// kbd shows a shortcut as a key cap.
func kbd(keys string) ui.Element {

	t := viewTheme()
	return ui.Text(keys).Style(
		style.FontSize(px(t, fsMicro)),
		style.TextColor(uiTok.Text2),
		style.Padding(px(t, 1), px(t, 5)),
		style.Radius(px(t, 4)),
		style.Background(uiTok.Subtle),
		style.BorderWidth(1),
		style.BorderColor(uiTok.Line),
		style.SingleLine(true),
		style.NoShrink(true),
	)
}

// palette is the ⌘K command palette.
func (a *app) palette() {
	c := ui.Current()
	t := c.Theme()
	ui.DialogBase(a.paletteOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(
			style.Background(style.RGBA(0, 0, 0, 0.2)),
			style.Justify(style.Start),
			style.Dynamic(func() style.Attr {
				h := c.Size().Get().Height
				return style.Padding(min(px(t, 90), h*0.12), px(t, sp6), 0, px(t, sp6))
			}),
		)
		panel.Style(
			style.Width(px(t, 560)),
			style.MaxWidth(px(t, 560)),
			style.Radius(px(t, radiusCard)),
			style.Background(uiTok.Bg),
			style.BorderWidth(1),
			style.BorderColor(uiTok.Line),
			style.Overflow(style.Clip),
			style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: 0, Color: style.RGBA(0, 0, 0, 0.22)}),
		).Label(i18n.T("Command palette"))

		ui.Row().Style(style.Padding(px(t, 10), px(t, 14)), style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
			ui.Icon(searchIcon.Linear).Style(style.Width(px(t, 18)), style.Height(px(t, 18)), style.TextColor(uiTok.Text3))
			// A text input rather than ui.SearchField, whose placeholder
			// is not translated; Escape closes the palette.
			search := ui.TextInputBase(a.paletteQuery).
				Placeholder(i18n.T("Type a command or a page…")).
				OnChange(func() {
					a.paletteSel.Set(0)
				}).
				OnSubmit(func() {
					items := a.paletteItems()
					if len(items) > 0 {
						sel := max(0, min(a.paletteSel.Peek(), len(items)-1))
						a.runCommand(items[sel])
					}
				}).
				Key("palette-search").AutoFocus().Style(style.Grow(1), style.FontSize(px(t, 15))).
				Label(i18n.T("Search commands"))
			search.OnShortcut(0, ui.KeyDown, func() {
				if items := a.paletteItems(); len(items) > 0 {
					a.paletteSel.Set((a.paletteSel.Peek() + 1) % len(items))
				}
			})
			search.OnShortcut(0, ui.KeyUp, func() {
				if items := a.paletteItems(); len(items) > 0 {
					a.paletteSel.Set((a.paletteSel.Peek() - 1 + len(items)) % len(items))
				}
			})
			kbd("Esc")
		})
		ui.Divider()
		ui.ScrollView().Style(
			style.MaxHeight(func() float32 { return min(px(t, 380), c.Size().Get().Height*0.6) }),
		).Children(func() {
			ui.Column().Style(style.Padding(px(t, 6))).Children(func() {
				ui.Dynamic(func() {
					a.rev.Get()
					items := a.paletteItems()
					if len(items) == 0 {
						ui.Text(i18n.T("No matching commands")).Style(style.TextColor(uiTok.Text2), style.Padding(px(t, 10)))
						return
					}
					group := ""
					for i, cmd := range items {
						idx := i
						c := cmd
						if c.group != group {
							group = c.group
							ui.Text(group).Style(
								style.FontSize(px(t, fsMicro)),
								style.FontWeight(600),
								style.TextColor(uiTok.Text3),
								style.Padding(px(t, sp2), px(t, 10), px(t, 4), px(t, 10)),
							)
						}
						row := ui.ButtonBase().Key("cmd-"+c.id).Style(
							style.Padding(px(t, 7), px(t, 10)),
							style.Radius(px(t, radiusControl)),
							style.Hover(style.Background(uiTok.Hover)),
							style.Dynamic(func() style.Attr {
								sel := max(0, min(a.paletteSel.Get(), len(items)-1))
								if idx == sel {
									return style.Of(style.Background(uiTok.Pressed), style.Hover(style.Background(uiTok.Pressed)))
								}
								return style.Attr{}
							}),
						).Label(c.title)
						row.Children(func() {
							ui.Row().Style(style.Grow(1), style.Gap(px(t, 10)), style.Align(style.Center)).Children(func() {
								ic := icons.Command
								if p := commandIcon(c.id); p != nil {
									ic = *p
								}
								ui.Icon(ic.Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Text2))
								ui.Text(c.title).Style(style.Grow(1), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
								if c.keys != "" {
									kbd(c.keys)
								}
							})
						})
						row.OnClick(func() {
							a.runCommand(c)
						})
					}
				})
			})
		})
	})
}

// shortcutSheet lists the keyboard shortcuts ("?").
func (a *app) shortcutSheet() {
	c := ui.Current()
	t := c.Theme()
	ui.Dialog(a.sheetOpen, func(panel ui.Element) {
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
			ui.Icon(icons.Keyboard.Linear).Style(style.Width(px(t, 18)), style.Height(px(t, 18)), style.TextColor(uiTok.Text2))
			sectionHeading(i18n.T("Keyboard shortcuts")).Style(style.Grow(1))
		})
		f := a.prefs.Features
		first := func(hs []settings.Hotkey) string {
			if len(hs) == 0 {
				return "—"
			}
			return uitext.HotkeyGlyphs(hs[0].Keys)
		}
		groups := []struct {
			title string
			rows  [][2]string
		}{
			{i18n.T("Anywhere on the Mac"), [][2]string{
				{first(f.Transcribe.Hotkeys), i18n.T("Transcribe")},
				{first(f.Translate.Hotkeys), i18n.T("Translate")},
				{first(f.Rewrite.Hotkeys), i18n.T("Rewrite")},
				{uitext.HotkeyGlyphs(f.PasteLast.Keys), i18n.T("Paste the last result")},
			}},
			{i18n.T("Navigation"), [][2]string{
				{"⌘K", i18n.T("Command palette")},
				{"⌘1  ⌘2", i18n.T("Home, History")},
				{"⌘3 … ⌘6", i18n.T("Transcribe, Translate, Rewrite, App enhancement")},
				{"⌘,", i18n.T("Settings")},
				{"⌘[  ⌘]", i18n.T("Back, forward")},
				{"⇧⌘L", i18n.T("Show or hide the logs panel")},
				{"?", i18n.T("Keyboard shortcuts")},
				{"Esc", i18n.T("Close a dialog or popover")},
			}},
		}
		// The list scrolls in a short window (680×440): Close stays in it.
		ui.ScrollView().Key("sheet-scroll").Style(
			style.MaxHeight(func() float32 { return max(px(t, 160), c.Size().Get().Height-px(t, 180)) }),
		).Children(func() {
			ui.Column().Style(style.Gap(px(t, sp3)), style.Width(px(t, 440)), style.MaxWidth(px(t, 440))).Children(func() {
				for _, g := range groups {
					sectionTitle(g.title)
					ui.Box().Style(style.Columns(style.Tracks(style.Fixed(px(t, 100)), style.Fr(1))), style.GapX(px(t, sp3)), style.GapY(px(t, 6)), style.Align(style.Center)).Children(func() {
						for _, r := range g.rows {
							ui.Row().Children(func() { kbd(r[0]) })
							ui.Text(r[1])
						}
					})
				}
			})
		})
		ui.Row().Style(style.Justify(style.End)).Children(func() {
			ui.Button(i18n.T("Close")).Key("sheet-close").OnClick(func() {
				a.sheetOpen.Set(false)
			})
		})
	})
}

// buildMenu sets the native menu bar in the current language; the
// language switch calls it again. Items with shortcuts open what the
// window's own shortcuts open (see shortcuts).
func (a *app) buildMenu() {
	a.menuLocale = i18n.Locale()
	if !a.hasMenu {
		return
	}
	act := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.post(fn) }
	}
	goItems := []*mygo.MenuItem{}
	for gi, g := range navGroups {
		if gi > 0 {
			goItems = append(goItems, mygo.Separator())
		}
		for _, p := range g.pages {
			path := p.path
			acc := ""
			if k := pageKeys(path); k != "" {
				acc = "CmdOrCtrl+" + k[len("⌘"):]
			}
			goItems = append(goItems, &mygo.MenuItem{Label: pageTitle(path), Accelerator: acc, Click: act(func() { a.navigate(path) })})
		}
	}
	// Check for Updates… goes after About (updates.go).
	appItems := append([]*mygo.MenuItem{{Role: mygo.RoleAbout, Label: i18n.T("About Auralink")}}, a.updateMenuItems(act)...)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Auralink", Submenu: append(appItems,
			mygo.Separator(),
			&mygo.MenuItem{Label: i18n.T("Settings…"), Accelerator: "CmdOrCtrl+,", Click: act(func() { a.navigate("/settings") })},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleServices, Label: i18n.T("Services")},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleHide, Label: i18n.T("Hide Auralink")},
			&mygo.MenuItem{Role: mygo.RoleHideOthers, Label: i18n.T("Hide Others")},
			&mygo.MenuItem{Role: mygo.RoleUnhide, Label: i18n.T("Show All")},
			mygo.Separator(),
			&mygo.MenuItem{Role: mygo.RoleQuit, Label: i18n.T("Quit Auralink")},
		)},
		{Label: i18n.T("Edit"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo, Label: i18n.T("Undo")},
			{Role: mygo.RoleRedo, Label: i18n.T("Redo")},
			mygo.Separator(),
			{Role: mygo.RoleCut, Label: i18n.T("Cut")},
			{Role: mygo.RoleCopy, Label: i18n.T("Copy")},
			{Role: mygo.RolePaste, Label: i18n.T("Paste")},
			{Role: mygo.RoleSelectAll, Label: i18n.T("Select All")},
		}},
		{Label: i18n.T("View"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("Command palette"), Accelerator: "CmdOrCtrl+K", Click: act(a.openPalette)},
			{Label: i18n.T("Show or hide the logs panel"), Click: act(func() { a.logsPanel.Set(!a.logsPanel.Peek()) })},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen, Label: i18n.T("Enter Full Screen")},
		}},
		{Label: i18n.T("Go"), Submenu: append(goItems,
			mygo.Separator(),
			&mygo.MenuItem{Label: i18n.T("Settings"), Click: act(func() { a.navigate("/settings") })},
		)},
		{Label: i18n.T("Window"), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleMinimize, Label: i18n.T("Minimize")},
			{Role: mygo.RoleZoom, Label: i18n.T("Zoom")},
			mygo.Separator(),
			{Role: mygo.RoleFront, Label: i18n.T("Bring All to Front")},
		}},
		{Label: i18n.T("Help"), Submenu: []*mygo.MenuItem{
			{Label: i18n.T("Keyboard shortcuts"), Click: act(func() { a.sheetOpen.Set(true) })},
			{Label: i18n.T("Logs"), Click: act(func() { a.navigate("/logs") })},
			mygo.Separator(),
			{Label: i18n.T("Send Feedback…"), Click: act(a.sendFeedback)},
		}},
	}))
}

// openURL follows an auralink:// deep link: auralink://history,
// auralink://settings/network, auralink:///home. Router paths in
// notifications go through it too.
func (a *app) openURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "" && !strings.EqualFold(u.Scheme, "auralink")) {
		a.toast(i18n.T("Unknown link: %s", raw))
		return
	}
	path := u.Path
	if u.Scheme != "" && u.Host != "" {
		path = "/" + u.Host + u.Path
	}
	path = "/" + strings.Trim(path, "/")
	if to, ok := movedPaths[path]; ok {
		path = to
	}
	switch sec := section(path); {
	case slices.ContainsFunc(pages, func(p navPage) bool { return p.path == sec }): // every sidebar page
		a.navigate(sec)
	case sec == "/settings":
		if path == "/settings" {
			path = "/settings/" + a.lastSettings
		}
		a.navigate(path)
	default:
		a.toast(i18n.T("Unknown link: %s", raw))
	}
}
