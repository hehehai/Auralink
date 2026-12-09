package main

// The overlay check's pictures (overlay_check.go): the ink each step
// should have, a step's window as an image over its backdrop, and the
// contact sheet of all of them.

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hehehai/Auralink/internal/overlay/ink"
	"github.com/hehehai/Auralink/internal/overlay/layout"
	"github.com/hehehai/Auralink/internal/uitext"
)

// overlayInkWant is what the face shows now, for the ink check: the
// waveform's row even on both sides; the text under it, scrolled when it
// is wider than its line. A notice's icon is coloured, not ink: only its
// size is checked.
func (a *app) overlayInkWant() ink.Want {
	w := ink.Want{W: a.ov.w, H: a.ov.h}
	if a.ov.mode == ovAnswer {
		return cardInkWant(w, a.cardNow())
	}
	if a.ov.mode != ovRecording && a.ov.mode != ovWorking {
		return w
	}
	// The loader's dots spend most of their time dim (Voxt's: 15 % for
	// 40 % of a turn): caught there, the row is the icon alone. On the Mac
	// (it moves) a working pill's size is checked; TestOverlayInk checks
	// its row still.
	w.Row = a.ov.mode == ovRecording
	w.Even = a.ov.mode == ovRecording && !a.prefs.Overlay.ShowTime && uitext.SceneShort(a.sess) == ""
	if text := liveLineText(a.sess); text != "" {
		tw, _ := a.ovTextWidth(liveTextKey(text))
		w.Text, w.Scrolled = true, tw > layout.LiveTextW
	}
	return w
}

// cardInkWant is what the answer card v should show: its ink from its
// left padding down to its text's last line (a text's line, 14 at most
// 22 high, and the small line under it when there is one, whose ink may
// be too dim to count), or to its bottom padding when it scrolls.
func cardInkWant(w ink.Want, v cardView) ink.Want {
	w.Card, w.Gap = true, 8
	if !v.conversation {
		w.Gap = 22
	} else {
		// A bubble's fill is not ink: its padding, and the room under its
		// last line's glyphs (more with Core Text's lines: 35.5 on the
		// Mac, 10-15, for Latin text without descenders).
		w.Gap = layout.BubblePadY + 12
	}
	if v.msg != "" {
		w.Gap += layout.CardMsgGap + layout.CardMsgH
	}
	return w
}

// ovCheckImage decodes a capture.
func ovCheckImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

// ovCheckBackdrop is the backdrop: a page of text lines, light or dark.
func ovCheckBackdrop(dark bool) {
	desk, line := style.RGB(246, 246, 248), style.RGB(150, 156, 166)
	if dark {
		desk, line = style.RGB(30, 31, 36), style.RGB(120, 128, 140)
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(desk), style.Padding(12, 16), style.Gap(9)).Children(func() {
		for j := range 14 {
			ui.Box().Key(itoa(j)).Style(style.Height(6), style.Width(style.Percent(45+40*float32((j*37)%10)/10)), style.Radius(3), style.Background(line))
		}
	})
}

// ovCheckSheet renders the captured screens side by side, a column a
// backdrop, each with its step's name and the anchor over it: the line
// of the first pill's face's bottom edge and its centre.
func ovCheckSheet(path string, columns [][]ovCheckShot) error {
	type pic struct {
		shot ovCheckShot
		bmp  *ui.Bitmap
	}
	var cols [][]pic
	cellW, rows := 0, 0
	for _, col := range columns {
		var ps []pic
		for _, s := range col {
			data, err := os.ReadFile(s.file)
			if err != nil {
				return err
			}
			b, err := ui.DecodeBitmap(data)
			if err != nil {
				return err
			}
			ps = append(ps, pic{s, b})
			cellW = max(cellW, s.region.Width)
		}
		rows = max(rows, len(ps))
		cols = append(cols, ps)
	}
	if cellW == 0 {
		return fmt.Errorf("nothing captured")
	}
	cellH := columns[0][0].region.Height
	const labelH, gap = 22, 14
	w := len(cols)*cellW + (len(cols)+1)*gap
	h := rows*(cellH+labelH+gap) + gap
	guide := style.RGBA(255, 59, 48, 0.85)
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 255, 255)), style.Padding(gap), style.Gap(gap), style.Align(style.Start)).Children(func() {
			for i, col := range cols {
				ui.Column().Key(i).Style(style.Width(float32(cellW)), style.Gap(gap)).Children(func() {
					for j, p := range col {
						r, an := p.shot.region, p.shot.anchor
						ui.Column().Key(j).Children(func() {
							ui.Text(p.shot.name).Style(style.FontSize(12), style.Height(labelH), style.TextColor(style.RGB(60, 60, 67)))
							ui.Box().Style(style.Width(float32(r.Width)), style.Height(float32(r.Height))).Children(func() {
								ui.Image(p.bmp).Fit(ui.FillBox).Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill))
								bottom := float32(an.Y + an.Height - layout.Pad - r.Y)
								centre := float32(an.X + an.Width/2 - r.X)
								ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(bottom), style.Height(1), style.Background(guide))
								ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(centre), style.Width(1), style.Background(guide))
							})
						})
					}
				})
			}
		})
	}, float32(w), float32(h))
	tt.SetScale(2)
	for range 3 {
		tt.Frame()
	}
	var b bytes.Buffer
	if err := png.Encode(&b, tt.Image()); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}
