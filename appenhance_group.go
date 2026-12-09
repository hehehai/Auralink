package main

// A group's details on the App enhancement page (appenhance_page.go): its
// name and scene prompt, its apps, its addresses and the key pressed after a
// paste.

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/appctx"
	"github.com/hehehai/Auralink/internal/compose"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/uitext"
)

// ---- The group ----

// aeSyncFields sets the fields from the group when another group shows,
// or the group changed elsewhere and nothing typed waits.
func (a *app) aeSyncFields(g appctx.Group) {
	p := a.initAE()
	if p.editFor == g.ID {
		return
	}
	p.editFor = g.ID
	p.name, p.prompt = g.Name, g.Prompt
	p.nameSig = ui.NewSignal(p.name)
	p.promptSig = ui.NewSignal(p.prompt)
	p.urlIn, p.urlErr = "", ""
	p.urlInSig = ui.NewSignal("")
	p.urlErrSig = ui.NewSignal("")
	p.keyCustom, p.keyErr = false, ""
	p.keyCustomSig = ui.NewSignal(false)
	p.keyErrSig = ui.NewSignal("")
	p.keyText = g.AutoKey
	p.keyTextSig = ui.NewSignal(g.AutoKey)
	p.keySel = uitext.AutoKeyLabel(g.AutoKey)
}

func (a *app) aeDetail(g appctx.Group) {
	c := ui.Current()
	t := c.Theme()
	p := a.initAE()
	a.aeSyncFields(g)
	id := g.ID
	card().Key("ae-head-" + id).Children(func() {
		ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
			ui.TextInput(p.nameSig).Placeholder(i18n.T("Group name")).Key("ae-name").Label(i18n.T("Group name")).Style(s.Grow(1), s.MinWidth(0)).OnChange(func() {
				name := p.nameSig.Peek()
				p.name = name
				a.updateGroup(id, func(g *appctx.Group) { g.Name = name })
			})
			ui.Dynamic(func() {
				a.rev.Get()
				cur, _ := a.aeGroup()
				onSig := ui.NewSignal(cur.Enabled)
				ui.Switch(onSig, "").Key("ae-enabled").Label(i18n.T("Group on")).Tooltip(i18n.T("Group on")).OnChange(func() {
					v := onSig.Peek()
					a.updateGroup(id, func(g *appctx.Group) { g.Enabled = v })
				})
			})
			moreMenu("", func(m *ui.Menu) {
				m.Item(i18n.T("Delete the group…")).OnClick(func() {
					p.delAsk = true
					p.delAskSig.Set(true)
				})
			}).Key("ae-more")
		})
		// The features it applies to.
		ui.Dynamic(func() {
			a.rev.Get()
			cur, _ := a.aeGroup()
			ui.Row().Style(s.Wrap(true), s.GapX(px(t, sp4)), s.GapY(px(t, sp1)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(px(t, 6)), s.Align(s.Center)).Children(func() {
					caption(i18n.T("Applies to"))
					infoTip(i18n.T("Transcribe: the scene shapes the clean-up. Rewrite: it helps read your spoken instruction. Translate: off by default, since a scene's tone rarely belongs in a translation."))
				})
				for _, f := range []struct {
					key, label string
					get        func(appctx.Features) bool
					set        func(*appctx.Features, bool)
				}{
					{"ae-f-transcribe", i18n.T("Transcribe"), func(f appctx.Features) bool { return f.Transcribe }, func(f *appctx.Features, v bool) { f.Transcribe = v }},
					{"ae-f-translate", i18n.T("Translate"), func(f appctx.Features) bool { return f.Translate }, func(f *appctx.Features, v bool) { f.Translate = v }},
					{"ae-f-rewrite", i18n.T("Rewrite"), func(f appctx.Features) bool { return f.Rewrite }, func(f *appctx.Features, v bool) { f.Rewrite = v }},
				} {
					vSig := ui.NewSignal(f.get(cur.Features))
					set := f.set
					ui.Checkbox(vSig, f.label).Key(f.key).Label(i18n.T("Use the group for %s", f.label)).OnChange(func() {
						on := vSig.Peek()
						a.updateGroup(id, func(g *appctx.Group) { set(&g.Features, on) })
					})
				}
			})
		})
	})
	a.aeScene(id)
	a.aeApps(id)
	a.aeURLs(id)
	a.aeAutoKey(id)
}

