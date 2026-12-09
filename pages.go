package main

// The pages of the sidebar (plan §3.1): Home (home_page.go), History
// (history_page.go), Transcribe, Translate and Rewrite
// (feature_page.go), App enhancement (appenhance_page.go), Model
// services (providers_page.go), Dictionary (dictionary_page.go) and Logs
// (shell_logs.go). Permissions is a section of the settings dialog
// (permissions.go).

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
)

// pages builds the page the router shows.
func (a *app) pages() {
	a.router.View(func(r *ui.Route) {
		for _, p := range pages {
			if r.Match(p.path) {
				r.Title(pageTitle(p.path))
				a.page(p)
				return
			}
		}
		r.Title(i18n.T("Not found"))
		a.notFoundPage(r.Path())
	}).Style(s.Grow(1), s.MinHeight(0))
}

// pageShown runs when the router goes to path: pages that read something
// when they show start it here.
func (a *app) pageShown(path string) {
	switch path {
	case "/home":
		a.hm.tryOn = false // a new visit (homeShowsTry)
		a.loadHome()       // home_page.go
	case "/history":
		a.historyShown() // history_page.go
	case "/app-enhancement":
		a.aeShown() // appenhance_page.go
	case "/dictionary":
		a.dictShown() // dictionary_page.go
	}
}

// page builds one page of the sidebar.
func (a *app) page(p navPage) {
	switch p.path {
	case "/home":
		a.homePage() // home_page.go
		return
	case "/logs":
		a.logsPage()
		return
	case "/providers":
		a.providersPage()
		return
	case "/transcribe":
		a.transcribePage() // feature_page.go
		return
	case "/translate":
		a.translatePage() // feature_page.go
		return
	case "/rewrite":
		a.rewritePage() // feature_page.go
		return
	case "/history":
		a.historyPage() // history_page.go
		return
	case "/app-enhancement":
		a.appEnhancementPage() // appenhance_page.go
		return
	case "/dictionary":
		a.dictionaryPage() // dictionary_page.go
		return
	}
	pageHeader(pageTitle(p.path), nil)
	emptyState(p.icon, pageTitle(p.path), "", nil)
}

func (a *app) notFoundPage(path string) {
	pageHeader(i18n.T("Not found"), nil)
	emptyState(icons.Magnifer, i18n.T("There is no page at %s.", path), "", func() {
		ui.Button(i18n.T("Go to Home")).Key("go-home").OnClick(func() {
			a.navigate("/home")
		})
	})
}
