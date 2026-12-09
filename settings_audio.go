package main

// Settings → Audio (/settings/audio, M6): the microphones in the user's
// order of preference (settings.Audio.Devices: the first one connected
// records, else the system's default input), whether the silence of a
// recording is left out before a speech service gets it (Audio.VAD.Off,
// internal/vad) and whether its sound is cleaned up (Audio.Clean.Off,
// internal/dsp), and the sounds a recording makes when it starts and
// stops. The helper lists the inputs
// (capture.devices) when the section opens, when the helper becomes
// ready while it shows, and with Refresh. The system's output is muted
// while recording (Audio.MuteOutput, mute_link.go), unless turned off.

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/helper/proto"
	"github.com/hehehai/Auralink/internal/i18n"
	"github.com/hehehai/Auralink/internal/icons"
	"github.com/hehehai/Auralink/internal/session"
	"github.com/hehehai/Auralink/internal/settings"
	"github.com/hehehai/actnowkit/sounds"
)

// audioState is the audio section's view state, and the player of the
// recording's cues.
type audioState struct {
	audio struct {
		devices []proto.CaptureDevice // as capture.devices last said
		read    bool                  // devices were read at least once
		loading bool
		err     string // why the last read failed ("" for none)
	}
	// playSound plays a cue and returns when it ended (playCueWait, on a
	// goroutine); tests record the cues instead.
	playSound func(sounds.Target)
}

func (a *app) openAudio() {
	a.openSounds() // settings_sounds.go: the family's sounds, the player
	a.playSound = a.playCueWait
}

// audioShown reads the inputs when the section shows; helperChanged
// calls it too, as a helper that just became ready can list them.
func (a *app) audioShown() {
	if a.settingsOpen.Peek() && a.setRouter.Path() == "/audio" {
		a.loadDevices()
	}
}

// loadDevices asks the helper for the audio inputs.
func (a *app) loadDevices() {
	if !a.helperReady() || a.audio.loading {
		return
	}
	a.audio.loading = true
	helperCall(a, proto.MethodCaptureDevices, nil, 5*time.Second, func(r proto.DevicesResult, err error) {
		a.audio.loading = false
		if err != nil {
			a.audio.err = errText(err)
			return
		}
		if demoDevices != nil {
			r.Devices = demoDevices(r.Devices)
		}
		a.audio.devices, a.audio.read, a.audio.err = r.Devices, true, ""
		a.rememberDeviceNames(r.Devices)
	})
}

// rememberDeviceNames keeps the names of the listed devices that are
// connected, to show them while they are not.
func (a *app) rememberDeviceNames(devs []proto.CaptureDevice) {
	names := map[string]string{}
	for _, d := range devs {
		if slices.Contains(a.prefs.Audio.Devices, d.ID) && d.Name != "" && a.prefs.Audio.DeviceNames[d.ID] != d.Name {
			names[d.ID] = d.Name
		}
	}
	if len(names) == 0 {
		return
	}
	a.updateSettings(func(s *settings.Settings) {
		m := maps.Clone(s.Audio.DeviceNames)
		if m == nil {
			m = map[string]string{}
		}
		maps.Copy(m, names)
		s.Audio.DeviceNames = m
	})
}

// deviceInUse is the input a recording would use now: the first of list
// that is connected, else the system's default input ("" when unknown).
func deviceInUse(list []string, devs []proto.CaptureDevice) string {
	for _, id := range list {
		if slices.ContainsFunc(devs, func(d proto.CaptureDevice) bool { return d.ID == id }) {
			return id
		}
	}
	for _, d := range devs {
		if d.Default {
			return d.ID
		}
	}
	return ""
}

// addDevice puts a connected input at the end of the list.
func (a *app) addDevice(d proto.CaptureDevice) {
	a.updateSettings(func(s *settings.Settings) {
		if slices.Contains(s.Audio.Devices, d.ID) {
			return
		}
		s.Audio.Devices = append(slices.Clone(s.Audio.Devices), d.ID)
		m := maps.Clone(s.Audio.DeviceNames)
		if m == nil {
			m = map[string]string{}
		}
		m[d.ID] = d.Name
		s.Audio.DeviceNames = m
	})
}

// moveDevice moves the list's i-th input by delta places.
func (a *app) moveDevice(i, delta int) {
	a.updateSettings(func(s *settings.Settings) {
		list := slices.Clone(s.Audio.Devices)
		j := i + delta
		if i < 0 || j < 0 || i >= len(list) || j >= len(list) {
			return
		}
		list[i], list[j] = list[j], list[i]
		s.Audio.Devices = list
	})
}

