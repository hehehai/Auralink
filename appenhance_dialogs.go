package main

// The App enhancement page's dialogs (appenhance_page.go): adding apps,
// the browsers whose addresses are read, and deleting a group.

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/appctx"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
)

// ---- Dialogs ----

// loadApps asks the helper for the running and installed apps.
func (a *app) loadApps() {
	p := a.initAE()
	if !a.helperReady() {
		p.appsErr = i18n.T("The helper is not running: add an app by its bundle ID.")
		a.bump()
		return
	}
	p.appsLoading, p.appsErr = true, ""
	a.bump()
	helperCall(a, proto.MethodAppList, proto.AppListParams{Installed: true}, 10*time.Second, func(res proto.AppListResult, err error) {
		p := a.initAE()
		p.appsLoading = false
		if err != nil {
			p.appsErr = err.Error()
			return
		}
		p.apps = slices.DeleteFunc(res.Apps, func(x proto.AppInfo) bool { return isSelf(proto.App{PID: x.PID, BundleID: x.BundleID}) })
	})
}

func (a *app) aeAppsDialog() {

	t := viewTheme()
	p := a.initAE()
	ui.Show(p.appsOpenSig, func() {
		g, i := a.aeGroup()
		if i < 0 {
			return
		}
		groupID := g.ID
		dialogFrame("ae-apps-dlg", p.appsOpenSig, i18n.T("Add apps to %s", g.Name), i18n.T("Running apps first, then the ones in Applications."), 480, func() {
			ui.Row().Children(func() {
				searchField("ae-apps-search", p.appsQuerySig, i18n.T("Search apps"), 0)
			})
			ui.Dynamic(func() {
				a.rev.Get()
				qStr := p.appsQuerySig.Get()
				p.appsQuery = qStr
				cur, idx := a.aeGroup()
				if idx < 0 {
					return
				}
				switch {
				case p.appsLoading:
					ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
						ui.Spinner().Style(style.Width(px(t, 16)), style.Height(px(t, 16)))
						caption(i18n.T("Looking for apps…"))
					})
				case p.appsErr != "":
					warnLine(p.appsErr)
				}
				q := strings.ToLower(strings.TrimSpace(qStr))
				apps := slices.Clone(p.apps)
				slices.SortStableFunc(apps, func(x, y proto.AppInfo) int {
					switch {
					case x.Running == y.Running:
						return 0
					case x.Running:
						return -1
					}
					return 1
				})
				shown := 0
				ui.Column().Key("ae-apps-list").Style(style.Gap(px(t, 2))).Children(func() {
					// Icons load as rows show: the first screenful at once, the
					// others as they scroll into view.
					const eager = 12
					for _, app := range apps {
						if q != "" && !strings.Contains(strings.ToLower(app.Name), q) && !strings.Contains(strings.ToLower(app.BundleID), q) {
							continue
						}
						shown++
						info := app
						member := cur.HasApp(info.BundleID)
						row := ui.ButtonBase().Key("ae-pick-"+info.BundleID).Style(
							style.Padding(px(t, 6), px(t, sp2)),
							style.Radius(px(t, radiusControl)),
							style.Gap(px(t, sp2)),
							style.Align(style.Center),
							style.Hover(style.Background(uiTok.Hover)),
						).Label(info.Name).Checked(member)
						row.OnClick(func() {
							a.updateGroup(groupID, func(g *appctx.Group) {
								if g.HasApp(info.BundleID) {
									g.Apps = slices.DeleteFunc(g.Apps, func(m appctx.App) bool { return strings.EqualFold(m.BundleID, info.BundleID) })
								} else {
									g.Apps = append(g.Apps, appctx.App{BundleID: info.BundleID, Name: info.Name})
								}
							})
						})
						ref := proto.AppRef{BundleID: info.BundleID, Path: info.Path}
						visible := shown <= eager
						if !visible {
							inView := row.InView(ui.InViewOptions{})
							ui.Effect(func() {
								if inView.Get() {
									a.appIconBitmap(ref, true)
									a.flushIcons()
								}
							})
						}
						row.Children(func() {
							a.appIcon(ref, 20, visible)
							ui.Text(info.Name).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
							truncText(info.BundleID).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.Grow(1))
							if info.Running {
								tagChip(i18n.T("Running"))
							}
							// In the group: a check at the end (the room kept for
							// the others, so the rows line up).
							mark := ui.Box().Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true))
							if member {
								mark.Children(func() {
									ui.Icon(icons.CheckCircle.Bold).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Success))
								})
							}
						})
					}
				})
				if shown == 0 && !p.appsLoading && len(p.apps) > 0 {
					caption(i18n.T("No app matches."))
				}
			})
			ui.Box().Style(style.Height(1), style.Background(uiTok.Line), style.NoShrink(true), style.Margin(px(t, sp1), 0))
			caption(i18n.T("Not listed? Add it by its bundle ID:"))
			addBundle := func() {
				id := strings.TrimSpace(p.bundleIn)
				if id == "" || strings.ContainsAny(id, " /") {
					return
				}
				a.updateGroup(groupID, func(g *appctx.Group) {
					if !g.HasApp(id) {
						g.Apps = append(g.Apps, appctx.App{BundleID: id})
					}
				})
				p.bundleIn = ""
				p.bundleInSig.Set("")
			}
			ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
				ui.TextInput(p.bundleInSig).Placeholder("com.example.app").
					OnChange(func() { p.bundleIn = p.bundleInSig.Peek() }).
					OnSubmit(addBundle).
					Key("ae-bundle-in").Label(i18n.T("Bundle ID")).Style(style.Font("monospace"), style.Grow(1), style.MinWidth(0))
				ui.Dynamic(func() {
					id := strings.TrimSpace(p.bundleInSig.Get())
					ui.Button(i18n.T("Add")).Key("ae-bundle-add").Label(i18n.T("Add the bundle ID")).Disabled(id == "" || strings.ContainsAny(id, " /")).OnClick(addBundle)
				})
			})
		}, func() {
			ui.Spacer()
			ui.Button(i18n.T("Done")).Key("ae-apps-done").OnClick(func() {
				p.appsOpen = false
				p.appsOpenSig.Set(false)
			})
		})
	})
}