// aeScene is the scene prompt.
func (a *app) aeScene(groupID string) {
	c := ui.Current()
	t := c.Theme()
	p := a.initAE()
	sectionTitleTip(i18n.T("Scene prompt"), i18n.T("Added on top of the features' basic clean-up and your rules, never instead of them: say what is special here (tone, format, names)."))
	ui.TextArea(p.promptSig).
		Placeholder(i18n.T("For example: this is a team chat; keep it short and casual, no greetings or sign-offs.")).Key("ae-prompt").Label(i18n.T("Scene prompt of the group")).
		Style(s.MinHeight(px(t, 88))).
		OnChange(func() {
			v := p.promptSig.Peek()
			p.prompt = v
			a.updateGroup(groupID, func(g *appctx.Group) { g.Prompt = v })
		})
	ui.Row().Key("ae-vars").Style(s.Wrap(true), s.Gap(px(t, sp1)), s.Align(s.Center)).Children(func() {
		caption(i18n.T("Variables:"))
		for _, name := range compose.VariableNames {
			token := "{{" + name + "}}"
			b := ui.ButtonBase().Key("ae-var-"+name).Style(
				s.Padding(px(t, 2), px(t, 6)),
				s.Radius(px(t, 4)),
				s.Background(uiTok.Hover),
				s.Hover(s.Background(uiTok.Pressed)),
				s.NoShrink(true),
			).Label(token).Tooltip(variableInfo(name))
			b.Children(func() {
				ui.Text(token).Style(s.FontSize(px(t, fsCaption)), s.Font("monospace"), s.SingleLine(true))
			})
			b.OnClick(func() {
				c.WriteClipboard(token)
				a.toast(i18n.T("Copied"))
			})
		}
	})
}

// aeApps are the member apps.
func (a *app) aeApps(groupID string) {
	c := ui.Current()
	t := c.Theme()
	p := a.initAE()
	sectionTitleAdd("ae-add-app", i18n.T("Apps"), i18n.T("Dictating in one of these apps uses the group. A browser here covers the websites no website rule of any group matches."), i18n.T("Add apps…"), func() {
		p.appsOpen, p.appsQuery, p.bundleIn = true, "", ""
		p.appsOpenSig.Set(true)
		p.appsQuerySig.Set("")
		p.bundleInSig.Set("")
		a.loadApps()
	})
	ui.Dynamic(func() {
		a.rev.Get()
		g, i := a.aeGroup()
		if i < 0 || g.ID != groupID {
			return
		}
		card().Key("ae-apps").Style(s.Gap(px(t, sp1))).Children(func() {
			if len(g.Apps) == 0 {
				caption(i18n.T("No apps yet."))
			}
			for i, m := range g.Apps {
				ui.Row().Key("ae-app-"+m.BundleID).Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.MinHeight(px(t, 28))).Children(func() {
					a.appIcon(proto.AppRef{BundleID: m.BundleID, Path: a.appPath(m.BundleID)}, 20, true)
					name := m.Name
					if name == "" {
						name = m.BundleID
					}
					ui.Text(name).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
					truncText(m.BundleID).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text3), s.Grow(1))
					if appctx.IsBrowser(m.BundleID, a.prefs.AppEnhancement.Browsers) {
						tagChip(i18n.T("Browser"))
					}
					idx := i
					iconButton(icons.Close, i18n.T("Remove %s", name)).Key("rm").OnClick(func() {
						a.updateGroup(g.ID, func(g *appctx.Group) {
							if idx < len(g.Apps) {
								g.Apps = slices.Delete(g.Apps, idx, idx+1)
							}
						})
					})
				})
			}
		})
	})
}

