package main

// The App enhancement page (/app-enhancement, plan §2.2, §3.1): the
// switch, the groups in a list on the left (a drawer when the window is
// narrow), and the group shown on the right: its name, whether it is on,
// the features it applies to, its scene prompt (layered on top of the
// feature's own clean-up), its apps, its website rules, and the key
// pressed after inserting. A preview at the top says which app is in
// front (the last one before Auralink), its address and the group it
// falls in, live. Browsers (built in and the user's) are listed in a
// dialog that says which ones gave an address at the last shortcut.
//
// Every change goes through setRules (appenhance.go): the sessions see it
// at once, the store a moment later.

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/appctx"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
)

// Widths (DIPs at 100 %): the group list, and the least the group's
// column keeps beside it (else the list is a drawer): both fit beside
// the sidebar in the default window (800 wide) and beside the rail in the
// smallest (680).
const (
	aeListW    = 200
	aeMainMinW = 380
)

// aePageState is the page's view state.
type aePageState struct {
	sel    string // the group shown
	selSig *ui.Signal[string]
	list   panelState
	// The fields of the group editFor, as typed.
	editFor   string
	name      string
	nameSig   *ui.Signal[string]
	prompt    string
	promptSig *ui.Signal[string]
	// The website rule being added, and why it is not valid.
	urlIn     string
	urlInSig  *ui.Signal[string]
	urlErr    string
	urlErrSig *ui.Signal[string]
	// The key after inserting: the select's label, the typed keys.
	keySel       string
	keyCustom    bool
	keyCustomSig *ui.Signal[bool]
	keyText      string
	keyTextSig   *ui.Signal[string]
	keyErr       string
	keyErrSig    *ui.Signal[string]
	// The Add apps dialog.
	appsOpen     bool
	appsOpenSig  *ui.Signal[bool]
	appsQuery    string
	appsQuerySig *ui.Signal[string]
	apps         []proto.AppInfo
	appsLoading  bool
	appsErr      string
	bundleIn     string
	bundleInSig  *ui.Signal[string]
	// The Browsers dialog.
	browsersOpen    bool
	browsersOpenSig *ui.Signal[bool]
	brID, brName    string
	brIDSig         *ui.Signal[string]
	brNameSig       *ui.Signal[string]
	// The Delete dialog.
	delAsk    bool
	delAskSig *ui.Signal[bool]
}

func (a *app) initAE() *aePageState {
	p := &a.aePage
	p.list.init()
	if p.selSig == nil {
		p.selSig = ui.NewSignal(p.sel)
	}
	if p.nameSig == nil {
		p.nameSig = ui.NewSignal(p.name)
	}
	if p.promptSig == nil {
		p.promptSig = ui.NewSignal(p.prompt)
	}
	if p.urlInSig == nil {
		p.urlInSig = ui.NewSignal(p.urlIn)
	}
	if p.urlErrSig == nil {
		p.urlErrSig = ui.NewSignal(p.urlErr)
	}
	if p.keyCustomSig == nil {
		p.keyCustomSig = ui.NewSignal(p.keyCustom)
	}
	if p.keyTextSig == nil {
		p.keyTextSig = ui.NewSignal(p.keyText)
	}
	if p.keyErrSig == nil {
		p.keyErrSig = ui.NewSignal(p.keyErr)
	}
	if p.appsOpenSig == nil {
		p.appsOpenSig = ui.NewSignal(p.appsOpen)
	}
	if p.appsQuerySig == nil {
		p.appsQuerySig = ui.NewSignal(p.appsQuery)
	}
	if p.bundleInSig == nil {
		p.bundleInSig = ui.NewSignal(p.bundleIn)
	}
	if p.browsersOpenSig == nil {
		p.browsersOpenSig = ui.NewSignal(p.browsersOpen)
	}
	if p.brIDSig == nil {
		p.brIDSig = ui.NewSignal(p.brID)
	}
	if p.brNameSig == nil {
		p.brNameSig = ui.NewSignal(p.brName)
	}
	if p.delAskSig == nil {
		p.delAskSig = ui.NewSignal(p.delAsk)
	}
	return p
}

