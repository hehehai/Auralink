package main

// The sidebar's layouts (M7a): the full sidebar, resizable, whose width
// and closed sections the settings remember, and the icon rail
// (Settings → Appearance, or the ‹ button) that keeps only the icons;
// until the user chooses, the rail shows while the window is narrow.

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/settings"
)

// railWidth is the icon rail's width, DIPs at 100 %.
const railWidth = 52

// navState is the sidebar's view state.
type navState struct {
	navOpen    map[string]*ui.Signal[bool] // sections: open or closed
	sideW      *ui.Signal[float32]         // the sidebar's width, DIPs at the theme's scale
	sideWScale float32                     // the px factor sideW was computed at
	sideWStop  func()                      // cancels pending sidebar width save
	// narrowWindow: the window is narrower than autoRailWidth (railMode).
	narrowWindow bool
}

// autoRailWidth: below this window width (DIPs at 100 %) the automatic
// sidebar shows icons only.
const autoRailWidth = 740

func (a *app) ensureSideW(t *ui.Theme) *ui.Signal[float32] {
	scale := px(t, 1)
	if a.sideW == nil {
		w := a.prefs.Appearance.SidebarWidth
		if w == 0 {
			w = sidebarWidth
		}
		a.sideW = ui.NewSignal(px(t, float32(w)))
		a.sideWScale = scale
	} else if a.sideWScale != scale {
		w := a.prefs.Appearance.SidebarWidth
		if w == 0 {
			w = sidebarWidth
		}
		a.sideW = ui.NewSignal(px(t, float32(w)))
		a.sideWScale = scale
	}
	return a.sideW
}

// railMode reports whether the sidebar shows icons only: the user's
// choice (Settings → Appearance, the sidebar's button), else automatic,
// while the window is narrower than autoRailWidth. It is the only place
// that decides.
func (a *app) railMode() bool {
	if a.rev != nil {
		a.rev.Get()
	}
	ap := a.prefs.Appearance
	if ap.Rail || ap.RailChosen {
		return ap.Rail
	}
	if c := a.mainCtx.Load(); c != nil {
		a.narrowWindow = c.Size().Get().Width < px(c.Theme(), autoRailWidth)
	}
	return a.narrowWindow
}

// setRail is the user's choice of the sidebar's layout: it stays,
// whatever the window's width.
func (a *app) setRail(on bool) {
	a.updateSettings(func(s *settings.Settings) { s.Appearance.Rail, s.Appearance.RailChosen = on, true })
	a.bump()
}

// sectionOpen is the open state of a sidebar section, kept in the
// settings when the user closes it.
func (a *app) sectionOpen(id string) *ui.Signal[bool] {
	if a.navOpen == nil {
		a.navOpen = map[string]*ui.Signal[bool]{}
	}
	p, ok := a.navOpen[id]
	if !ok {
		open := !slices.Contains(a.prefs.Appearance.ClosedSections, id)
		p = ui.NewSignal(open)
		a.navOpen[id] = p
		ui.Watch(func() bool { return p.Get() }, func(bool, bool) {
			a.saveClosedSections()
		})
	}
	return p
}

// saveClosedSections saves the sections the user closed or opened.
func (a *app) saveClosedSections() {
	var closed []string
	for _, g := range navGroups {
		if p, ok := a.navOpen[g.id]; ok && !p.Peek() {
			closed = append(closed, g.id)
		}
	}
	if slices.Equal(closed, a.prefs.Appearance.ClosedSections) {
		return
	}
	a.updateSettings(func(s *settings.Settings) { s.Appearance.ClosedSections = closed })
}