// aeURLs are the website rules.
func (a *app) aeURLs(groupID string) {
	c := ui.Current()
	t := c.Theme()
	p := a.initAE()
	sectionTitleTip(i18n.T("Websites"), i18n.T("In a browser, the address of the tab in front is matched against these rules: a site (github.com), a part of it (github.com/acme/*), any subdomain (*.notion.so). * stands for anything. A website rule wins over the browser's own group; the most specific rule wins."))
	card().Key("ae-urls").Style(s.Gap(px(t, sp1))).Children(func() {
		ui.Dynamic(func() {
			a.rev.Get()
			g, i := a.aeGroup()
			if i < 0 || g.ID != groupID {
				return
			}
			if len(g.URLs) == 0 {
				caption(i18n.T("No website rules yet."))
			}
			for i, u := range g.URLs {
				ui.Row().Key(fmt.Sprintf("ae-url-%d", i)).Style(s.Gap(px(t, sp2)), s.Align(s.Center), s.MinHeight(px(t, 28))).Children(func() {
					ui.Icon(icons.LinkMinimalistic2.Linear).Style(s.Width(px(t, 16)), s.Height(px(t, 16)), s.TextColor(uiTok.Text2), s.NoShrink(true))
					ui.Text(u).Style(s.Font("monospace"), s.FontSize(px(t, fsCaption)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
					canon := appctx.CanonicalPattern(u)
					if err := appctx.CheckPattern(u); err != nil {
						iconMark(icons.DangerTriangle, uiTok.Warning, uitext.PatternErrorText(err))
					} else if canon != strings.ToLower(strings.TrimSpace(u)) {
						truncText(i18n.T("matches %s", canon)).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text3))
					}
					ui.Spacer()
					idx := i
					iconButton(icons.Close, i18n.T("Remove %s", u)).Key("rm").OnClick(func() {
						a.updateGroup(g.ID, func(g *appctx.Group) {
							if idx < len(g.URLs) {
								g.URLs = slices.Delete(g.URLs, idx, idx+1)
							}
						})
					})
				})
			}
		})
		addURL := func() {
			if g, i := a.aeGroup(); i >= 0 && g.ID == groupID {
				a.aeAddURL(g)
			}
		}
		ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
			ui.TextInput(p.urlInSig).Placeholder("github.com/acme/*").
				OnChange(func() {
					p.urlIn = p.urlInSig.Peek()
					p.urlErr = ""
					p.urlErrSig.Set("")
				}).
				OnSubmit(addURL).
				Key("ae-url-in").Label(i18n.T("New website rule")).
				Style(s.Font("monospace"), s.Grow(1), s.MinWidth(0), s.MaxWidth(px(t, 360)))
			ui.Dynamic(func() {
				v := p.urlInSig.Get()
				ui.Button(i18n.T("Add")).Key("ae-url-add").Label(i18n.T("Add the website rule")).Disabled(strings.TrimSpace(v) == "").OnClick(addURL)
			})
		})
		ui.Dynamic(func() {
			if err := p.urlErrSig.Get(); err != "" {
				warnLine(err)
			}
		})
	})
}

// aeAddURL adds the typed rule, if it is valid and new.
func (a *app) aeAddURL(g appctx.Group) {
	p := a.initAE()
	u := strings.TrimSpace(p.urlIn)
	if u == "" {
		return
	}
	if err := appctx.CheckPattern(u); err != nil {
		p.urlErr = uitext.PatternErrorText(err)
		p.urlErrSig.Set(p.urlErr)
		return
	}
	if slices.ContainsFunc(g.URLs, func(v string) bool { return appctx.CanonicalPattern(v) == appctx.CanonicalPattern(u) }) {
		p.urlErr = i18n.T("This rule is in the group already.")
		p.urlErrSig.Set(p.urlErr)
		return
	}
	a.updateGroup(g.ID, func(g *appctx.Group) { g.URLs = append(g.URLs, u) })
	p.urlIn, p.urlErr = "", ""
	p.urlInSig.Set("")
	p.urlErrSig.Set("")
}