// removeDevice takes the list's input id off it.
func (a *app) removeDevice(id string) {
	a.updateSettings(func(s *settings.Settings) {
		s.Audio.Devices = slices.DeleteFunc(slices.Clone(s.Audio.Devices), func(x string) bool { return x == id })
	})
}

// audioSettings is the Audio section of the settings dialog.
func (a *app) audioSettings() {

	t := viewTheme()

	ui.Row().Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Margin(px(t, sp2), 0, 0, 0)).Children(func() {
		sectionTitleText(i18n.T("Microphones"))
		infoTip(i18n.T("Auralink records from the first microphone of the list that is connected. When none of them is, or the list is empty, it records from the system's default input.")).Key("audio-mic-tip")
		ui.Spacer()
		iconButton(icons.Refresh, i18n.T("Refresh the microphones")).Key("audio-refresh").Disabled(func() bool {
			a.rev.Get()
			return !a.helperReady() || a.audio.loading
		}).OnClick(func() {
			a.loadDevices()
		})
	})

	ui.Dynamic(func() {
		a.rev.Get()
		devs := a.audio.devices
		list := a.prefs.Audio.Devices
		inUse := deviceInUse(list, devs)
		byID := func(id string) (proto.CaptureDevice, bool) {
			i := slices.IndexFunc(devs, func(d proto.CaptureDevice) bool { return d.ID == id })
			if i < 0 {
				return proto.CaptureDevice{}, false
			}
			return devs[i], true
		}

		switch {
		case !a.helperReady():
			notice("audio-no-helper", noticeWarn, i18n.T("The helper is not running: the microphones cannot be listed."), "", func() {
				ui.Button(i18n.T("Restart the helper")).Key("audio-restart").OnClick(func() {
					a.restartHelper()
				})
			}, nil)
		case a.audio.err != "":
			notice("audio-err", noticeError, i18n.T("Could not list the microphones: %s", a.audio.err), "", nil, nil)
		}

		// The list, in order.
		card().Key("audio-devs").Style(style.Gap(px(t, sp1)), style.Padding(px(t, sp2))).Children(func() {
			if len(list) == 0 {
				ui.Row().Style(style.Padding(px(t, sp1), px(t, sp2))).Children(func() {
					caption(i18n.T("No microphone chosen: Auralink records from the system's default input."))
				})
			}
			for i, id := range list {
				idx, devID := i, id
				d, present := byID(devID)
				name := d.Name
				if !present {
					name = a.prefs.Audio.DeviceNames[devID]
				}
				if name == "" {
					name = devID
				}
				var notes []string
				switch {
				case !present && a.audio.read:
					notes = append(notes, i18n.T("Not connected"))
				case devID == inUse:
					notes = append(notes, i18n.T("Records now"))
				}
				if d.Default {
					notes = append(notes, i18n.T("System default"))
				}
				ui.Row().Key("audio-dev-"+devID).Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Padding(px(t, sp1), px(t, sp1), px(t, sp1), px(t, sp2))).Children(func() {
					ui.Text(itoa(idx+1)).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text3), style.Width(px(t, 14)), style.NoShrink(true))
					deviceName(name, strings.Join(notes, " · "), devID == inUse, present || !a.audio.read)
					iconButton(icons.AltArrowUp, i18n.T("Move %s up", name)).Key("up").Disabled(idx == 0).OnClick(func() {
						a.moveDevice(idx, -1)
					})
					iconButton(icons.AltArrowDown, i18n.T("Move %s down", name)).Key("down").Disabled(idx == len(list)-1).OnClick(func() {
						a.moveDevice(idx, 1)
					})
					iconButton(icons.Close, i18n.T("Remove %s", name)).Key("rm").OnClick(func() {
						a.removeDevice(devID)
					})
				})
			}
		})

		// The other inputs connected now.
		var others []proto.CaptureDevice
		for _, d := range devs {
			if !slices.Contains(list, d.ID) {
				others = append(others, d)
			}
		}
		if a.audio.read {
			sectionTitle(i18n.T("Other microphones"))
			card().Key("audio-others").Style(style.Gap(px(t, sp1)), style.Padding(px(t, sp2))).Children(func() {
				if len(others) == 0 {
					ui.Row().Style(style.Padding(px(t, sp1), px(t, sp2))).Children(func() {
						caption(i18n.T("No other microphone is connected."))
					})
				}
				for _, d := range others {
					dev := d
					var notes []string
					if dev.ID == inUse {
						notes = append(notes, i18n.T("Records now"))
					}
					if dev.Default {
						notes = append(notes, i18n.T("System default"))
					}
					ui.Row().Key("audio-other-"+dev.ID).Style(style.Gap(px(t, sp2)), style.Align(style.Center), style.Padding(px(t, sp1), px(t, sp1), px(t, sp1), px(t, sp2))).Children(func() {
						deviceName(dev.Name, strings.Join(notes, " · "), dev.ID == inUse, true)
						ghostIconButton(icons.Add, i18n.T("Add")).Key("add").Label(i18n.T("Add %s", dev.Name)).Style(style.NoShrink(true)).OnClick(func() {
							a.addDevice(dev)
						})
					})
				}
			})
		}
	})

	sectionTitle(i18n.T("Recognition"))
	settingRow("audio-silence", i18n.T("Skip silence"), i18n.T("Leaves out the silence before and after you speak and shortens long pauses before the speech service gets the recording, and sends nothing when no one spoke. The history keeps the whole recording."), func() {
		ui.Switch(a.settingsForm.skipSilence, "").Key("audio-silence-switch").Label(i18n.T("Skip silence")).OnChange(func() {
			on := a.settingsForm.skipSilence.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Audio.VAD.Off = !on })
		})
	})
	settingRow("audio-clean", i18n.T("Optimize sound"), i18n.T("Filters out low hum (air conditioning, fans, mains) and evens out the volume before the speech service gets the recording: a quiet voice is raised, a very loud one lowered a little, and nothing clips. The history keeps the original recording."), func() {
		ui.Switch(a.settingsForm.cleanSound, "").Key("audio-clean-switch").Label(i18n.T("Optimize sound")).OnChange(func() {
			on := a.settingsForm.cleanSound.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Audio.Clean.Off = !on })
		})
	})

	sectionTitle(i18n.T("Sounds"))
	a.soundsRow() // settings_sounds.go
	settingRow("audio-mute", i18n.T("Mute system audio while recording"), i18n.T("Mutes every sound of the current output device while you speak, so that videos, music or calls are not recorded: from just after the start sound until the recording stops, then they come back. A device you muted yourself stays muted. Some devices cannot be muted by software. No permission is needed: nothing of the system's sound is recorded."), func() {
		ui.Switch(a.settingsForm.muteOutput, "").Key("audio-mute-switch").Label(i18n.T("Mute system audio while recording")).OnChange(func() {
			on := a.settingsForm.muteOutput.Peek()
			a.updateSettings(func(s *settings.Settings) { s.Audio.MuteOutput = &on })
			a.muteSettingChanged(on) // mute_link.go: off during a recording gives the output back now
		})
	})
}