// sidebarFrame lays out the sidebar and the page: the rail, or the full
// sidebar beside a divider that resizes it.
func (a *app) sidebarFrame(page func()) {
	c := ui.Current()
	t := viewTheme()
	sideW := a.ensureSideW(t)
	scale := px(t, 1)

	ui.Watch(func() float32 {
		if a.railMode() {
			return max(0, c.TitleBar().Get().Left-px(t, railWidth)-px(t, sp6)+px(t, sp3))
		}
		return -1
	}, func(inset, _ float32) {
		if inset >= 0 {
			headerInset.Set(inset)
		} else {
			headerInset.Set(0)
			a.noticesOpen.Set(false)
		}
	})

	ui.Show(
		a.railMode,
		func() {
			ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
				ui.Column().Style(style.Width(px(t, railWidth)), style.NoShrink(true), style.Background(uiTok.Sidebar)).Children(func() { a.navRail() })
				ui.Box().Style(style.Width(1), style.Background(uiTok.Line))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Background(uiTok.Bg)).Children(page)
			})
		},
		func() {
			lo, hi := px(t, settings.MinSidebarWidth), px(t, settings.MaxSidebarWidth)
			split := ui.Split(sideW, func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(uiTok.Sidebar)).Children(func() { a.sidebar() })
			}, func() {
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Background(uiTok.Bg)).Children(page)
			}).Limits(ui.SplitLimits{FirstMin: lo, FirstMax: hi}).Key("sidebar-split").Style(style.Grow(1), style.MinHeight(0))
			split.OnChange(func() {
				w := sideW.Peek()
				clamped := min(max(w, lo), hi)
				if clamped != w {
					sideW.Set(clamped)
				}
				if a.sideWStop != nil {
					a.sideWStop()
				}
				a.sideWStop = c.After(500*time.Millisecond, func() {
					a.sideWStop = nil
					saved := float64(sideW.Peek() / scale)
					if saved != a.prefs.Appearance.SidebarWidth {
						a.updateSettings(func(s *settings.Settings) { s.Appearance.SidebarWidth = saved })
					}
				})
			})
		},
	)
}

// navRail is the sidebar as a column of icons; their titles show as
// tooltips, a badge as a dot.
func (a *app) navRail() {
	c := ui.Current()
	t := viewTheme()
	ui.Show(
		func() bool { return c.TitleBar().Get().Left > 0 },
		func() {
			// The traffic lights sit at the top of the rail: the button goes
			// under them, in a row of its own.
			ui.Box().Style(style.Height(titleBarHeight), style.NoShrink(true)).DragWindow()
			ui.Row().Style(style.NoShrink(true), style.Justify(style.Center)).Children(func() {
				iconButton(icons.SidebarMinimalistic, i18n.T("Show the sidebar")).Key("rail-expand").OnClick(func() {
					a.setRail(false)
				})
			})
		},
		func() {
			ui.Row().Style(style.Height(titleBarHeight), style.NoShrink(true), style.Align(style.End), style.Justify(style.Center), style.Padding(0, 0, px(t, sp1), 0)).DragWindow().Children(func() {
				iconButton(icons.SidebarMinimalistic, i18n.T("Show the sidebar")).Key("rail-expand").OnClick(func() {
					a.setRail(false)
				})
			})
		},
	)
	// Spaced to hold every icon in the smallest window (680×440); a
	// shorter one scrolls the list, with a fade at its foot as the
	// sidebar's.
	ui.Column().Style(style.Align(style.Center), style.Padding(px(t, 2), 0), style.NoShrink(true)).Children(func() {
		a.railButton("rail-search", icons.Magnifer, i18n.T("Command palette"), func() string { return i18n.T("Command palette") + " (⌘K)" }, func() bool { return false }, func() string { return "" }, a.openPalette)
	})
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Align(style.Center), style.Padding(px(t, 2), 0)).Children(func() {
				for gi, g := range navGroups {
					if gi > 0 {
						ui.Box().Style(style.Height(1), style.Width(px(t, 20)), style.Background(uiTok.Line), style.Margin(px(t, 3), 0))
					}
					for _, p := range g.pages {
						a.railItem(p.path, p.icon, pageTitle(p.path))
					}
				}
			})
		})
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Left(0),
			style.Right(0),
			style.Bottom(0),
			style.Height(px(t, 16)),
			style.Dynamic(func() style.Attr {
				sb := tok(c.Theme()).Sidebar
				return ui.GradientFill(ui.LinearGradient{From: sb.Alpha(0), To: sb, Angle: 180})
			}),
		).PassThrough(true)
	})
	// Settings, with a dot while there are notifications: then it opens
	// them, with Settings under them (shell_notices.go).
	ui.Column().Style(style.Align(style.Center), style.Gap(px(t, 2)), style.NoShrink(true), style.Padding(px(t, 4), 0, px(t, 6), 0)).Children(func() {
		a.updateRailButton() // updates_view.go
		b := a.railButton(
			"rail/settings",
			icons.Settings,
			i18n.T("Settings"),
			func() string {
				a.rev.Get()
				tip := i18n.T("Settings") + " (⌘,)"
				if n := len(a.notices); n > 0 {
					return i18n.N(n, "%d notification", "%d notifications", n) + " · " + tip
				}
				return tip
			},
			func() bool { return a.settingsOpen.Get() || a.noticesOpen.Get() },
			func() string {
				a.rev.Get()
				if len(a.notices) > 0 {
					return "notices"
				}
				return ""
			},
			func() {
				if len(a.notices) > 0 {
					a.noticesOpen.Set(!a.noticesOpen.Peek())
					return
				}
				a.navigate("/settings")
			},
		)
		ui.Popover(b, a.noticesOpen, func(ui.Element) { a.noticePopover() })
	})
}

