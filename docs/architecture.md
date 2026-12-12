# Auralink architecture

*State: M6, polish for 0.1: Home, the setup guide, the settings' remaining sections, the menu bar (2026-10-15). Product plan: the project's `plan/auralink-plan.md` (§4 architecture, §5 data, §8 engineering). Behaviour compared with Voxt: [behavior.md](behavior.md). Helper wire format: [helper-protocol.md](helper-protocol.md).*

Auralink is a Go app on MyGo (native UI, no cgo) with one small Swift helper process. It reuses AudioSmith's engineering (AudioSmith @f171c86, Apache-2.0): its window shell, UI kit and tokens, settings, store, i18n, logs and notification code, and its engine supervisor reduced to one helper. What it took and how it changed is in §5.

## 1. Package map

```
github.com/hehehai/Auralink
├── *.go                  package main: the UI (views + view state) and the wiring
├── internal/
│   ├── outmute/          the system's output muted while a session records: when (after the start
│   │                     cue, until the recording stops), a change of device, the user's unmute,
│   │                     a new helper undoing an earlier one's mutes (output.recover); over the
│   │                     helper's output.* (helperio.go)
│   ├── core/             event bus, ULIDs, error sentinels, notifications and log lines        (leaf)
│   ├── settings/         the typed, versioned settings document (v1) + Service                 (leaf)
│   ├── store/            persistence contract: Documents, History, Dictionary
│   │   └── sqlitestore/  SQLite (MyGo plugin): migrations, backup, FTS5 trigram, maintenance
│   ├── helper/           supervisor of auralink-helper: handshake, restarts, stderr to the log, call traces
│   │   ├── proto/        the helper protocol's wire types (leaf); fixtures in helper/Fixtures/
│   │   └── helpertest/   a fake helper for tests (the test binary re-runs itself); cmd/fakehelper
│   ├── i18n/             T / N / X keyed by English source; locales/*.json; dates              (leaf)
│   ├── icons/            Solar icons (names.txt → solar_gen.go)
│   ├── logs/             log ring + rotated files
│   ├── logscrub/         the user's words out of a log line before it leaves the Mac (feedback)  (leaf)
│   ├── notify/           the notification centre (kept in the store's documents)
│   ├── lang/             the language table, 652 languages                                     (leaf)
│   ├── secrets/          API keys in the Keychain, service "Auralink"                          (leaf)
│   ├── netx/             the proxy (settings.Network), the HTTP client every provider uses, plain http only to private addresses (checked at dial time)  (leaf)
│   ├── permission/       Microphone and Accessibility (purego on darwin; Fake for tests)       (leaf)
│   ├── macx/             activating an app again before a paste (purego on darwin); the       (leaf)
│   │                     recording's sounds (afplay), Voxt's presets and how long each is heard
│   ├── asr/              remote speech recognition: FileTranscriber, Streamer/Stream, error kinds,
│   │   │                 endpoint policy, WebSocket dial through the proxy, WAV/PCM helpers
│   │   ├── openai/       OpenAI-compatible /audio/transcriptions (multipart upload)
│   │   ├── doubao/       Volcengine big-model streaming ASR (binary frames, gzip)
│   │   ├── aliyun/       Model Studio: inference (fun-asr, paraformer) and realtime (qwen3-asr) WebSockets
│   │   └── asrtest/      loopback WebSocket server, golden files, E2E switches (tests only)
│   ├── llm/              chat models (from AudioSmith): presets, OpenAI/Anthropic transports, retries,
│   │                     JSON repair, usage, skills and routing, Probe
│   ├── providers/        settings.Providers ↔ asr/llm: presets of the Models page, readiness, the
│   │                     service a feature uses, building clients, connection tests
│   ├── session/          the one owner of a voice session: the state machine (reading →
│   │                     recording → recognizing → composing → delivering → done/cancelled/
│   │                     failed), the selection, Translate's and Rewrite's streaming answer, its
│   │                     snapshots, the history entry; adapters over the helper (helperio.go)
│   ├── vad/              local voice activity detection (energy over an adaptive noise floor, no
│   │                     model): Analyze, Compact (file services), Gate (streams), Merge   (leaf)
│   ├── dsp/              the sound of what a speech service gets: a high-pass filter (4th-order
│   │                     Butterworth, 80 Hz), one gain from the speech (files) or a slow one
│   │                     (streams, Leveler), a peak limiter; pure Go
│   ├── compose/          the layered prompt composer: Transcribe, Translate, Rewrite;
│   │                     templates/{en,zh-Hans}; 112 golden prompts; Untranslated, ParseAnswer
│   ├── deliver/          the insert transaction: textio.focus, then textio.paste where the focus is at the
│   │                     end (the session's app; another app's editable field; a selection only in its
│   │                     own app; never a password field) or the answer card
│   ├── hotkey/           the shortcuts' grammar, bindings for hotkey.configure and the Carbon
│   │                     fallback, conflict checks, routing an event to an action
│   ├── appctx/           app enhancement: groups (document appctx:rules), URL rules and their
│   │                     matching, the order URL → the browser's group → the app's group → none,
│   │                     the built-in browsers, auto keys
│   ├── appicons/         apps' icons for the lists that name apps: which are wanted, asked for,
│   │                     there or missing; the PNGs on disk (a week fresh); fetching a batch
│   ├── appbundle/        the version of the app bundle on disk (Info.plist), to tell an update      (leaf)
│   │                     installed while the app runs (updates.go, helper.Config.Stale)
│   ├── overlay/
│   │   ├── layout/       the overlay's geometry as numbers: the pill's, the live text's, a notice's and
│   │   │                 the answer card's sizes (Voxt's), the shadow's margin, the frame anchored to an
│   │   │                 edge of the display, the waveform's bars, the loader's dots (mygo.Rectangle only)
│   │   └── ink/          the overlay's ink check: the face and its strokes measured from a picture, against
│   │                     the layout (Tester renders on Linux, the window's captures on the Mac)
│   ├── demo/             the demo build's machinery (-tags demo imports it): the services' traffic recorded
│   │                     and replayed per take, the keys in memory, keys.env, the bundle's identifier
│   ├── uitext/           the words the UI shows from the domain's values (shortcuts, providers' errors,
│   │                     a session's state, history entries, sizes and times, the menu bar's labels):
│   │                     i18n, no MyGo; the one internal package that imports i18n
│   ├── datadir/          where the data folder is: location.json, a move or an erase finished at the
│   │                     start (Resolve, before the library opens), copying and checking a tree
│   ├── recordings/       the history's recordings as files (the History settings dialog): their size,
│   │                     moving them to another folder (copy, check, switch, then delete), exporting them
│   ├── dict/             the dictionary's rules: cleaning a term, hints for speech services,
│   │                     CSV and text import and export, merging an import
│   ├── actnow/           Auralink in the ActNow family (the family's spec v1.0.3, phase 1, over
│   │                     github.com/hehehai/actnowkit): its manifest (capabilities, shortcuts in the
│   │                     family's spelling, links), the shared settings it follows, the vendors of its
│   │                     services' keys, shortcut conflicts; the one internal package importing actnowkit
│   ├── archtest/         tests of the code's structure only: file sizes, import layering ("Code structure rules")
│   └── tools/            developer commands (standard library only): snapcmp (snapshot comparison),
│                         declhash (pure-move check)
└── helper/               the Swift helper (helper/README.md): Sources/, Tests/, Fixtures/, Support/
```