// deviceName is an input's name and, under it, notes on its state; a
// check marks the one that records now, and a grey name one that is not
// connected.
func deviceName(name, notes string, inUse, present bool) {

	t := viewTheme()
	ic, col := icons.MicrophoneLarge, uiTok.Text3
	if inUse {
		ic, col = icons.CheckCircle, uiTok.Accent
	}
	ui.Icon(ic.Linear).Style(style.Width(px(t, 16)), style.Height(px(t, 16)), style.TextColor(col), style.NoShrink(true))
	ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(px(t, 2))).Children(func() {
		tx := truncText(name)
		if !present {
			tx.Style(style.TextColor(uiTok.Text2))
		}
		if notes != "" {
			ui.Text(notes).Style(style.FontSize(px(t, fsCaption)), style.TextColor(uiTok.Text2), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
		}
	})
}

// cue is a sound of a recording: its start, or its stop.
type cue int

const (
	noCue cue = iota
	startCue
	stopCue
)

// recordingCue is the cue a change of the session makes: one when it
// starts recording, another when the recording stops and the text is on
// its way. A cancelled or failed recording stops silently.
func recordingCue(was, s session.Snapshot) cue {
	switch {
	case s.State == session.Recording && (was.State != session.Recording || was.ID != s.ID):
		return startCue
	case was.State == session.Recording && was.ID == s.ID && s.State != session.Recording &&
		s.State != session.Cancelled && s.State != session.Failed:
		return stopCue
	}
	return noCue
}