// railItem is a page's icon in the rail.
func (a *app) railItem(path string, ic icons.Icon, title string) {
	tip := title
	if k := pageKeys(path); k != "" {
		tip += " (" + k + ")"
	}
	a.railButton(
		"rail"+path,
		ic,
		title,
		func() string { return tip },
		func() bool { return !a.settingsOpen.Get() && section(a.router.Path()) == path },
		func() string { a.rev.Get(); return a.navBadge(path) },
		func() { a.navigate(path) },
	)
}

// railButton is a button of the rail: Bold on the pressed face while
// selected, a dot for a badge.
func (a *app) railButton(key string, ic icons.Icon, label string, tip func() string, selected func() bool, badge func() string, click func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.ButtonBase().Key(key).Style(
		style.Width(px(t, 36)),
		style.Height(px(t, 30)),
		style.Radius(px(t, radiusControl)),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Hover(style.Background(uiTok.Hover)),
		style.Dynamic(func() style.Attr {
			if selected() {
				return style.Of(style.Background(uiTok.Pressed), style.Hover(style.Background(uiTok.Pressed))) // chosen first, hovered or not
			}
			return style.Attr{}
		}),
	).Tooltip(tip).Label(label)
	b.Children(func() {
		ui.Dynamic(func() {
			sel := selected()
			col := uiTok.Text2
			if sel {
				col = uiTok.Text
			}
			ui.Icon(ic.Get(sel)).Style(style.Width(px(t, 18)), style.Height(px(t, 18)), style.TextColor(col))
		})
		ui.Show(
			func() bool { return badge() != "" },
			func() {
				ui.Box().Style(
					style.Position(style.Absolute),
					style.Top(px(t, 4)),
					style.Right(px(t, 5)),
					style.Width(px(t, 7)),
					style.Height(px(t, 7)),
					style.Radius(px(t, 4)),
					style.Background(func() style.Color {
						if badge() == "notices" {
							return uiTok.Record // notifications: a red dot
						}
						return uiTok.Accent
					}),
				)
			},
		)
	})
	b.OnClick(click)
	return b
}

