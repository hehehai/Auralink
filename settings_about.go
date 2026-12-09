package main

// Settings → About (诊断与关于; AudioSmith's, for Auralink): versions
// and the machine, a self-check (library, helper, data folder, network,
// Keychain, permissions), "Copy diagnostics", a diagnostic bundle (a ZIP
// of the logs, the settings and the diagnostics) and Report a bug, which
// opens a prefilled GitHub issue in the browser.

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/helper"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/netx"
	"github.com/hehehai/Auralink/internal/secrets"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// Auralink's addresses (Settings → About): the repository, where bugs are
// reported as issues, and the product's page on the actnow website.
const (
	repoURL      = "https://github.com/hehehai/Auralink"
	issuesURL    = repoURL + "/issues/new"
	noticeURL    = repoURL + "/blob/main/NOTICE"
	licenceURL   = "https://www.gnu.org/licenses/agpl-3.0.html" // the GNU AGPL version 3 (LICENSE)
	websiteURL   = "https://actnow.dev/auralink"
	changelogURL = websiteURL + "/changelog"
)

// copyrightHolder is who holds Auralink's copyright with its contributors
// (NOTICE, README, mygo.json's copyright and the helper's Info.plist name
// them too; CLA.md's Maintainer).
const copyrightHolder = "hehehai"

// legalDocs is the directory that holds LICENSE and NOTICE, with the
// licence texts of LICENSES/: the app's Contents/Resources (mygo.json
// "resources"), the working directory of a development build, or "".
// main sets it before the window opens (no I/O in the build pass).
var legalDocs string

// findLegalDocs returns the first of dirs that holds NOTICE.
func findLegalDocs(dirs ...string) string {
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(d, "NOTICE")); err == nil {
			return d
		}
	}
	return ""
}

// legalDocURL is the file URL of a document the app ships with (LICENSE,
// NOTICE), which opens in TextEdit, or else fallback on the web.
func legalDocURL(name, fallback string) string {
	if legalDocs == "" {
		return fallback
	}
	return (&url.URL{Scheme: "file", Path: filepath.Join(legalDocs, name)}).String()
}

// aboutState is the Diagnostics page's state.
type aboutState struct {
	sys        *sysInfo
	sysLoading bool

	checks       []selfCheck
	selfChecking bool
}

// selfCheck is one check's outcome.
type selfCheck struct {
	id     string
	title  string
	status string // "pass", "warn", "fail"
	detail string
}

