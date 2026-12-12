package main

// The Model services page's dialog (providers_page.go): a service's key,
// address and model, with a connection test before saving.

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/actnow"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/netx"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/Auralink/internal/uitext"
)

// ---- The dialog ----

func (a *app) openProviderDialog(kind providers.Kind, id string) {
	pr, _ := providers.LookupPreset(kind, id)
	p, exists := providers.Setup(a.prefs, kind, id)
	d := providerDialog{open: true, kind: kind, id: id, exists: exists, enabled: !exists || p.Enabled,
		name: p.Name, endpoint: p.Endpoint, appID: p.AppID, prompt: p.Prompt}
	model := p.Model
	if model == "" {
		model = pr.Model
	}
	d.model = model
	if model != "" && !slices.Contains(pr.Models, model) {
		d.model, d.customModel = i18n.T("Other model…"), model
	}
	if model == "" {
		d.model = i18n.T("Other model…")
	}
	d.fam.ref, d.fam.share = p.CredentialRef, p.CredentialRef != ""
	a.provDlg = d
	acc := providers.Account(kind, id)
	if _, read := a.keyMasks[acc]; !read {
		a.loadKeyMasks([]string{acc})
	}
	a.loadDialogFamily() // family_keys.go: the ActNow family's key of its vendor
	a.bump()
}

// dialogSetup is the setup the dialog's form describes.
func (d *providerDialog) setup() settings.Provider {
	pr, _ := providers.LookupPreset(d.kind, d.id)
	p := settings.Provider{ID: d.id, Enabled: d.enabled, Endpoint: strings.TrimSpace(d.endpoint), AppID: strings.TrimSpace(d.appID), Prompt: strings.TrimSpace(d.prompt)}
	if pr.Custom {
		p.Name = strings.TrimSpace(d.name)
	}
	model := d.model
	if model == i18n.T("Other model…") {
		model = strings.TrimSpace(d.customModel)
	}
	if model != pr.Model {
		p.Model = model
	}
	return p
}

func (a *app) providerDialogView() {
	c := ui.Current()
	t := c.Theme()
	openSig := ui.NewSignal(a.provDlg.open)
	ui.Watch(a.rev.Get, func(_, _ int) {
		openSig.Set(a.provDlg.open)
		if !a.provDlg.open && a.provDlg.fam.joined {
			f := a.provDlg.fam
			a.provDlg.fam = dialogFamily{}
			a.dialogClosed(f)
		}
	})
	ui.Watch(func() bool { return openSig.Get() }, func(on, _ bool) {
		if !on && a.provDlg.open {
			a.provDlg.open = false
			if a.provDlg.fam.joined {
				f := a.provDlg.fam
				a.provDlg.fam = dialogFamily{}
				a.dialogClosed(f)
			}
			a.bump()
		}
	})

	// Built again for another service: a dialog opened over another
	// (the setup guide's cards) shows the new one's.
	ui.Show(openSig, func() {
		ui.DynamicOn(func() string {
			a.rev.Get()
			return string(a.provDlg.kind) + "/" + a.provDlg.id
		}, func(string) { a.providerDialogBody(t, openSig) })
	})
}