func (a *app) sidebar() {
	c := ui.Current()
	t := viewTheme()
	ui.Row().Style(style.Height(titleBarHeight), style.NoShrink(true), style.Align(style.Center), style.Justify(style.End), style.Padding(0, px(t, sp2), 0, 0)).DragWindow().Children(func() {
		iconButton(icons.SidebarMinimalistic, i18n.T("Show icons only")).Key("sidebar-collapse").OnClick(func() {
			a.setRail(true)
		})
	})
	a.sidebarSearch()
	// The list scrolls: a fade at its foot says there is more below.
	ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
		ui.Sidebar(a.nav, func() {
			for _, g := range navGroups {
				items := func() {
					for _, p := range g.pages {
						path, ic := p.path, p.icon
						// Built again as it is chosen or left: its icon
						// (Bold when chosen) is the item's own.
						ui.DynamicOn(func() bool { return a.nav.Get() == path }, func(sel bool) { a.navItem(path, ic, sel) })
					}
				}
				if g.id == "" {
					items()
					continue
				}
				// MyGo 1.0 pads a section after the first by 12 above:
				// 0.10's had none.
				ui.SidebarSection(groupTitle(g.id), a.sectionOpen(g.id), items).Key("nav-"+g.id).Style(style.Padding(0), style.Margin(px(t, 2), 0, 0, 0))
			}
		}).Style(style.Grow(1), style.MinHeight(0), style.Background(style.Transparent), style.Padding(0, px(t, 10), px(t, sp2), px(t, 10))).Label(i18n.T("Sections")).OnChange(func() {
			a.navigate(a.nav.Peek())
		})
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Left(0),
			style.Right(0),
			style.Bottom(0),
			style.Height(px(t, 20)),
			style.Dynamic(func() style.Attr {
				sb := tok(c.Theme()).Sidebar
				return ui.GradientFill(ui.LinearGradient{From: sb.Alpha(0), To: sb, Angle: 180})
			}),
		).PassThrough(true)
	})
	// The notifications, over Settings (shell_notices.go).
	ui.Show(
		func() bool { a.rev.Get(); return len(a.notices) > 0 },
		func() {
			ui.Column().Style(style.NoShrink(true), style.Padding(px(t, sp1), px(t, 10), px(t, sp2), px(t, 10))).Children(func() {
				a.noticeStack()
			})
		},
	)
	ui.Column().Style(style.NoShrink(true), style.BorderColor(uiTok.Line), style.BorderWidth(1, 0, 0, 0), style.Padding(px(t, 6), px(t, 10), px(t, 8), px(t, 10))).Children(func() {
		a.updateEntry() // updates_view.go: an update to install, its download, the restart
		b := ghostBase().Key("nav/settings").Style(style.Padding(px(t, 6), px(t, sp2)), style.Gap(px(t, sp2)), style.Justify(style.Start)).Label(i18n.T("Settings")).Tooltip(i18n.T("Settings") + " (⌘,)")
		b.Children(func() {
			ui.Dynamic(func() {
				ui.Icon(icons.Settings.Get(a.settingsOpen.Get())).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(uiTok.Text2))
			})
			ui.Text(i18n.T("Settings")).Style(style.TextColor(uiTok.G[8]), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
			if a.version != "" {
				ui.Text("v"+a.version).Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3), style.SingleLine(true), style.NoShrink(true))
			}
		})
		b.OnClick(func() {
			a.navigate("/settings")
		})
	})
}

// navItem is a page's item in the sidebar. MyGo draws an item's icon in
// the accent, and the chosen one's in the accent's text colour while the
// sidebar has the focus, with an accent ground under the pointer; the
// sidebar's are in the secondary grey, the chosen page's in the text
// colour on the pressed grey, focused or not, hovered or not (as 0.10's
// local theme had them).
func (a *app) navItem(path string, ic icons.Icon, sel bool) {
	t := viewTheme()
	attrs := []style.Attr{style.Padding(px(t, 4), px(t, sp2))}
	icon := uiTok.Text2
	if sel {
		icon = uiTok.Text
		attrs = append(attrs,
			style.Background(uiTok.Pressed), style.FontWeight(600), style.TextColor(uiTok.Text),
			style.Hover(style.Background(uiTok.Pressed)), style.Pressed(style.Background(uiTok.Pressed)))
	} else {
		attrs = append(attrs, style.TextColor(uiTok.G[8]),
			style.Hover(style.Background(uiTok.G[2])), style.Pressed(style.Background(uiTok.G[3])))
	}
	item := ui.SidebarItem(path, ic.Get(sel), pageTitle(path)).IconColor(icon).Style(attrs...)
	ui.Show(
		func() bool { a.rev.Get(); return a.navBadge(path) != "" },
		func() {
			item.Children(func() {
				ui.Badge(func() string { a.rev.Get(); return a.navBadge(path) })
			})
		},
	)
}

// sidebarSearch is the sidebar's search field: it opens the palette.
func (a *app) sidebarSearch() {

	t := viewTheme()
	ui.Column().Style(style.NoShrink(true), style.Padding(0, px(t, 10), px(t, sp2), px(t, 10))).Children(func() {
		b := ui.ButtonBase().Key("nav-search").Style(
			style.Padding(px(t, 6), px(t, sp2)),
			style.Gap(px(t, sp2)),
			style.Radius(px(t, radiusControl)),
			style.Background(uiTok.Bg),
			style.BorderWidth(1),
			style.BorderColor(uiTok.Line),
			style.Hover(style.BorderColor(uiTok.G[4])),
			style.Justify(style.Start),
		).Label(i18n.T("Command palette")).Tooltip(i18n.T("Command palette") + " (⌘K)")
		b.Children(func() {
			ui.Icon(icons.Magnifer.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(uiTok.Text3))
			ui.Text(i18n.T("Search")).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
			ui.Text("⌘K").Style(style.FontSize(px(t, fsMicro)), style.TextColor(uiTok.Text3))
		})
		b.OnClick(func() {
			a.openPalette()
		})
	})
}
