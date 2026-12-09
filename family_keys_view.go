package main

// The service dialog's parts about the ActNow family's keys
// (family_keys.go; spec §8.3): the family's key offered in place of the
// key field, the checkbox that shares a key, and what the dialog says of
// a key other apps use.

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/providers"
	"github.com/hehehai/Auralink/internal/uitext"
)

// sharedKeyOffer is "Use the DeepSeek key from AudioSmith (sk-…a1b2)"
// with Use this key and Enter another key, in place of the key field: the
// key is read only when the user clicks.
func (a *app) sharedKeyOffer(name string) {
	d := &a.provDlg
	f := &d.fam
	e := f.offer
	if e == nil {
		return
	}
	from := strings.Join(a.appNames([]string{e.AddedBy}), ", ")
	text := i18n.T("Use the %s key from %s (%s)", name, from, e.Hint)
	fieldInfo(uitext.KeyLabel(d.kind, d.id), "", func() {
		banner(icons.KeyMinimalisticSquare, uiTok.Text2, text, func() {
			ui.Button(i18n.T("Use this key")).Key("prov-shared-use").Style(s.NoShrink(true)).OnClick(func() {
				a.useSharedKey()
			})
			ghostButton(i18n.T("Enter another key")).Key("prov-shared-other").Style(s.NoShrink(true)).OnClick(func() {
				f.other = true
				a.bump()
			})
		}).Key("prov-shared-offer").Style(s.NoShrink(true))
	})
}

// sharedKeyNotes go under the key field: a key other apps have that
// differs from this one (with Use this key), the checkbox that shares the
// key with them, what replacing or removing a key they use does.
func (a *app) sharedKeyNotes(name, acc string, keySig *ui.Signal[string]) {
	c := ui.Current()
	t := c.Theme()
	d := &a.provDlg
	f := &d.fam
	shareSig := bindSignal(a.rev, &f.share)

	ui.Dynamic(func() {
		a.rev.Get()
		typed := strings.TrimSpace(keySig.Get()) != ""
		mask := a.dialogMask(acc)
		if f.vendor == "" || a.famCreds.Load() == nil {
			return
		}
		if e := f.offer; e != nil && f.differs && f.ref == "" && !typed {
			from := strings.Join(a.appNames([]string{e.AddedBy}), ", ")
			ui.Row().Key("prov-shared-differs").Style(s.Wrap(true), s.GapX(px(t, sp2)), s.GapY(px(t, 2)), s.Align(s.Center)).Children(func() {
				caption(i18n.T("%s has a different %s key (%s).", from, name, e.Hint))
				ui.Link(i18n.T("Use this key"), "").Key("prov-shared-differs-use").Style(s.FontSize(px(t, fsCaption))).OnClick(func() {
					a.useSharedKey()
				})
			})
		}
		if f.askRemove {
			users := strings.Join(f.users, ", ")
			notice("prov-shared-remove", noticeWarn, i18n.T("%s also uses this key.", users), "", func() {
				ui.Button(i18n.T("Stop using it here")).Key("prov-shared-stop").Style(s.NoShrink(true)).OnClick(func() {
					a.saveProviderDialog(false)
				})
				ui.Button(i18n.T("Delete for all apps")).Key("prov-shared-delete").Style(s.NoShrink(true)).OnClick(func() {
					a.saveProviderDialog(true)
				})
			}, func() {
				f.askRemove, d.removeKey = false, false
				a.bump()
			})
			return
		}
		// The checkbox only when another ActNow app is installed (user
		// 10-17); alone, the key is shared or not as the checkbox's default
		// says (spec §8.3), unseen.
		if a.famReadOnly || d.removeKey || (!typed && mask == "") || !a.familyOthers() {
			return
		}
		ui.Row().Key("prov-share").Style(s.Gap(px(t, 6)), s.Align(s.Center)).Children(func() {
			ui.Checkbox(shareSig, i18n.T("Let other ActNow apps on this Mac use this key")).Key("prov-share-box").Style(s.Shrink(1))
			infoTip(i18n.T("Shared with other ActNow apps.")).Style(s.NoShrink(true))
		})
		if typed && shareSig.Get() && f.ref != "" && len(f.users) > 0 {
			caption(i18n.T("Shared across ActNow: the other apps get the new key too."))
		}
	})
}

// askRemoveShared asks, before a save that removes a family key other
// apps use, whether to stop using it here or delete it for all apps; it
// reports whether the save waits for the answer.
func (a *app) askRemoveShared(remove bool) bool {
	d := &a.provDlg
	f := &d.fam
	saved, _ := providers.Setup(a.prefs, d.kind, d.id)
	if !remove || f.askRemove || len(f.users) == 0 || saved.CredentialRef == "" {
		return false
	}
	f.askRemove = true
	a.bump()
	return true
}

// sharedKeyError is the dialog's error when the family's key cannot be
// read.
func sharedKeyError() string {
	return i18n.T("Could not read the shared key: enter the key instead.")
}