// autoKeys are the auto key choices besides None and Custom.
var autoKeys = []string{"Return", "Command+Return", "Shift+Return", "Control+Return", "Option+Return"}

// aeAutoKey is the key after inserting.
func (a *app) aeAutoKey(groupID string) {
	c := ui.Current()
	t := c.Theme()
	p := a.initAE()
	sectionTitle(i18n.T("After inserting"))
	ui.Dynamic(func() {
		a.rev.Get()
		custom := p.keyCustomSig.Get()
		g, i := a.aeGroup()
		if i < 0 || g.ID != groupID {
			return
		}
		settingRow("ae-key", i18n.T("Press a key"), i18n.T("Pressed right after the text is inserted, as when a chat app sends with Return. Not pressed when the result shows in the answer card."), func() {
			opts := []string{i18n.T("None")}
			byLabel := map[string]string{i18n.T("None"): ""}
			for _, k := range autoKeys {
				l := uitext.AutoKeyLabel(k)
				opts = append(opts, l)
				byLabel[l] = k
			}
			if cur := appctx.CanonicalAutoKey(g.AutoKey); cur != "" && !slices.Contains(autoKeys, cur) {
				l := uitext.AutoKeyLabel(cur)
				opts = append(opts, l)
				byLabel[l] = cur
			}
			opts = append(opts, i18n.T("Custom…"))
			if custom {
				p.keySel = i18n.T("Custom…")
			} else if !slices.Contains(opts, p.keySel) {
				p.keySel = uitext.AutoKeyLabel(g.AutoKey)
			}
			selSig := ui.NewSignal(p.keySel)
			ui.Select(selSig, opts).Key("ae-key-sel").Label(i18n.T("Key after inserting")).Style(s.Width(px(t, 180))).OnChange(func() {
				v := selSig.Peek()
				p.keySel = v
				if p.keySel == i18n.T("Custom…") {
					p.keyCustom, p.keyText, p.keyErr = true, g.AutoKey, ""
					p.keyTextSig.Set(g.AutoKey)
					p.keyErrSig.Set("")
					p.keyCustomSig.Set(true)
					return
				}
				keys := byLabel[p.keySel]
				p.keyCustom, p.keyErr = false, ""
				p.keyErrSig.Set("")
				p.keyCustomSig.Set(false)
				a.updateGroup(g.ID, func(g *appctx.Group) { g.AutoKey = keys })
			})
		})
	})
	ui.Show(p.keyCustomSig, func() {
		edited := false
		commit := func() {
			if _, err := appctx.ParseAutoKey(p.keyText); err != nil || strings.TrimSpace(p.keyText) == "" {
				p.keyErr = i18n.T("One key, with modifiers or not: Return, Command+Return, Tab.")
				p.keyErrSig.Set(p.keyErr)
			} else {
				keys := appctx.CanonicalAutoKey(p.keyText)
				p.keyErr, p.keyCustom, p.keySel = "", false, uitext.AutoKeyLabel(keys)
				p.keyErrSig.Set("")
				p.keyCustomSig.Set(false)
				a.updateGroup(groupID, func(g *appctx.Group) { g.AutoKey = keys })
			}
		}
		ui.TextInput(p.keyTextSig).Placeholder("Command+Return").
			OnChange(func() {
				p.keyText = p.keyTextSig.Peek()
				edited = true
			}).
			OnSubmit(commit).
			Key("ae-key-custom").Label(i18n.T("Custom key after inserting")).Style(s.Font("monospace"), s.MaxWidth(px(t, 300))).
			OnFocus(func(focused bool) {
				if !focused && edited {
					edited = false
					commit()
				}
			})
		ui.Dynamic(func() {
			if err := p.keyErrSig.Get(); err != "" {
				warnLine(err)
			} else {
				caption(i18n.T("Type the keys and press Return: Command+Return, Control+Return, Tab."))
			}
		})
	})
}