// appPath is the bundle of bundleID as app.list said, "" when it did not
// list it (the helper finds the app by its id).
func (a *app) appPath(bundleID string) string {
	for _, x := range a.aePage.apps {
		if strings.EqualFold(x.BundleID, bundleID) {
			return x.Path
		}
	}
	return ""
}

// browserState says what the last shortcut in a browser told of its
// address.
func (a *app) browserState(b appctx.Browser) (string, noticeKind) {
	if r, ok := a.urlReads[b.BundleID]; ok {
		if r.ok {
			return i18n.T("Address read"), noticeOK
		}
		return i18n.T("No address: app only"), noticeWarn
	}
	if b.Engine == appctx.Gecko || b.Engine == "" {
		return i18n.T("Not tried; may be app only"), noticeInfo
	}
	return i18n.T("Not tried yet"), noticeInfo
}

func (a *app) aeBrowsersDialog() {

	t := viewTheme()
	p := a.initAE()
	ui.Show(p.browsersOpenSig, func() {
		dialogFrame("ae-browsers-dlg", p.browsersOpenSig, i18n.T("Browsers"),
			i18n.T("Read through Accessibility only: no browser permission to grant."), 520, func() {
				caption(i18n.T("At each shortcut in a browser, Auralink reads its tab's address. A browser that shows none matches only as an app."))
				ui.Dynamic(func() {
					a.rev.Get()
					custom := a.prefs.AppEnhancement.Browsers
					// The browsers on this Mac (once the helper listed the apps),
					// the others in a line.
					installed := map[string]bool{}
					for _, x := range p.apps {
						installed[strings.ToLower(x.BundleID)] = true
					}
					var shown []appctx.Browser
					var others []string
					for _, b := range appctx.Browsers(custom) {
						if len(p.apps) == 0 || installed[strings.ToLower(b.BundleID)] || !appctx.IsBuiltin(b.BundleID) {
							shown = append(shown, b)
						} else {
							others = append(others, b.Name)
						}
					}
					ui.Column().Key("ae-browser-list").Style(style.Gap(px(t, 2))).Children(func() {
						for _, b := range shown {
							b := b
							ui.Row().Key("ae-browser-"+b.BundleID).Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.MinHeight(px(t, 30))).Children(func() {
								text, kind := a.browserState(b)
								col := uiTok.Text3
								switch kind {
								case noticeOK:
									col = uiTok.Success
								case noticeWarn:
									col = uiTok.Warning
								}
								a.appIcon(proto.AppRef{BundleID: b.BundleID, Path: a.appPath(b.BundleID)}, 24, true)
								ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
									ui.Text(b.Name).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
									truncText(b.BundleID).Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3))
								})
								statusDot(col).Tooltip(text)
								truncText(text).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.MaxWidth(px(t, 200)))
								if !appctx.IsBuiltin(b.BundleID) {
									iconButton(icons.Close, i18n.T("Remove %s", b.Name)).Key("rm").OnClick(func() {
										id := b.BundleID
										a.updateSettings(func(s *settings.Settings) {
											s.AppEnhancement.Browsers = slices.DeleteFunc(slices.Clone(s.AppEnhancement.Browsers), func(x settings.Browser) bool {
												return strings.EqualFold(x.BundleID, id)
											})
										})
									})
								}
							})
						}
					})
					if len(others) > 0 {
						caption(i18n.T("Also known when installed: %s.", strings.Join(others, i18n.T(", ")))).Style(style.TextColor(uiTok.Text3))
					}
				})
				ui.Box().Style(style.Height(1), style.Background(uiTok.Line), style.NoShrink(true), style.Margin(px(t, sp1), 0))
				caption(i18n.T("Another browser: its bundle ID (and a name)."))
				ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Wrap(true)).Children(func() {
					ui.TextInput(p.brIDSig).Placeholder("com.example.browser").Key("ae-br-id").Label(i18n.T("Bundle ID")).Style(style.Font("monospace"), style.Grow(1), style.Basis(px(t, 180)), style.MinWidth(0)).OnChange(func() {
						p.brID = p.brIDSig.Peek()
					})
					ui.TextInput(p.brNameSig).Placeholder(i18n.T("Name")).Key("ae-br-name").Label(i18n.T("Name")).Style(style.Width(px(t, 140))).OnChange(func() {
						p.brName = p.brNameSig.Peek()
					})
					ui.Dynamic(func() {
						a.rev.Get()
						id := strings.TrimSpace(p.brIDSig.Get())
						custom := a.prefs.AppEnhancement.Browsers
						ui.Button(i18n.T("Add")).Key("ae-br-add").Label(i18n.T("Add the browser")).Disabled(id == "" || strings.ContainsAny(id, " /") || appctx.IsBrowser(id, custom)).OnClick(func() {
							b := settings.Browser{BundleID: id, Name: strings.TrimSpace(p.brName)}
							a.updateSettings(func(s *settings.Settings) {
								s.AppEnhancement.Browsers = append(slices.Clone(s.AppEnhancement.Browsers), b)
							})
							p.brID, p.brName = "", ""
							p.brIDSig.Set("")
							p.brNameSig.Set("")
						})
					})
				})
			}, func() {
				ui.Spacer()
				ui.Button(i18n.T("Done")).Key("ae-browsers-done").OnClick(func() {
					p.browsersOpen = false
					p.browsersOpenSig.Set(false)
				})
			})
	})
}

func (a *app) aeDeleteDialog() {
	p := a.initAE()
	ui.Show(p.delAskSig, func() {
		g, i := a.aeGroup()
		if i < 0 {
			return
		}
		groupID := g.ID
		dialogFrame("ae-del", p.delAskSig, i18n.T("Delete “%s”?", g.Name), "", 420, func() {
			ui.Text(i18n.T("Its apps and websites go back to the features' own rules. This cannot be undone."))
		}, func() {
			ui.Spacer()
			ui.Button(i18n.T("Cancel")).Key("ae-del-cancel").AutoFocus().OnClick(func() {
				p.delAsk = false
				p.delAskSig.Set(false)
			})
			recordButton(i18n.T("Delete")).Key("ae-del-ok").OnClick(func() {
				p.delAsk = false
				p.delAskSig.Set(false)
				a.deleteGroup(groupID)
			})
		})
	})
}
