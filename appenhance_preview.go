package main

// App enhancement's preview (appenhance_page.go): which group the app in
// front (or the address) would use, and where a history entry's group came
// from.

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/appctx"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/uitext"
)

func (a *app) aePreviewCard() {

	t := viewTheme()
	ui.Dynamic(func() {
		a.rev.Get()
		a.initAE().selSig.Get()
		app := a.previewApp()
		pv := a.aePrev
		browser := appctx.IsBrowser(app.BundleID, a.prefs.AppEnhancement.Browsers)
		fillCard().Key("ae-preview").Style(s.Padding(px(t, sp3), px(t, sp4)), s.Gap(px(t, sp2))).Children(func() {
			ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
				if app.BundleID == "" {
					ui.Icon(icons.WindowFrame.Linear).Style(s.Width(px(t, 16)), s.Height(px(t, 16)), s.TextColor(uiTok.Text2), s.NoShrink(true))
				} else {
					a.appIcon(proto.AppRef{BundleID: app.BundleID}, 20, true)
				}
				name := app.Name
				if name == "" {
					name = app.BundleID
				}
				if name == "" {
					ui.Text(i18n.T("Switch to another app to see which group it falls in.")).Style(s.TextColor(uiTok.Text2), s.Grow(1), s.MinWidth(0))
				} else {
					ui.Text(i18n.T("In front: %s", name)).Style(s.FontWeight(600), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
					if browser {
						tagChip(i18n.T("Browser"))
					}
					ui.Spacer()
				}
				iconButton(icons.Refresh, i18n.T("Read again")).Key("ae-preview-refresh").Disabled(app.BundleID == "").OnClick(func() {
					a.refreshPreview(true)
				})
			})
			if app.BundleID == "" {
				return
			}
			if browser {
				addr := ""
				switch {
				case pv.app != app || pv.reading:
					addr = i18n.T("Reading the address…")
				case pv.url != "":
					if ad, ok := appctx.ParseAddress(pv.url); ok {
						addr = ad.String()
					} else {
						addr = pv.url
					}
				case !a.helperReady():
					addr = i18n.T("The helper is not running: the address cannot be read.")
				default:
					addr = i18n.T("No address: %s does not show it to Accessibility now. It is read again when you press a shortcut there; if it never shows, this browser can only match as an app.", app.Name)
				}
				truncText(addr).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2))
			}
			m := a.previewMatch()
			ui.Row().Style(s.Gap(px(t, sp2)), s.Align(s.Center)).Children(func() {
				if m.Matched() {
					ui.Icon(icons.Target.Linear).Style(s.Width(px(t, 14)), s.Height(px(t, 14)), s.TextColor(uiTok.Accent), s.NoShrink(true))
					ui.Text(i18n.T("Matches %s, %s", m.GroupName(), uitext.SourceText(m.Source, m.Pattern))).Style(s.FontSize(px(t, fsCaption)), s.Grow(1), s.MinWidth(0))
				} else {
					ui.Text(i18n.T("No group matches: only the features' own rules apply.")).Style(s.FontSize(px(t, fsCaption)), s.TextColor(uiTok.Text2), s.Grow(1), s.MinWidth(0))
				}
			})
			g, i := a.aeGroup()
			if i < 0 {
				return
			}
			addApp := !g.HasApp(app.BundleID)
			ad, okAddr := appctx.ParseAddress(pv.url)
			addSite := okAddr && browser && pv.app == app && !slices.ContainsFunc(g.URLs, func(u string) bool { return appctx.MatchPattern(u, ad) })
			if !addApp && !addSite {
				return
			}
			ui.Row().Style(s.Gap(px(t, sp1)), s.Align(s.Center), s.Wrap(true), s.Margin(0, 0, 0, -px(t, 4))).Children(func() {
				if addApp {
					quietButton(icons.Add, i18n.T("Add %s to %s", app.Name, g.Name)).Key("ae-preview-add-app").OnClick(func() {
						a.updateGroup(g.ID, func(g *appctx.Group) {
							g.Apps = append(g.Apps, appctx.App{BundleID: app.BundleID, Name: app.Name})
						})
					})
				}
				if addSite {
					quietButton(icons.Add, i18n.T("Add %s to %s", ad.Host, g.Name)).Key("ae-preview-add-site").OnClick(func() {
						host := ad.Host
						a.updateGroup(g.ID, func(g *appctx.Group) { g.URLs = append(g.URLs, host) })
					})
				}
			})
		})
	})
}