// diagnosticsText describes this install, without anything the user
// said or wrote: for bug reports.
func (a *app) diagnosticsText() string {
	var b strings.Builder
	line := func(k, v string) { fmt.Fprintf(&b, "%s: %s\n", k, uitext.OrDash(v)) }
	ver := a.version
	if ver == "" {
		ver = "dev"
	}
	st := a.helperStatus()
	line("Auralink", ver)
	hv := string(st.State)
	if st.Hello != nil {
		hv = st.Hello.Version + " (" + hv + ")"
	}
	if st.Err != "" {
		hv += ": " + st.Err
	}
	line("Helper", hv)
	line("Helper protocol", fmt.Sprint(proto.Version))
	if s := a.sys; s != nil {
		line("System", s.OS)
		line("Chip", s.Chip+" · "+s.Arch+fmt.Sprintf(" · %d cores", s.Cores))
		line("Memory", fmt.Sprintf("%d GB", s.MemoryGB()))
	}
	line("Go", runtime.Version())
	line("MyGo", moduleVersion("github.com/egoist/mygo"))
	line("Data folder", fmt.Sprintf("%s (free %s)", a.dataDir(), uitext.HumanBytes(diskFree(a.dataDir()))))
	line("Language", i18n.Locale())
	for _, c := range a.checks {
		line("Check "+c.id, c.status+" "+c.detail)
	}
	if lines := recentLogLines(a.logs, diagLogMax, diagLogWithin); len(lines) > 0 { // diagnostics.go
		b.WriteString("Recent log lines:\n")
		for _, l := range lines {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

// moduleVersion is a dependency's version from the build: that of the
// module go.mod replaces it with, when it has one (MyGo: ActNow's fork,
// v0.10.0-actnow.N).
func moduleVersion(path string) string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, m := range bi.Deps {
			if m.Path == path {
				if m.Replace != nil && m.Replace.Version != "" {
					return m.Replace.Version
				}
				return m.Version
			}
		}
	}
	return ""
}

// runSelfCheck checks what Auralink needs, in the background.
func (a *app) runSelfCheck() {
	if a.selfChecking {
		return
	}
	a.selfChecking = true
	st, hs, data := a.lib.store, a.helperStatus(), a.dataDir()
	client := netx.NewHTTPClient(a.prefs.Network.Proxy, 10*time.Second)
	a.recheckPermissions()
	perms := a.perms
	a.async(func() {
		var out []selfCheck
		add := func(id, title, status, detail string) {
			out = append(out, selfCheck{id: id, title: title, status: status, detail: detail})
		}
		// The library.
		if s, err := st.Stats(context.Background()); err != nil {
			add("library", i18n.T("Library database"), "fail", err.Error())
		} else {
			add("library", i18n.T("Library database"), "pass", i18n.T("%d history entries, %d terms", s.History, s.Dictionary))
		}
		// The helper.
		switch hs.State {
		case helper.Ready:
			add("helper", i18n.T("Helper"), "pass", i18n.T("Ready (%s)", hs.Hello.Version))
		case helper.Starting:
			add("helper", i18n.T("Helper"), "warn", i18n.T("Starting…"))
		default:
			add("helper", i18n.T("Helper"), "fail", uitext.OrDash(hs.Err))
		}
		// The data folder.
		os.MkdirAll(data, 0o755)
		if tmp, err := os.CreateTemp(data, ".auralink-check-*"); err != nil {
			add("data", i18n.T("Data folder"), "fail", i18n.T("Cannot write in %s: %v", data, err))
		} else {
			tmp.Close()
			os.Remove(tmp.Name())
			if free := diskFree(data); free > 0 && free < 1<<30 {
				add("data", i18n.T("Data folder"), "warn", i18n.T("Only %s free.", uitext.HumanBytes(free)))
			} else {
				add("data", i18n.T("Data folder"), "pass", i18n.T("Writable · %s free", uitext.HumanBytes(free)))
			}
		}
		// The network, through the proxy.
		if r := reach(client, "https://api.deepseek.com"); r.ok {
			add("network", i18n.T("Network"), "pass", i18n.T("%s answers in %d ms", "api.deepseek.com", r.latency.Milliseconds()))
		} else {
			add("network", i18n.T("Network"), "warn", i18n.T("%s does not answer (%s): check the proxy in Settings → Network.", "api.deepseek.com", r.err))
		}
		// The Keychain.
		if runtime.GOOS != "darwin" {
			add("keychain", i18n.T("Keychain"), "warn", i18n.T("Only on macOS"))
		} else if _, err := secrets.Secret("selfcheck", "").Get(); err != nil {
			add("keychain", i18n.T("Keychain"), "fail", err.Error())
		} else {
			add("keychain", i18n.T("Keychain"), "pass", i18n.T("Readable"))
		}
		// Permissions.
		if t, ok := uitext.PermissionText(perms.mic); ok {
			add("microphone", i18n.T("Microphone"), "pass", t)
		} else {
			add("microphone", i18n.T("Microphone"), "warn", t)
		}
		if perms.access {
			add("accessibility", i18n.T("Accessibility"), "pass", i18n.T("Allowed"))
		} else {
			add("accessibility", i18n.T("Accessibility"), "warn", i18n.T("Not allowed: results are copied instead of typed."))
		}
		a.post(func() { a.checks, a.selfChecking = out, false })
	})
}

// writeBundle writes the diagnostic bundle (a ZIP) to path: the
// diagnostics, the settings (they hold no secret: keys are in the
// Keychain) and the log files.
func writeBundle(path, diag string, prefs settings.Settings, logDir string) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	put := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	err = put("diagnostics.txt", []byte(diag))
	if err == nil {
		data, _ := json.MarshalIndent(prefs, "", "  ")
		err = put("settings.json", data)
	}
	if err == nil && logDir != "" {
		ents, _ := os.ReadDir(logDir)
		for _, e := range ents {
			if e.IsDir() || !strings.Contains(e.Name(), ".log") {
				continue
			}
			src, rerr := os.Open(filepath.Join(logDir, e.Name()))
			if rerr != nil {
				continue
			}
			w, cerr := zw.Create("logs/" + e.Name())
			if cerr == nil {
				_, cerr = io.Copy(w, src)
			}
			src.Close()
			if cerr != nil {
				err = cerr
				break
			}
		}
	}
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// bundleDir is where tests save the bundle (no dialog).
var bundleDir string

// saveBundle asks where, then writes the diagnostic bundle.
func (a *app) saveBundle() {
	diag, prefs, logs := a.diagnosticsText(), a.prefs, a.logDir
	name := "Auralink diagnostics " + time.Now().Format("2006-01-02 1504") + ".zip"
	write := func(dst string) {
		a.async(func() {
			err := writeBundle(dst, diag, prefs, logs)
			a.post(func() {
				if err != nil {
					a.toast(i18n.T("Could not save the bundle: %v", err))
					return
				}
				a.toast(i18n.T("Saved %s", filepath.Base(dst)))
			})
		})
	}
	if a.win == nil {
		if bundleDir != "" {
			write(filepath.Join(bundleDir, name))
		}
		return
	}
	go func() {
		dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.win, Title: i18n.T("Save a diagnostic bundle"), DefaultPath: name,
			Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}}})
		if err != nil || dst == "" {
			return
		}
		a.post(func() { write(dst) })
	}()
}