// aeShown runs when the page shows: the preview reads the app in front.
func (a *app) aeShown() { a.refreshPreview(true) }

// aeGroup is the group shown, its index (-1: none).
func (a *app) aeGroup() (appctx.Group, int) {
	p := a.initAE()
	for i, g := range a.aeRules.Groups {
		if g.ID == p.sel {
			return g, i
		}
	}
	if len(a.aeRules.Groups) > 0 {
		p.sel = a.aeRules.Groups[0].ID
		p.selSig.Set(p.sel)
		return a.aeRules.Groups[0], 0
	}
	return appctx.Group{}, -1
}

// updateGroup changes the group id with fn.
func (a *app) updateGroup(id string, fn func(g *appctx.Group)) {
	r := cloneRules(a.aeRules)
	for i := range r.Groups {
		if r.Groups[i].ID == id {
			fn(&r.Groups[i])
		}
	}
	a.setRules(r)
}

// addGroup adds a group and shows it.
func (a *app) addGroup() {
	p := a.initAE()
	r := cloneRules(a.aeRules)
	name := i18n.T("Group %d", len(r.Groups)+1)
	g := appctx.NewGroup(newGroupID(), name)
	r.Groups = append(r.Groups, g)
	p.sel = g.ID
	p.selSig.Set(g.ID)
	p.editFor = ""
	p.list.setOpen(false) // the drawer gives way to the new group
	a.setRules(r)
}

// deleteGroup deletes the group shown.
func (a *app) deleteGroup(id string) {
	p := a.initAE()
	r := cloneRules(a.aeRules)
	r.Groups = slices.DeleteFunc(r.Groups, func(g appctx.Group) bool { return g.ID == id })
	p.sel, p.editFor = "", ""
	p.selSig.Set("")
	a.setRules(r)
	a.toast(i18n.T("Group deleted"))
}

func (a *app) appEnhancementPage() {

	t := viewTheme()
	p := a.initAE()
	pageHeader(i18n.T("App enhancement"), func() {
		ui.Show(func() bool {
			inline, _ := p.list.layout(a, px(t, aeListW), px(t, aeMainMinW))
			return !inline
		}, func() {
			p.list.toggle(a, px(t, aeListW), px(t, aeMainMinW), icons.SidebarMinimalistic, i18n.T("Show the groups"), i18n.T("Hide the groups"))
		})
		ui.Dynamic(func() {
			a.rev.Get()
			on := a.prefs.AppEnhancement.Enabled
			state := i18n.T("Off")
			if on {
				state = i18n.T("On")
			}
			caption(state).Style(style.SingleLine(true))
			onSig := ui.NewSignal(on)
			ui.Switch(onSig, "").Key("ae-on").Label(i18n.T("Use App enhancement")).Tooltip(i18n.T("Use App enhancement")).OnChange(func() {
				v := onSig.Peek()
				a.updateSettings(func(s *settings.Settings) { s.AppEnhancement.Enabled = v })
			})
		})
		primaryIconButton(icons.Add, i18n.T("New group")).Key("ae-add").OnClick(func() {
			a.addGroup()
		})
		// The browsers: a setting of the page, not a group, so not in
		// the groups' list.
		iconButton(icons.Global, i18n.T("Browsers")).Key("ae-browsers").
			Tooltip(i18n.T("Browsers: which apps are browsers, read for their tab's address")).OnClick(func() {
			a.openBrowsers()
		})
	})
	ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
		p.list.view(a, "ae-groups", i18n.T("Groups"), true, px(t, aeListW), px(t, aeMainMinW), func() { a.aeGroupList() })
		ui.ScrollView().Key("ae-main").Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			ui.Column().Style(style.Padding(0, px(t, sp6), px(t, sp6)), style.Gap(px(t, sp3)), style.MaxWidth(px(t, 760))).Children(func() {
				a.aePreviewCard()
				ui.Show(func() bool {
					a.rev.Get()
					return !a.prefs.AppEnhancement.Enabled
				}, func() {
					notice("ae-off", noticeInfo, i18n.T("App enhancement is off: every app gets only the features' own rules."), "", nil, nil)
				})
				ui.Show(func() bool {
					a.rev.Get()
					return a.aeErr != ""
				}, func() {
					notice("ae-err", noticeError, i18n.T("Could not read the groups."), a.aeErr, nil, nil)
				})
				ui.Dynamic(func() {
					p.selSig.Get()
					// Re-check when groups become empty or non-empty.
					if len(a.aeRules.Groups) == 0 {
						a.rev.Get()
					}
					g, i := a.aeGroup()
					if i < 0 {
						a.aeEmpty()
						return
					}
					a.aeDetail(g)
				})
			})
		})
	})
	a.aeAppsDialog()
	a.aeBrowsersDialog()
	a.aeDeleteDialog()
	ui.Effect(func() {
		a.rev.Get()
		p.selSig.Get()
		p.appsOpenSig.Get()
		p.browsersOpenSig.Get()
		a.flushIcons() // appicons.go: the icons the rows asked for
	})
}