// providerDialogBody is the open dialog of a.provDlg's service.
func (a *app) providerDialogBody(t *ui.Theme, openSig *ui.Signal[bool]) {
	d := &a.provDlg
	pr, _ := providers.LookupPreset(d.kind, d.id)
	acc := providers.Account(d.kind, d.id)
	name := uitext.PresetName(pr)
	sub := i18n.T("Speech recognition · %s", uitext.ModeLabel(pr))
	if d.kind == providers.LLM {
		sub = i18n.T("Language model · %s", uitext.ModeLabel(pr))
	}
	enabledSig := bindSignal(a.rev, &d.enabled)
	nameSig := bindSignal(a.rev, &d.name)
	appIDSig := bindSignal(a.rev, &d.appID)
	keySig := bindSignal(a.rev, &d.key)
	endpointSig := bindSignal(a.rev, &d.endpoint)
	modelSig := bindSignal(a.rev, &d.model)
	customModelSig := bindSignal(a.rev, &d.customModel)
	promptSig := bindSignal(a.rev, &d.prompt)

	dialogFrame("prov-dialog", openSig, name, sub, 560, func() {
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Wrap(true)).Children(func() {
			what := i18n.T("Your recordings are sent to %s to be recognised.", name)
			switch {
			case d.kind == providers.ASR && pr.Mode == providers.ModeFile && pr.ID != providers.StepFunASR:
				what = i18n.T("Your recordings are sent to the service at the endpoint below to be recognised.")
			case d.kind == providers.LLM && pr.Custom:
				what = i18n.T("Recognised and selected text is sent to the service at the endpoint below.")
			case d.kind == providers.LLM:
				what = i18n.T("Recognised and selected text is sent to %s.", name)
			}
			caption(what).Style(style.Grow(1), style.Basis(px(t, 240)))
			if pr.KeyURL != "" {
				ui.Link(i18n.T("Get a key"), pr.KeyURL).Key("prov-keyurl").Style(style.FontSize(px(t, fsCaption)))
			}
		})
		settingRow("prov-enabled", i18n.T("Use this service"), i18n.T("Off, the features skip it but keep its setup and key."), func() {
			ui.Switch(enabledSig, "").Key("prov-enabled-switch").Label(i18n.T("Use this service"))
		})
		if pr.Custom {
			fieldInfo(i18n.T("Name"), "", func() {
				ui.TextInput(nameSig).Placeholder(name).Key("prov-name").Label(i18n.T("Name"))
			})
		}
		if pr.AppID {
			fieldInfo(i18n.T("App ID"), i18n.T("From the app in the Volcengine speech console, with its Access Token below. A key of the newer console needs no App ID."), func() {
				ui.TextInput(appIDSig).Placeholder(i18n.T("Optional")).Key("prov-appid").Label(i18n.T("App ID"))
			})
		}
		ui.Show(
			func() bool { a.rev.Get(); return a.offerShown() },
			func() { a.sharedKeyOffer(name) },
			func() {
				ui.Show(
					func() bool {
						a.rev.Get()
						info := a.keyInfos[acc]
						return info.state == actnow.KeyFailed && keySig.Get() == ""
					},
					func() {
						info := a.keyInfos[acc]
						notice("prov-key-err", noticeWarn, i18n.T("Could not read the key from the Keychain. Check that Auralink may use the login Keychain, then open this again."), info.errText(), nil, nil)
					},
				)
				ui.Show(
					func() bool {
						a.rev.Get()
						info := a.keyInfos[acc]
						return info.state == actnow.KeyGone && keySig.Get() == ""
					},
					func() {
						caption(i18n.T("The ActNow family's key this service used is no longer in the Keychain: enter the key again."))
					},
				)
				a.keyField(acc, keySig)
				a.sharedKeyNotes(name, acc, keySig) // family_keys_view.go
			},
		)
		epInfo := i18n.T("Leave empty for the service's own. https:// (wss:// for streaming); http:// only to this Mac or a private network (LAN, Tailscale).")
		if d.kind == providers.ASR && pr.Mode == providers.ModeFile && pr.ID != providers.StepFunASR {
			epInfo = i18n.T("Any OpenAI-compatible transcription address (Groq, SiliconFlow…), or its API root ending in /v1. https://; http:// only to this Mac or a private network (LAN, Tailscale).")
		}
		fieldInfo(i18n.T("Endpoint"), epInfo, func() {
			ph := pr.Endpoint
			if ph == "" {
				ph = "https://…/v1"
			}
			ui.TextInput(endpointSig).Placeholder(ph).Key("prov-endpoint").Label(i18n.T("Endpoint"))
			ui.Show(
				func() bool { return netx.PlainOverNetwork(endpointSig.Get()) },
				func() { caption(i18n.T("Not encrypted: your key and text cross the network in plain text.")) },
			)
		})
		fieldInfo(i18n.T("Model"), "", func() {
			opts := append(slices.Clone(pr.Models), i18n.T("Other model…"))
			if !slices.Contains(opts, d.model) {
				opts = append([]string{d.model}, opts...)
			}
			ui.Select(modelSig, opts).Key("prov-model").Label(i18n.T("Model")).Style(style.Width(px(t, 320)))
			ui.Show(
				func() bool { return modelSig.Get() == i18n.T("Other model…") },
				func() {
					ui.TextInput(customModelSig).Placeholder(i18n.T("Model id")).Key("prov-model-custom").Label(i18n.T("Model id"))
				},
			)
		})
		if pr.Prompt {
			fieldInfo(i18n.T("Recognition prompt"), i18n.T("Words about what you say (topics, names, how to spell them) that help recognition. Your dictionary's terms are added to it."), func() {
				ui.TextArea(promptSig).Placeholder(i18n.T("Optional")).Key("prov-prompt").Label(i18n.T("Recognition prompt")).Style(style.MinHeight(px(t, 64)))
			})
		}
		ui.Dynamic(func() {
			a.rev.Get()
			if d.err != "" {
				var report func()
				if d.errKeychain {
					report = func() {
						a.reportLink(failure{key: string(d.kind) + "/" + d.id, title: i18n.T("Could not save the key in the Keychain."), code: codeKey,
							kind: kindKeySave, where: "Model services › Service › Save", message: d.errMore})
					}
				}
				notice("prov-dlg-err", noticeError, d.err, d.errMore, report, func() {
					d.err, d.errMore, d.errKeychain = "", "", false
					a.bump()
				})
			}
		})
	}, func() {
		ui.Button(i18n.T("Test connection")).Key("prov-dlg-test").Disabled(func() bool {
			a.rev.Get()
			return d.test.running || d.saving
		}).Style(style.NoShrink(true)).OnClick(func() {
			a.testDialog()
		})
		// The test's state, beside its button; a long reason is cut, its
		// ⓘ tells the whole of it.
		ui.Row().Key("prov-dlg-status").Style(style.Gap(px(t, sp1)), style.Align(style.Center), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0)).Children(func() {
			ui.Dynamic(func() {
				a.rev.Get()
				testStatus(d.test, true)
			})
		})
		ghostButton(i18n.T("Cancel")).Key("prov-dlg-cancel").Style(style.NoShrink(true)).OnClick(func() {
			openSig.Set(false)
		})
		primaryButton(i18n.T("Save")).Key("prov-dlg-save").Disabled(func() bool {
			a.rev.Get()
			return d.saving
		}).Style(style.NoShrink(true)).OnClick(func() {
			a.saveProviderDialog(false)
		})
	})
}