MyGo is ActNow's fork, github.com/hehehai/mygo (go.mod's replace; its ACTNOW.md lists the changes): a change to MyGo goes there.

The plan's `textio` is the helper's `textio.*` (session.HelperText adapts it).

### Import rules

Arrows point to what a package may import. No cycles. Leaves import nothing internal.

```
main ──▶ every internal package
store ──▶ core                 store/sqlitestore ──▶ core, store      datadir ──▶ store/sqlitestore    recordings ──▶ datadir, store    overlay/layout ──▶ session (Bars), settings (Overlay)    overlay/ink ──▶ overlay/layout
uitext ──▶ i18n and the domain's types (appctx, asr, compose, core, deliver, dict, helper, helper/proto, hotkey, lang, llm, permission, providers, session, settings, store)
helper ──▶ core, helper/proto  helper/helpertest ──▶ helper/proto
notify, logs ──▶ core
asr ──▶ core, netx            asr/openai, doubao, aliyun ──▶ asr, netx     asr/asrtest ──▶ (nothing internal)
llm ──▶ core                  providers ──▶ asr (+ its providers), llm, settings, netx
session ──▶ appctx, asr, compose, core, deliver, dict, dsp, helper/proto, lang, llm, settings, store, vad
dsp ──▶ vad
compose ──▶ lang              deliver ──▶ helper/proto      hotkey ──▶ helper/proto, settings
appctx ──▶ helper/proto, hotkey, settings                    dict ──▶ store
appicons ──▶ helper/proto        outmute ──▶ helper/proto       actnow ──▶ helper/proto, hotkey, settings (+ actnowkit)
core, settings, helper/proto, i18n, lang, secrets, netx, permission, macx, vad, appbundle ──▶ (nothing internal)
icons ──▶ mygo/ui
```

The domain packages (session, compose, deliver, hotkey, appctx, dict, asr, llm) are pure Go behind narrow interfaces, with the macOS parts behind them: recording, the event tap, the app in front, AX reads (text, browser addresses) and pasting in the helper; the permission reads before the helper runs and `macx.Activate` in purego code. That keeps their logic testable on Linux with fakes (plan §1.4): the fake helper plays recordings, scripted hotkey events and text I/O.

Event types live next to their publisher, and their topic starts with the publisher's name. They satisfy `core.Event` (a `Topic() string` method) without importing `core`:

| Event | Topic | Publisher |
|---|---|---|
| `core.NotificationPosted`, `core.LogAppended` | `notification.posted`, `log.appended` | notify, logs |
| `settings.Changed` | `settings.changed` | the settings store, after saving |
| `helper.StatusChanged` | `helper.status` | the supervisor |

### Why the UI stays in package main

MyGo builds the root `main` package (`mygo dev`, `mygo build`, `ui.View`); views need the window and its main thread. The domain, which must be goroutine-safe and testable, is in `internal/`. Each area of the UI keeps its fields in a struct of its own, embedded in `app` (app.go).

### Code structure rules