// openBrowsers opens the Browsers dialog, with the apps on this Mac.
func (a *app) openBrowsers() {
	p := a.initAE()
	p.browsersOpen = true
	p.browsersOpenSig.Set(true)
	if len(p.apps) == 0 {
		a.loadApps()
	}
}

// aeEmpty is the page without groups.
func (a *app) aeEmpty() {
	emptyState(appEnhancementIcon, i18n.T("Rules for the app or website in front"),
		i18n.T("Group apps and website addresses, and give each group a scene prompt (a chat app, your mail, code review). It is added on top of the features' own rules when you dictate there."), func() {
			ghostIconButton(icons.Add, i18n.T("New group")).Key("ae-empty-add").OnClick(func() {
				a.addGroup()
			})
		})
}

// ---- The list ----

// groupSummary is a group's second line: its apps and sites.
func groupSummary(g appctx.Group) string {
	var parts []string
	if n := len(g.Apps); n > 0 {
		parts = append(parts, i18n.N(n, "%d app", "%d apps", n))
	}
	if n := len(g.URLs); n > 0 {
		parts = append(parts, i18n.N(n, "%d website", "%d websites", n))
	}
	if len(parts) == 0 {
		return i18n.T("Empty")
	}
	return strings.Join(parts, " · ")
}

func (a *app) aeGroupList() {

	t := viewTheme()
	p := a.initAE()
	ui.Dynamic(func() {
		a.rev.Get()
		p.selSig.Get()
		_, _ = a.aeGroup()
		match := a.previewMatch()
		ui.Column().Style(style.Padding(px(t, sp2), px(t, sp2), px(t, sp4)), style.Gap(px(t, 2))).Children(func() {
			for _, g := range a.aeRules.Groups {
				g := g
				selected := p.sel == g.ID
				bg := style.Background(uiTok.Hover)
				if selected {
					bg = style.Background(uiTok.Pressed)
				}
				var rowAttrs []style.Attr
				rowAttrs = append(rowAttrs, style.Padding(px(t, 6), px(t, sp2)), style.Radius(px(t, radiusControl)), style.Gap(px(t, sp2)), style.Align(style.Center))
				if selected {
					rowAttrs = append(rowAttrs, bg)
				} else {
					rowAttrs = append(rowAttrs, style.Hover(style.Background(uiTok.Hover)))
				}
				row := ui.ButtonBase().Key("ae-group-" + g.ID).Style(rowAttrs...).Label(g.Name)
				row.OnClick(func() {
					p.sel = g.ID
					p.selSig.Set(g.ID)
					p.list.setOpen(false)
				})
				row.Children(func() {
					col := uiTok.Success
					if !g.Enabled {
						col = uiTok.G[5]
					}
					statusDot(col)
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 1))).Children(func() {
						name := g.Name
						if name == "" {
							name = i18n.T("Untitled")
						}
						txAttrs := []style.Attr{style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)}
						if !g.Enabled {
							txAttrs = append(txAttrs, style.TextColor(uiTok.Text2))
						}
						ui.Text(name).Style(txAttrs...)
						ui.Text(groupSummary(g)).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
					})
					if match.GroupID() == g.ID {
						iconMark(icons.Target, uiTok.Accent, i18n.T("Matches the app in front"))
					}
				})
			}
		})
	})
}