// testStatus is a connection test's state: a spinner while it runs, a
// green tick and its time once it works, a red mark and a short reason
// when it failed, with the long one and what the service said in a
// tooltip (and an ⓘ, when long is set: the dialog's).
func testStatus(tr providerTest, long bool) {
	c := ui.Current()
	t := c.Theme()
	k := tok(t)
	switch {
	case tr.running:
		ui.Spinner().Style(style.Width(px(t, 14)), style.Height(px(t, 14)), style.NoShrink(true))
		if long {
			caption(i18n.T("Testing…")).Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
		}
	case tr.res.At.IsZero() && tr.res.Err == nil && tr.res.Latency == 0:
	case tr.res.Err == nil:
		text := i18n.T("%d ms", tr.res.Latency.Milliseconds())
		if long {
			text = i18n.T("Connection OK · %d ms", tr.res.Latency.Milliseconds())
		}
		statusMark(icons.CheckCircle, k.Success, text).Style(style.Shrink(1)).Tooltip(text)
	default:
		short := uitext.ProviderErrorShort(tr.res.Err)
		msg, _ := uitext.ProviderErrorText(tr.res.Err)
		tip := msg + "\n\n" + uitext.ProviderErrorDetail(tr.res.Err)
		if !long {
			statusMark(icons.CloseCircle, k.Danger, i18n.T("Failed")).Style(style.NoShrink(true)).Tooltip(short + "\n" + tip)
			return
		}
		statusMark(icons.CloseCircle, k.Danger, short).Style(style.Shrink(1)).Tooltip(tip)
		infoTip(tip).Style(style.NoShrink(true))
	}
}

// dialogKey is the key the dialog's test uses: the one typed, else the
// saved one (read in the background), none when it is to be removed.
func (a *app) dialogKey(acc string) func() (string, error) {
	typed, remove, kr := strings.TrimSpace(a.provDlg.key), a.provDlg.removeKey, a.keySource()
	shared := a.provDlg.fam.secret // the family's key, once the user chose it (family_keys.go)
	return func() (string, error) {
		switch {
		case typed != "":
			return typed, nil
		case remove:
			return "", nil
		case shared != "":
			return shared, nil
		}
		return kr.Get(acc)
	}
}

// testDialog tests what the dialog's form describes, saved or not.
func (a *app) testDialog() {
	d := &a.provDlg
	kind, p := d.kind, d.setup()
	p.Enabled = true
	if err := providers.CheckEndpoint(kind, p); err != nil {
		d.err, d.test = "", providerTest{res: providers.TestResult{Err: err, At: time.Now()}}
		return
	}
	d.err, d.test = "", providerTest{running: true}
	a.step("test_service")
	key, proxy, id, logs := a.dialogKey(providers.Account(kind, p.ID)), a.prefs.Network.Proxy, d.id, a.logs
	a.async(func() {
		k, err := key()
		res := providers.TestResult{Err: err, At: time.Now()}
		if err == nil {
			res = runProviderTest(context.Background(), kind, p, providers.Env{Key: k, Proxy: proxy})
		}
		logTest(logs, kind, p, res, k)
		a.post(func() {
			if a.provDlg.open && a.provDlg.id == id && a.provDlg.kind == kind {
				a.provDlg.test = providerTest{res: res}
			}
			a.provTests[providers.Account(kind, p.ID)] = providerTest{res: res}
		})
	})
}