`internal/archtest` checks these with every `go test ./...`; each failure says how to fix it (the rules from AudioSmith's refactor, the plan of refactor R0–R8).

- **File size.** A Go file has at most 600 lines, a test file 800; code should keep to about 400 (files over it are reported by `go test -v -run TestFileSizes ./internal/archtest`, not failed). Generated files, `third_party/`, `testdata/`, `build/` and the Swift helper are not counted. The files over the limit today are listed in `internal/archtest/allowlist.txt` with their size as a ceiling, why they are long and the batch that splits them: they may shrink, not grow, and leave the list once split. Functions over 150 lines are reported (`-run TestLongFuncs`).
- **Layering.** Leaves (above) import nothing internal; only `icons` uses `mygo/ui`, and only `store/sqlitestore` (`plugins/sqlite`) and `overlay/layout` (`mygo`, for `mygo.Rectangle`) another MyGo package; only `uitext` may import `i18n` (the domain returns codes and errors, package main and `uitext` say them); fakes (packages whose name ends in `test`) are for tests; `internal/tools` is standard library only. The rules and their reasons are in `internal/archtest/imports_test.go`.
- **Every internal → internal import is listed** in `internal/archtest/imports.txt` (`from to`, paths under `internal/`). A new dependency adds a line there, so that review sees it; a line no import needs fails until removed.
- **Refactors that only move code** prove it: `go run ./internal/tools/declhash . ./internal/...` on the base and on the branch print the same lines (a hash per top-level declaration, comments and build constraints included; `-nocomments` tells a move that also updated the file names comments mention), and `scripts/snapshots.sh check` renders every set of UI snapshots of both and compares them pixel for pixel (§6). Snapshots are reproducible: `snapshot_env_test.go` pins the clock (a `testing/synctest` bubble), the data directories, the free disk space and the sizes Settings → Storage measures.

## 2. Processes and data flow

```
          MyGo main thread                          goroutines
┌──────────────────────────────┐  calls (go …)  ┌──────────────────────────────────────────┐
│ views (build pass: no I/O)   │──────────────▶ │ library: store (SQLite) · bus · settings │
│ app view state + snapshots   │                │ helper.Supervisor ──stdio JSON lines──▶ auralink-helper (Swift)
│        ▲ Window.Update       │                │    capture.* · hotkey.* · textio.* · app.* · browser.url · permissions.* · output.*
└────────┼─────────────────────┘                └──────────────────────────────────────────┘
   core.Bus subscribers ◀── Publish ─────────────┘
   (wiring code, once)
```

main.go wires, in order: the single-instance lock → the in-app updater (`connectUpdates`: actnowkit's `updates.Manager` over MyGo's updater API, updates.go and updates_view.go; release builds only can update, docs/release.md) → `datadir.Resolve` (finishes a pending move or erase of the data folder) → `openLibrary` (store migrated, bus, settings) → `newHelperHost` (finds the helper) → `newApp` → `connectShell` (log files, deep links) → `connectHelper` (the supervisor, its status and notifications) → `connectUpdates`. When MyGo is ready: the window, `applyBeta` (Beta updates, before the first check), `connectFamily` (family.go, on a goroutine: the ActNow family's directory, Auralink's manifest, the other apps, the watch; §7), `startHelper`, the menu bar icon, `watchBundle` (an update installed while it runs), `startUpdates` (the daily check). On quit: the tray, the family's watch, the helper (`helper.shutdown`), the notifications and logs, then the database.

There is no job queue (plan §5): a session lives in memory, owned by one state machine (`internal/session`), and writes one history entry when it ends.

### A session

```
hotkey.event (helper) ─▶ helperNotified ─▶ hotkeyFired ─▶ hotkey.Route ─▶ startSession (session_control.go)
   sessionBlocker: helper ready? the services the feature needs? (memory only)  ─ no ─▶ a notice in the overlay
   (Rewrite's shortcut on a Rewrite answer card: followUpAnswer, the card's turns as Previous)
   session.Manager.Start ─▶ goroutine:
      capture.start (job, the session's id) ─▶ capture.pcm ─▶ memory ─▶ Stream.Send (streaming services)
      Resolver (keys from the Keychain, providers.NewASR/NewLLM) and the dictionary, meanwhile
      app enhancement, meanwhile: a browser's address (browser.url by the front's pid, 800 ms),
         appctx.Resolve(rules, front, address, feature) ─▶ the snapshot's Scene (the overlay's label)
   Stop (a shortcut, the menu bar) ─▶ capture.stop ─▶ Finish / upload ─▶ the text
         (internal/dsp: high-pass 80 Hz, then the level: one gain for an upload, a slow one after a stream's gate; a limiter)
         (internal/vad: a stream gets nothing before the speech, an upload no silence around it; no speech: nothing is sent)
         (the recording kept in the history is the original)
   compose.Build (+ the Scene layer, the glossary) ─▶ one chat (8 s) ─▶ compose.Clean      (fails: the text as recognised, a warning)
   deliver.Insert: textio.focus (Auralink's own: macx.Activate the session's app) ─▶ textio.paste {targetPid: the app
         with the focus, press: the group's auto key in the session's app only}   (nothing takes text: the answer card)
Translate: textio.selection {allowCopy: session.AllowCopy(app)} first ─ text ─▶ compose (no recording)
           ─ none ─▶ record and recognise as above ─▶ compose
Rewrite:   textio.selection while recording; the instruction (+ the selection) ─▶ compose
   deliver.Check ─ would not insert ─▶ the answer streams into the card
   one streaming chat (60 s; Rewrite without a selection: JSON {title, content}) ─▶ Draft
   Translate: compose.Untranslated? ─▶ once more with the Strict layer
   fails ─▶ failed, in the card with Try again (retryAnswer: StartRequest.Text)
   history entry (+ audio/<id>.wav; for 7 days after a failed recognition) ─▶ the end snapshot
Retry (History): session.Manager.Retry beside any session, one at a time: the entry's recording ─▶ prepare (dsp, vad)
   ─▶ one upload, or one stream at 4× speed ─▶ the feature's language model ─▶ the entry updated in place (nothing pasted)
snapshots ─▶ a.post ─▶ sessionChanged ─▶ (events.go, in order) the setup guide, the start and stop sounds;
                                         hotkey.configure {active}; the menu bar (its menu and recording icon), the overlay;
                                         at the end: Home, the card or a notice, then onHistory (Home, the menu bar, History)
```

While a session is live (or the answer card shows) the bindings go to the helper with `active`: a tap fires at once and Escape is reported. Without Accessibility the event tap is not installed; the bindings Carbon can express are registered with `mygo.GlobalShortcut` until it is.

## 3. Threading and state rules

1. **The build pass does no I/O.** A view reads only `app` fields, snapshots and memory-only getters (`settings.Service.Get`, `i18n.T`). Store, Keychain, network and helper calls happen in handlers that start a goroutine (`a.async`, `helperCall`).
2. **`app` is main-thread only.** Goroutines reach it through `a.post(fn)` (`Window.Update`). In tests `post` runs fn at once, or queues it (`postQueue`) in tests that run real goroutines (the supervisor against the fake helper process).
3. **Bus subscriptions are set up once, in wiring code** (`openShell`, `connectHelper`), never in a build pass. Handlers must not block. Publishers publish after their change is durable, never while holding a lock.
4. **Domain packages are goroutine-safe**, take a `context.Context` when they may block, return copies, and wrap `core.Err*` sentinels.
5. **MyGo lifetime rules hold** (`.agents/skills/mygo-maintenance`): keys before stateful widgets; never store elements; dialogs on goroutines; persistent callbacks capture `c.Services()`, not the `Context`.
6. **The helper is stateless.** Truth (history, dictionary, settings, rules, keys) lives in Go. A helper crash fails its calls (`core.ErrHelper`) and the supervisor restarts it; nothing is lost. Late notifications of a finished job are dropped.

### Seams inside package main

| Seam | Defined in | Used by |
|---|---|---|
| `a.lib` (`*library`: store, bus, settings) | library.go | every area |
| `a.navigate(path)`, `a.showPage(name)`, `a.currentPage()`, `a.shownPath()`; `movedPaths` (old paths, e.g. `/permissions` → `/settings/permissions`) | shell.go, shell_pages.go, shell_settings.go | palette, deep links, notifications, tests |
| `navGroups`, `shortcutPages` (⌘1–⌘6), `pageTitle`, `a.navBadge` | shell_pages.go | sidebar, rail, palette, Go menu |
| `a.page(c, p)`, `a.pageShown(path)` | pages.go | the router: each page's view, and what it reads when it shows |
| `a.updateSettings(fn)`, `a.prefs`, `settingsSections()`, `a.settingsShown(sub)`, `a.setMainLanguage(code)`, `a.syncOpenAtLogin()` | shell_settings.go (the dialog, `settingsState`), settings_general.go, settings_locale.go | every area that changes a setting; sections that read something when they open; the window's opening (shell.go) |
| `a.railMode()` (the only place that decides: the user's choice, else a window narrower than 740), `a.setRail(on)` | shell_nav.go | the sidebar, `pageWidth`, Settings → Appearance |
| `a.mute` (`*outmute.Controller`), `a.muting`, `a.recordingAudio(was, s)` (the cues and the mute around a recording), `a.muteHelperChanged`, `a.muteNotified`, `a.pillSession()` (the pill's text line with the output's note), `a.closeMute()` | mute_link.go | events.go (onSession), helperlink.go, overlay_face.go, overlay_size.go, app.go (quit) |
| `a.audio` (the inputs `capture.devices` listed), `a.loadDevices()`, `a.audioShown()`, `deviceInUse(list, devs)`, `a.playSound` (`macx.PlayWait`; tests record), `recordingCue(was, s)` (start, stop or none), `cueSound(cue, preset)`; `a.trySound(preset)` (a preview, `a.startSound`: `macx.Start`; tests record), `a.soundsRow(c)` (the presets' menu and Try) | settings_audio.go, settings_sounds.go | Settings → Audio, helperlink.go (a helper that became ready), session_link.go (`sessionChanged`) |
| `faceStyle(e, o, mode, h)`, `overlayPill(c, s, mode, look)`, `a.overlayRestyle()` | overlay_face.go, overlay.go | the overlay, the preview of Settings → Overlay style (settings_overlay.go), `settingsChanged` |
| `uitext.TriggerText(trigger)` (its name; the setup guide's `uitext.TriggerHowText` says how to use it), `featurePath(feature)` | internal/uitext (keys.go), settings_shortcuts.go | Settings → Shortcuts |
| `a.trayItems()`, `a.loadTrayRecent()` (the last three results), `trayicon.Icon(recording)` (a speech bubble with a waveform, solid while recording; SVG sources rendered by `scripts/trayicon.sh`, `internal/trayicon`), `a.copyText` (tests) | tray.go | `historyChanged`, the menu bar |
| `a.helperStatus()`, `helperCall[T](a, method, params, timeout, then)`, `a.helperNotified(m)`, `a.restartHelper()`, `a.hotkeys` (hotkey.state), `a.front` (app.activated) | helperlink.go | the helper's card (shell_notices.go), Home, permissions, Diagnostics, sessions |
| `a.mgr` (`*session.Manager`), `a.sess` (the newest snapshot), `a.startSession(req)`, `a.startTranscribe(target, hold, try)`, `a.sessionBlocker(kind)`, `a.stopSession()`, `a.cancelSession()`, `a.toggleTranscribe()`, `a.pasteLast(target)`, `a.answer` + `openAnswer` / `insertAnswer` / `copyAnswer` / `closeAnswer` / `retryAnswer(lang)` / `followUpAnswer(hold)`, `a.showNotice`, `sessionProblemText(p)`, `a.syncHotkeys()` | session_link.go (the snapshots, notices), session_control.go (start, stop, paste the last), session_answer.go (the card's actions), session_hotkeys.go | the overlay, the feature pages' Try areas, the menu bar, helperlink.go |
| `a.overlaySync()`, `a.ov` (mode, size, visible), `a.later(d, fn)` (timers; `laterHook` in tests), `overlayView`, `waveform` / `layout.WaveBars`, `overlayLoader`, `uitext.WorkingText(s)`, `kindIcon`, `uitext.KindTitle`, `cardNow`, `uitext.TargetLanguageLabel`, `noticeActionLabel` | overlay.go (state, sync), overlay_size.go, overlay_face.go, overlay_wave.go, overlay_card.go; the texts in internal/uitext (session.go) and session_text.go | session_link.go; the feature pages and History reuse the texts |
| `a.featurePage(c, feature)`, `a.fui(feature)` (each page's controls), `featureKind`, `uitext.HotkeyText`, `uitext.FeatureTitle` | feature_page.go; feature_keys.go, feature_services.go, feature_prompts.go; internal/uitext (keys.go: shortcuts' words) | pages.go (Transcribe, Translate, Rewrite) |
| `a.historyChanged()`; `a.entryMenu(c, row, e, keys, details)` (an entry's context menu: Copy, Copy the recognised text, Show details, Show the recording in Finder, Retry or Transcribe again, Delete; ⌘C and ⌫ on a focused row), `a.askDeleteEntry(id)` + `historyDeleteDialog` | history_page.go (history_detail.go: an entry's details and Delete; history_menu.go: the context menu; internal/uitext history.go: its words) | session_link.go, after an entry is kept or changed; Home's recent results (the menu, the Delete dialog) |
| `a.histSet` (the History settings dialog: `historySettingsDialog`, `showHistorySettings()`), `a.applyAudioDir()` (the recordings folder, or the default while it is missing), `a.moveRecordings(dir)`, `a.exportRecordings(dir, shown)`, `a.recordingsChanged()`; `a.pruneHistory()` (the automatic clean-up), `a.askCleanup(next)`, `a.expireRecordings()` (recordings kept for a retry, hourly); `a.retryEntry(e)`, `a.retryFromNotice(id)`, `a.hist.retry` (`session.Manager.Retry`, one at a time) | history_settings.go, history_settings_ops.go (internal/recordings), history_cleanup.go, history_retry.go (from VoxtNew) | History's search row and rows, the details, the menu; Settings → Privacy and Storage; events.go (onHistory: the clean-up); settingsChanged; main.go; the overlay's notice (`actionRetry`) |
| `a.aeBook` (`ruleBook`: the groups for sessions, goroutine-safe), `a.aeRules` + `a.setRules(r)`, `a.sceneConfig()`, `a.urlReads`, `a.frontChanged(app)`, `a.lastOther`, `a.previewApp()`, `a.refreshPreview(force)`, `a.previewMatch()` | appenhance.go | session_link.go (the manager's Scene), helperlink.go (app.activated), the App enhancement page |
| `uitext.SourceText(source, pattern)` | internal/uitext (history.go) | History's details, App enhancement's preview |
| `a.loadDict()`, `a.openTerm(term)`, `chooseImportFile`, `chooseExportFile` (test seams) | dictionary_page.go | the Dictionary page |
| `a.permSys` (`permission.System`), `a.recheckPermissions()`, `a.askPermission(which)` | permissions.go | Settings → Permissions, Diagnostics, Home, the setup guide |
| `a.tryCard(c, tryOpts)` (a Try area), `a.tryIntro(feature)`, `a.startTry(kind)`, `a.startSessionID(req)` (the id, to tell a try from another session) | try_card.go, session_control.go | the feature pages, Home, the setup guide |
| `a.tryPlace(kind, target)` (where a shortcut pressed while Auralink is in front runs as a try), `a.tryStarted`, `a.homeChanged()`, `readHome` (today's numbers and the recent results, off the main thread), `a.readinessList()`, `a.openHistoryEntry(e)` | home_page.go, home_ready.go (readiness), home_try.go (try places) | session_hotkeys.go (`hotkeyFired`), history_page.go (`historyChanged`) |
| `a.openOnboarding()`, `a.maybeOnboard()` (first start), `a.obSessionChanged(s)` (a step passes on its own session's result), `a.obOwns(id)`, `a.onboardingRow(c)` | onboarding.go (onboarding_view.go: the dialog; onboarding_steps.go: the steps) | shell.go (`openWindow`), session_link.go, Settings → General, Home, ⌘K |
| `floatingWindowOptions(…)`, `showFloating(w, x, y)` (panels that never take the keyboard, `mygo.PanelKeyboardNever`), `hudContent(view)` (their text unsmoothed, `ui.Content.FontSmoothing`), `activateTarget(pid)` (`macx.Activate`) | floating.go | the recording pill and the answer card (M3, M4) |
| `a.upd` (`updateService`: MyGo's updater plugin; `fakeUpdates` in tests), `a.checkForUpdates()`, `a.updateMenuItems(act)`, `a.bundleStale` (`appStale`: an update staged, `updateStaged`, or `appbundle.Updated`), `a.appUpdated()` (the restart card), `a.relaunch()` (`appRelaunch`) | updates.go | the app menu, the menu bar, ⌘K, Settings → About, the helper's card (FailUpdated), Home |
| `a.fam` (`*familyLink`: the family directory and Auralink in it; nil outside the family), `a.famFound` (the family apps), `a.famShared`, `a.connectFamily()`, `a.familyRefresh()`, `a.syncManifest()`, `a.stampShortcuts(old)` | family.go | main.go, `settingsChanged`, the window's activation (tray.go) |
| `a.keySource()` (`keysFor(s, own, shared)`: a service's key, its own or the family's; `Mask` without reading a family key), `a.famCreds` (the family's keys for goroutines), `a.provDlg.fam` (the dialog's offer, the share box, `dialogKeyJob`), `eraseSharedKeys` | family_keys.go, family_keys_view.go | the session resolver (session_link.go), Model services (cards, tests, the dialog), Settings → Storage (erase) |
| `a.famConflicts`, `a.checkConflicts()`, `a.familyHits(keys)` ("Also used by …"), `a.conflictLinks(c)`; `a.textIO()` (`pasteGuard`) | family_shortcuts.go, family_paste.go | Settings → Shortcuts, the feature pages' shortcuts; the session manager, Paste the last result, the card's Insert |
| `a.setShared(key, value)` (a shared setting: Auralink's, and the family's while it follows), `a.sharedNote(c, key)` (the row's note), `a.adoptShared()` | family_settings.go | Settings → General (the app's language), Network (the proxy), Storage (the resets) |
| `a.toast(msg)`, `a.notify(…)`, `a.post(fn)`, `a.async(fn)` | app.go, shell_notices.go | everyone |
| `a.onSession`, `a.afterSession`, `a.onSessionEnd`, `a.onHistory` (observers, in order; `connectEvents` lists them all), published by `sessionChanged` / `sessionEnded` (session_link.go) and `historyChanged` (history_page.go) | events.go | the setup guide, the sounds, the menu bar, the overlay, Home, History: an area that cares about sessions or the history adds itself there, instead of the publisher calling it |
| `a.notices` (the centre's, newest first), `a.noticeStack(c)` (the cards at the foot of the sidebar; the rail's popover), `a.setProblem(id, code, n)` (a problem's card: shown once, withdrawn when solved, kept away this run once dismissed), `a.checkServices()`, `a.checkHelper()` | shell_notices.go | the sidebar, the rail; key reads and saves (providers_page.go), `settingsChanged`, `helperChanged` |
| `a.keys` (`keyring`: the Keychain; memory in tests), `a.keyMasks`, `a.hasKey(account)`, `a.keysKnown`, `uitext.ProviderName(kind, p)`, `uitext.ProviderErrorText(err)` | providers_page.go, providers_dialog.go; internal/uitext (provider.go) | Model services page, the services' card; sessions read keys through `a.keys` off the main thread (`resolver`, session_link.go) |
| `uitext.HotkeyGlyphs(keys)` | internal/uitext (keys.go) | ? sheet, menu bar, feature pages |
| Design tokens: `tok(t)`, `px`, `fs*`, `sp*`, `radius*`; `accentName` (teal) | ui_tokens.go | every view |
| UI kit (AudioSmith 0.3): buttons by rank, `pageHeader`, `card`, `formRow`, `settingRow`, `emptyState`, `notice`, `sidePanel`, `dialogFrame`… | ui_kit.go (its overview), ui_buttons.go, ui_marks.go, ui_layout.go, ui_panels.go, ui_forms.go (AudioSmith's split), ui_rows.go (`settingRow`, `sectionTitle`) | every view |

## 4. Data on disk (macOS)

| What | Where |
|---|---|
| Database: history (+ `history_fts`; `rule_source` since migration 2), dictionary terms, documents (`settings:app`, `appctx:rules`, `notifications`) | `~/Library/Application Support/Auralink/auralink.db` (WAL; `auralink.db.bak-<v>` before each migration) |
| Recordings kept with history entries | `…/Auralink/audio/<id>.wav`, or the folder chosen in History settings (`settings.History.AudioDir`; the default one while it is missing): with Keep the recordings, and for 7 days after a failed recognition (`audio_until`, migration 5) |
| Data folder location | `…/Auralink/location.json` when the user moved it (Settings → Storage); `move.json`, `reset.json` while a move or an erase waits for the next start |
| Apps' icons (App enhancement's lists) | `~/Library/Caches/Auralink/icons/<bundle id>-64.png`, drawn by the helper (`app.icons`), redrawn after a week (`internal/appicons`) |
| Logs | `~/Library/Logs/Auralink/auralink.log` (app, rotated at 5 MB) and `helper.log` (the helper's stderr) |
| Secrets | the login Keychain, service "Auralink": `asr.<provider>`, `llm.<provider>` (the authority: always written on save); a copy shared with the ActNow family, when its box is checked: service "ActNow", `vendor.<id>` (§7) |
| The ActNow family (shared with the other ActNow apps; §7) | `~/Library/Application Support/ActNow/` (`$ACTNOW_FAMILY_DIR` in tests): Auralink writes `apps/<bundle id>.json` and `runtime/<bundle id>.json` (while it runs), and reads and writes `settings.json` and `credentials.json` |
| Helper | `Auralink.app/Contents/Resources/helper/auralink-helper` (or `$AURALINK_HELPER`) |

## 5. What came from AudioSmith, and how it changed

| Auralink | From AudioSmith @f171c86 | Change |
|---|---|---|
| `ui_kit.go` (split as AudioSmith's: `ui_buttons.go`, `ui_marks.go`, `ui_layout.go`, `ui_panels.go`, `ui_forms.go`), `ui_tokens.go` | same files | comments; `setAccent` (accent review shots) dropped |
| `shell*.go` | same files | Auralink's sidebar groups and pages (a first group without a title); a smaller window (800×520, at least 680×440; AudioSmith 1100×720 and 820×520); no status bar: the version beside Settings, notifications as stacked cards over it (the rail: a dot, then a popover), the services and the helper as cards while something is wrong, instead of the bell, engine, jobs and downloads; no ⌘E quick switch; ? sheet lists the global shortcuts from the settings |
| `shell_settings.go`, `settings_*.go`, `feedback*.go`, `internal/datadir` (`storage_move.go`), `sysinfo.go` | same files | eleven sections: General (app, main and other languages, menu bar, open at login), Permissions (permissions.go), Audio (the microphones' order, sounds), Overlay style (with a preview), Shortcuts (the table of every shortcut), Appearance (the sidebar: automatic, names and icons, icons only), Network (proxy only, provider hosts), Privacy (history, recordings, text in logs), Storage (Auralink's folders; erase removes provider keys), Feedback (feedback.go: actnowkit's `feedback.Manager` over actnow.dev, the email always asked for — no licence —, diagnostics through `internal/logscrub` and `feedbackSettings`; feedback_window.go: actnowkit's feedbackui window in Auralink's tokens and appearance, opened by Help, the menu bar and the palette; feedback_view.go: the section, the window's HistoryPanel, the web form and GitHub; feedback_report.go: "Report this problem…" on six failures, E-SES/TRY/HLP/KEY/UPD/HIS-0001, and the steps; the GitHub issue stays in About), About, 诊断与关于 in Chinese (helper instead of engine) |
| `permissions.go` | same file | a section of the settings dialog (after General): the Microphone and Accessibility only, through the helper; no browser Automation (addresses are read with AX) |
| `tray.go` | `dictation_tray.go` | Auralink's menu (the last three results, a click copies one); a sound-wave icon, with a dot while recording |
| `internal/core` | `core` | bus, ids, errors, notifications, log lines only; `Stream` dropped |
| `internal/settings` | `settings` | the Store kept; the document is new (v1, plan §3–§5) |
| `internal/store`, `sqlitestore` | same | Open, migrations, backup, `CheckFile`, `RewritePaths` kept; new schema and repositories; `Stats` instead of `Usage` |
| `internal/helper` (+ `proto`, `helpertest`) | `engine` (+ `proto`, `enginetest`) | one process instead of roles; no scheduler, memory budget or stats polling; notifications without a job go to `OnNotify`; protocol 1 with the helper's methods |
| `internal/secrets` | `hub/token.go` (`Keychain`, `Secret`) | service "Auralink"; no HF token |
| `internal/netx` | `hub/proxy.go` | unchanged rules |
| `internal/permission` | `dictation/system_darwin.go` | Microphone and Accessibility only; the page asks the helper first |
| `helper/` (Swift) | `engine/Sources` (`Server.swift`, `Capture.swift`, the protocol target's `Wire.swift`) and the M0 spikes | no MLX; the M0 spike's capture, event tap, text I/O and browser code, made protocol 1 (docs/helper-protocol.md §6) |
| `internal/i18n`, `icons`, `logs`, `notify`, `lang` | same | zh-Hans rebuilt from what Auralink uses (304 strings at M1); the icons of `names.txt` (53 at M6); log file `auralink.log` |
| `scripts/mac.sh`, CI | same | renamed (AudioSmith's vendored MyGo and its patches gave way to ActNow's fork of MyGo) |

| `internal/llm` | `llm` | no engine backend, no dubbing skills, no Ollama/LM Studio presets; skills `transcribe_enhance`, `translate_text`, `rewrite`; Volcengine Ark, MiniMax, StepFun, MiMo presets; `extraBody` (thinking off); https-only base URLs; `Probe` (its README) |

Not taken: jobs, hub (downloads), catalog, licence, engine's MLX side, services, dsp (Auralink's `internal/dsp` is its own), translate, text, doc, dub, api, mcp, workflow, telephony, watermark, gallery, voicedesign, audio, and the dictation's paste and clipboard code (pasting is the helper's `textio.paste`).

## 6. Testing

| What | Command | Notes |
|---|---|---|
| All Go tests | `CGO_ENABLED=0 go test ./...` | Views in `ui.Tester` with a fake supervisor in process; the real supervisor against the fake helper process; protocol fixtures; the store over real SQLite (the plugin's library is downloaded and checked once, or `MYGO_NATIVE_SQLITECORE`); i18n key parity |
| The change's tests | `scripts/test-changed.sh` (`--list`, `--direct`, `--shard i/n`, `--pkgs P`, `-- go test flags`) | the packages a change touches and the ones whose tests import them (`go list -test`), `-p 2`, under nice: the tier while working. The whole suite once, before a merge or a release |
| The package main by topic | `scripts/test-shards.sh .` (`. overlay history`, `. --list`) | the root package (about a minute) in shards named in `scripts/test-shards.conf` by test file (snapshots, overlay, sessions, history, settings, shell; the files no shard names run in "rest") |
| MyGo vet | `go tool mygo vet .` | `go vet ./...` and the UI-lifetime checks |
| Race | `CGO_ENABLED=1 go test -race ./...` | needs cgo |
| Snapshots, compared | `scripts/snapshots.sh check [BASE]` (`twice`: is it reproducible?; `render DIR`) | every set below (main, min, home, overlay, ink) of BASE (default: the merge base with origin/main) and of the working tree, compared pixel for pixel by `internal/tools/snapcmp`; about a minute; the pictures of what differs in `$SNAP_TMP/diff`. New snapshot tests call `runSnapshots` and make their directories with `testDir` (snapshot_env_test.go). The overlay's flows (`AURALINK_FLOW_SHOTS`) are left out: they run real goroutines, and their tests check the steps |
| Snapshots | `AURALINK_SNAPSHOTS=/tmp/shots go test -run TestSnapshots .` | every page, the settings sections and the overlays, light/dark, en/zh-Hans, 2×; the window's default size (800×520); `AURALINK_SNAPSHOTS_SIZE=680x440` (or `min`) for the smallest; the foot of the sidebar with none, one and three notifications and the rail's dot and popover (`sidebar-notices-*`, `rail-notices*`) |
| Swift helper | `scripts/mac.sh 'cd helper && swift test'` | the wire types against helper/Fixtures (the same lines the Go tests decode), the hotkey recognizer, the PCM framer; CI runs it on macOS (the `helper` job, with the release build and `go test ./internal/helper/...`) |
| Mac checks | `scripts/mac.sh 'AURALINK_MAC=1 go test -run "TestMacKeychain|TestNative|TestActivate|TestPlay" -v ./internal/secrets ./internal/permission ./internal/macx'` | the Keychain, the permission calls, activation, the recording's sounds |
| Packaged app | `scripts/mac.sh 'scripts/build-helper.sh && go tool mygo build'` | the helper, then the app; signing during development: README |
| Provider protocols | `go test ./internal/asr/... ./internal/llm ./internal/providers` | golden files of what each client sends (`testdata/*.golden`; `AURALINK_UPDATE_GOLDEN=1` rewrites them) against loopback servers replaying recorded answers |
| Settings (M6) | `go test -run 'TestAudioSettings|TestDeviceInUse|TestRecordingCues|TestSessionSounds|TestSounds|TestStartCueWait|TestOverlayStyle|TestShortcutsSettings|TestOtherLanguages|TestAutoRail|TestStartHidden|TestTray' .`; `go test -run 'TestPlay|TestPresets|TestSoundFiles' ./internal/macx` | the microphones' list over the fake helper's `capture.devices`, the cues of each change of a session and of each preset, the presets' menu (shown while the sounds are on, a choice or a rest in it plays, Try's accent), the overlay's settings, the shortcut table's problems and links, the automatic rail at 680 and 800 wide, the menu bar's items and icons |
| App enhancement, dictionary | `go test ./internal/appctx ./internal/dict`; `go test -run 'TestScene' ./internal/session`; `go test -run 'TestAppEnhancement|TestDictionary|TestSessionAppEnhancement|TestSceneConfig' .`; `go test -run Dictionary ./internal/asr/...` | URL rules and the matching order (table tests); sessions in a URL group, a browser's group, an app's group, none, an address that times out, the auto key; the dictionary's hints in each service's request (golden files) |
| Sound | `go test -v -run 'TestCompareVariants' ./internal/dsp` (the table of levels before and after; `AURALINK_DSP_OUT=dir` writes the WAVs); `AURALINK_DSP_E2E=1 go test -run TestE2EStepFun ./internal/dsp` (two real StepFun requests) | the filter's response at 50, 60, 80, 100, 200 Hz and 1 kHz, a DC offset at the start and a jump of it, chunks against the whole byte for byte; the gain rule (table), quiet speech raised as a file and as a stream, noise alone never raised, a stream's gain holding through silence and moving smoothly, the limiter on full-scale squares and on speech raised by 30 dB, nothing, a byte, zeros; the speech sample quiet, under hum, white and fan noise, and clipped (no speech frame cut, never over -1 dBFS, the stream's gain near the file's) |
| Sessions | `go test ./internal/session ./internal/vad ./internal/compose ./internal/deliver ./internal/hotkey`; `go test -run 'TestSession|TestOverlay|TestAnswer|TestTranslate|TestRewrite' .` | the state machine with in-process fakes (both kinds of speech service × the language model on, off, failing, timing out × cancel at each stage × a target that takes no text × late callbacks; Translate and Rewrite: a selection read, missing, failing, by ⌘C, the strict retry, the card by choice, by a target that takes no text and by length, the JSON answer, the text given at Start, follow-ups; the voice activity detection on the speech sample with silence and noise added, a stream held until the speech, a recording without speech sent nowhere; the overlay leaving the screen after each way a session ends, on a fake clock); the app over the fake helper process (`selection=`, `copy-selection=`, `readonly`, `focus=`, `switch=`, `paste-log=`; a script's `app.activated` moves the front) with loopback transcription, streaming and chat (streaming too) servers |
| Real services | `AURALINK_E2E=1 go test -run 'TestE2E' -v . ./internal/asr/... ./internal/providers` | keys from the environment or `~/.config/auralink-dev/keys.env` (`DOUBAO_APP_ID`, `DOUBAO_ACCESS_TOKEN`, `DASHSCOPE_API_KEY`, `OPENAI_API_KEY`, `STEPFUN_API_KEY`, `DEEPSEEK_API_KEY`); speech sample `testdata/speech/sample-zh-en.wav`; each test skips without its key |
| Headless on a Mac | `MAC_DIR=code/Auralink-mt scripts/mac.sh scripts/mac-e2e.sh [--offline]` | the real supervisor and Swift helper (`mac_e2e_test.go`, `AURALINK_MAC_E2E=1`): the helper's read-only methods, its test-only file input (`AURALINK_HELPER_CAPTURE_FILE`) against the speech sample, a Transcribe session with StepFun and DeepSeek, Translate and Rewrite with DeepSeek, the history in a temporary SQLite; text fit with Core Text. No window, key, tap, clipboard or microphone: it runs beside other work (manual-test.md, "自动真机测试（无界面）") |
| Updates and the release | `MAC_DIR=code/Auralink-site scripts/mac.sh scripts/mac-update-e2e.sh` (and `mac-beta-e2e.sh`); `bash scripts/actnow-publish.sh … --dry-run` | the real updater against a local actnow.dev feed (`scripts/update-server -site`), each build checked by the site's publish script (`--dry-run`) and laid out as the site publishes it (`update-server -publish`): deltas, archives, the fallback, both channels, no downgrade (docs/release.md §6); the dry run checks what a release would send to actnow.dev |
| README media | [scripts/readme-media](../scripts/readme-media/README.md) | the demo build (`-tags demo`, demo.go: its own bundle ID, data and keys, driven by command files; demo_data.go: the sample data; internal/demo: the services' answers recorded and replayed, the keys in memory) on a Mac: window shots, takes in TextEdit over a backdrop, then `post.sh` on Linux into docs/images and docs/media |
| By hand on a Mac | [manual-test.md](manual-test.md) | what needs permissions, a GUI and real services: about 35 minutes, in order |
| Text fit | `AURALINK_TEXTFIT_PROBE=1` / `AURALINK_TEXTFIT_AUDIT=1 go test -run 'TestTextFits|TestTranslationsFit' .` | meaningful on macOS (Core Text) |

## 7. The ActNow family

Auralink is one of the ActNow apps (AudioSmith, Dicta, VoxtNew, Pik): the family's spec (v1.0.3, the website project's `docs/family/actnow-family-spec.md`) lets them find each other and share what can be shared, through files under `~/Library/Application Support/ActNow` and Darwin notifications. Auralink uses the spec's reference implementation, [actnowkit](https://github.com/hehehai/actnowkit) v0.3.0 (Apache-2.0); its own rules are in `internal/actnow`, the wiring in `family*.go`; docs/behavior.md §11 says what it does of the spec and why.

- **Start** (`connectFamily`, after the window opens, on a goroutine): find Auralink's bundle (outside one, and in the demo build, Auralink stays out of the family) → `Ensure` the directory → `CleanAllTemps` → write the manifest → `Discover` the apps and read the shared settings → `Watch` apps, settings and credentials. Results come back through `a.post`; failures are logged, nothing waits for them.
- **Shared settings** (family_settings.go): the app's language and the proxy follow the family's `settings.json` unless the user keeps them for Auralink alone (`settings.Family.Follow`). The value in effect stays in Auralink's own fields (`General.Language`, `Network.Proxy`), so nothing that reads them knows the family: following, the family's value is copied in after each read (`adoptShared`), and a change made here is written to the family too (`setShared`). The first start merges Auralink's values into the family's (`settings.Migrate`, once: `Family.Migrated`).
- **Shared keys** (family_keys.go, family_keys_read.go, family_keys_save.go, providers_keys.go, family_keys_view.go): a service's key is its own Keychain item (`asr.<id>` / `llm.<id>`), always read first and always written on save (the authority). A service may name the family's key of its vendor (the login Keychain's `ActNow` / `vendor.<id>`, through `credentials.Store`, `Provider.CredentialRef`) when it has no key of its own: `actnow.Resolve` reads it only once this app agreed to use it, and says which of found, not confirmed, gone, unreadable it is (never "no key"). The family copy is written on save only when the sharing box is checked (shown when another ActNow app is installed); a family reference with no own key is copied into the own item at the start, when agreed to (providers_keys.go). Sessions and tests read keys through `keySource.Get`; cards show the states, and the dialog offers an unconfirmed key (`Use this key`). Until the family is read (`famSettled`) a family key is "checking", not missing.
- **Shortcut conflicts** (family_shortcuts.go): Auralink's shortcuts against the other installed apps' manifests (not Auralink's other builds), in memory after each read of the family and each change of the shortcuts; the later app announces a conflict once (a notification card, `Family.Prompted`), the rows say "Also used by …".
- **Pasting** (family_paste.go): inserts go through `pasteGuard`, which waits while another app's runtime file says it is pasting (500 ms at most) and flags Auralink's own around the helper's `textio.paste`.
- **Again**: on a notification and when Auralink becomes active, the apps and settings are read again; the manifest is written again when the shortcuts or the update channel change.
- **Tests** use a temporary family directory (`conformance.New`, which sets `ACTNOW_FAMILY_DIR`) and a test bundle id; `newFamily` is the seam. The real directory and the real Keychain are never touched by tests.