// bugReportURL is a new GitHub issue with the diagnostics filled in.
func (a *app) bugReportURL() string {
	diag := a.diagnosticsText()
	if len(diag) > 5000 {
		diag = diag[:5000]
	}
	body := "### What happened\n\n\n### What you expected\n\n\n### Steps to reproduce\n\n1. \n\n### Diagnostics\n\n```\n" + diag + "```\n"
	q := url.Values{"body": {body}, "labels": {"bug"}}
	return issuesURL + "?" + q.Encode()
}

// aboutSettings is Settings → About.
func (a *app) aboutSettings() {
	c := ui.Current()
	t := viewTheme()
	a.loadSysInfo()
	sectionTitle(i18n.T("About"))
	ui.Dynamic(func() {
		a.rev.Get()
		ver := a.version
		if ver == "" {
			ver = i18n.T("development build")
		}
		hv := "—"
		if st := a.helperStatus(); st.Hello != nil {
			hv = st.Hello.Version
		}
		rows := [][2]string{
			{"Auralink", ver},
			{i18n.T("Helper"), hv},
			{i18n.T("Helper protocol"), fmt.Sprint(proto.Version)},
		}
		if s := a.sys; s != nil {
			rows = append(rows,
				[2]string{i18n.T("System"), uitext.OrDash(s.OS)},
				[2]string{i18n.T("Chip"), uitext.OrDash(s.Chip)},
				[2]string{i18n.T("Memory"), i18n.T("%d GB", s.MemoryGB())},
			)
		}
		ui.Box().Key("about-grid").Style(style.Columns(style.Tracks(style.Fixed(px(t, 150)), style.Fr(1))), style.GapX(px(t, sp3)), style.GapY(px(t, 6))).Children(func() {
			for _, r := range rows {
				ui.Text(r[0]).Style(style.TextColor(style.Palette.TextMuted))
				ui.Text(r[1]).Selectable()
			}
		})
	})
	// The "appropriate legal notices" an interactive program shows under the
	// GNU AGPL (§0, §5 d): the copyright, no warranty, the licence, and the
	// source. The licence and the third-party notices ship in the app, which
	// opens its own copies.
	caption(i18n.T("Copyright © 2026 %s and the Auralink contributors.", copyrightHolder))
	caption(i18n.T("Auralink is free software under the GNU Affero General Public License, version 3, and comes with no warranty. Parts of it come from AudioSmith."))
	ui.Row().Key("about-licence").Style(style.Gap(px(t, sp3)), style.Align(style.Center), style.Wrap(true)).Children(func() {
		ui.Link(i18n.T("Website"), websiteURL).Key("about-website").Style(style.FontSize(px(t, fsCaption)))
		ui.Link(i18n.T("Changelog"), changelogURL).Key("about-changelog").Style(style.FontSize(px(t, fsCaption)))
		ui.Link(i18n.T("Licence"), legalDocURL("LICENSE", licenceURL)).Key("about-licence-agpl").Style(style.FontSize(px(t, fsCaption)))
		ui.Link(i18n.T("Source code"), repoURL).Key("about-licence-source").Style(style.FontSize(px(t, fsCaption)))
		ui.Link(i18n.T("Third-party notices"), legalDocURL("NOTICE", noticeURL)).Key("about-licence-notices").Style(style.FontSize(px(t, fsCaption)))
	})
	ui.Row().Key("about-icons").Style(style.Gap(px(t, 6)), style.Align(style.Center), style.Wrap(true)).Children(func() {
		caption(i18n.T("Icons: Solar by 480 Design, under CC BY 4.0 (@iconify-json/solar %s).", icons.SolarVersion))
		ui.Link(i18n.T("Licence"), "https://creativecommons.org/licenses/by/4.0/").Style(style.FontSize(px(t, fsCaption)))
	})

	a.updateSettingsSection() // updates.go

	sectionTitle(i18n.T("Self-check"))
	settingRow("about-check", i18n.T("Check Auralink"), i18n.T("The library, the helper, the data folder, the network, the Keychain and the permissions."), func() {
		ui.Show(
			func() bool { a.rev.Get(); return a.selfChecking },
			func() { ui.Spinner() },
		)
		ui.Button(i18n.T("Run the check")).Key("about-check").Disabled(func() bool { a.rev.Get(); return a.selfChecking }).OnClick(func() {
			a.runSelfCheck()
		})
	})
	ui.Dynamic(func() {
		a.rev.Get()
		for _, ch := range a.checks {
			ui.Row().Key("check-"+ch.id).Style(style.Gap(px(t, sp2)), style.Align(style.Start)).Children(func() {
				mark, col := icons.CheckCircle, style.Palette.Success
				switch ch.status {
				case "warn":
					mark, col = icons.DangerTriangle, style.Palette.Warning
				case "fail":
					mark, col = icons.CloseCircle, style.Palette.Danger
				}
				ui.Icon(mark.Linear).Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.TextColor(col), style.NoShrink(true), style.Margin(px(t, 2), 0, 0, 0))
				ui.Text(ch.title).Style(style.Width(px(t, 150)))
				ui.Text(ch.detail).Style(style.FontSize(px(t, fsCaption)), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.MinWidth(0))
			})
		}
	})

	sectionTitle(i18n.T("Report a problem"))
	settingRow("about-copy", i18n.T("Copy diagnostics"), i18n.T("Versions, the machine, folders and the self-check: no text, audio or keys."), func() {
		ui.Button(i18n.T("Copy")).Key("about-copy").OnClick(func() {
			c.WriteClipboard(a.diagnosticsText())
			a.toast(i18n.T("Diagnostics copied"))
		})
	})
	settingRow("about-bundle", i18n.T("Save a diagnostic bundle"), i18n.T("A ZIP of the diagnostics, the logs and the settings (keys are never in them), to attach to a report."), func() {
		ui.Button(i18n.T("Save…")).Key("about-bundle").OnClick(func() {
			a.saveBundle()
		})
	})
	settingRow("about-bug", i18n.T("Report a bug"), i18n.T("Opens a new issue on GitHub in your browser, with the diagnostics filled in. Nothing is sent until you submit it."), func() {
		ui.Button(i18n.T("Report…")).Key("about-bug").OnClick(func() {
			u := a.bugReportURL()
			if a.win == nil {
				c.OpenURL(u)
			} else {
				go mygo.Shell.OpenExternal(u)
			}
		})
	})
}