// saveProviderDialog checks the form, saves the key (when one was typed
// or removed) and then the setup.
// removeAll (when the dialog asked, family_keys_view.go) removes a key the
// ActNow family shares for every app.
func (a *app) saveProviderDialog(removeAll bool) {
	d := &a.provDlg
	kind, p := d.kind, d.setup()
	if err := providers.CheckEndpoint(kind, p); err != nil {
		d.err, d.errMore = uitext.ProviderErrorText(err)
		return
	}
	acc := providers.Account(kind, p.ID)
	key, remove := strings.TrimSpace(d.key), d.removeKey
	if a.askRemoveShared(remove) { // family_keys_view.go: other apps use it
		return
	}
	label := "Auralink " + uitext.ProviderName(kind, p)
	d.saving, d.err, d.errKeychain = true, "", false
	a.step("save_service")
	plan := a.dialogKeyPlan(p, key, remove, removeAll, label) // family_keys_save.go
	op, family, service, ring := keyOp(key, remove), d.fam.vendor != "" && d.fam.share, providers.Name(kind, p), a.logs
	a.async(func() {
		ref, err := plan.run()
		if op != "" {
			sev, line := keyOpLine(acc, service, op, family, err) // diagnostics_keys.go
			appendLine(ring, sev, diagSource, line)
		}
		a.post(func() {
			a.provDlg.saving = false
			if err != nil {
				a.provDlg.err, a.provDlg.errMore = i18n.T("Could not save the key in the Keychain."), err.Error()
				a.provDlg.errKeychain = true
				a.loadKeyMasks([]string{acc}) // what the Keychain holds now
				return
			}
			p.CredentialRef = ref
			delete(a.provTests, acc)
			a.updateSettings(func(s *settings.Settings) { providers.Put(s, kind, p) })
			a.loadKeyMasks([]string{acc}) // read back what was saved (providers_keys.go)
			a.checkServices()
			a.provDlg = providerDialog{}
			a.toast(i18n.T("%s saved", uitext.ProviderName(kind, p)))
		})
	})
}

// dialogMask returns the effective saved key mask for acc in the dialog.
func (a *app) dialogMask(acc string) string {
	mask := a.keyMasks[acc]
	if f := a.provDlg.fam; f.joined && mask == "" && f.offer != nil {
		mask = f.offer.Hint // the family's key, chosen in this dialog (not saved yet)
	}
	return mask
}

// keyField is the dialog's key: a password field over the saved key's
// mask, and Remove.
func (a *app) keyField(acc string, keySig *ui.Signal[string]) {
	c := ui.Current()
	t := c.Theme()
	d := &a.provDlg
	info := i18n.T("Saved in this Mac's Keychain, never in Auralink's settings or logs.")
	fieldInfo(uitext.KeyLabel(d.kind, d.id), info, func() {
		ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center)).Children(func() {
			ph := func() string {
				a.rev.Get()
				mask := a.dialogMask(acc)
				switch {
				case mask != "" && !d.removeKey && d.fam.ref != "" && len(d.fam.users) > 0:
					return i18n.T("Shared across ActNow: %s · paste a new one to replace it", mask)
				case mask != "" && !d.removeKey:
					return i18n.T("Saved: %s · paste a new one to replace it", mask)
				}
				return i18n.T("Paste the key")
			}
			ui.TextInput(keySig).Password(true).Placeholder(ph).Key("prov-key").Label(uitext.KeyLabel(d.kind, d.id)).Style(style.Grow(1), style.MinWidth(0))
			ui.Show(
				func() bool { a.rev.Get(); return a.dialogMask(acc) != "" && !d.removeKey },
				func() {
					ghostButton(i18n.T("Remove")).Key("prov-key-rm").Label(i18n.T("Remove the saved key")).OnClick(func() {
						d.removeKey = true
						keySig.Set("")
						a.bump()
					})
				},
			)
		})
		ui.Show(
			func() bool { a.rev.Get(); return d.removeKey },
			func() { caption(i18n.T("The saved key is removed when you save.")) },
		)
	})
}
