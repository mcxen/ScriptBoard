package barui

import (
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

// Media control sizing tokens (DIP) shared by the Scrubber and Transport
// nodes. Tuned after the MyGo Music player chrome: a thin resting track that
// thickens under the pointer with a floating knob, and transport buttons whose
// hit boxes stay comfortable while the glyphs keep their size ratios.
const (
	DetailScrubHitHeight   float32 = 14
	DetailScrubTrackHeight float32 = 4
	DetailScrubTrackActive float32 = 6
	DetailScrubKnobSize    float32 = 12
	DetailScrubTimeWidth     float32 = 42
	DetailScrubTimeWidthLong float32 = 56
	DetailTransportMinHit    float32 = 28
	DetailTransportIcon    float32 = 18
	DetailTransportGap     float32 = 4
)

// renderScrubber draws a media seek bar with commit-on-release semantics:
// dragging previews the target position (and nudges the elapsed label), the
// track thickens and shows a knob under the pointer, keyboard arrows step the
// value, and onChange fires once per committed edit — on pointer release or a
// keyboard step — never on every drag frame. Adapted from the MyGo Music
// scrubber contract (release-seek, seek clamped to the valid range).
func renderScrubber(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	duration, _ := toFloat64(props["duration"])
	if duration <= 0 {
		duration = 1
	}
	current, _ := toFloat64(props["value"])
	if current < 0 {
		current = 0
	}
	if current > duration {
		current = duration
	}
	buffered, _ := toFloat64(props["buffered"])
	if buffered < 0 {
		buffered = 0
	}
	if buffered > duration {
		buffered = duration
	}
	showTimes := propBool(props, "showTimes", true)
	showRemaining := propBool(props, "showRemaining", false)
	disabled := propBool(props, "disabled", false)
	step, _ := toFloat64(props["step"])
	if step <= 0 {
		step = 5
	}
	label, _ := PropString(props, "label")
	description, _ := PropString(props, "description")

	val := ui.NewSignal(current)
	dragging := false
	initial := current

	timeW := DetailScrubTimeWidth
	if duration >= 3600 {
		timeW = DetailScrubTimeWidthLong
	}

	root := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(DetailFieldLabelGap),
	)
	if key, ok := PropString(props, "key"); ok && key != "" {
		root = root.Key("scrubber:" + key)
	}
	if label != "" {
		root.Children(func() {
			ui.Text(label).Style(
				mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(600),
				mygostyle.TextColor(baseTh.Text), mygostyle.NoWrap(true),
			)
		})
	}
	if description != "" {
		root.Children(func() {
			ui.Text(description).Style(
				mygostyle.FontSize(DetailFontCaption),
				mygostyle.TextColor(baseTh.TextMuted),
			)
		})
	}
	root.Children(func() {
		row := ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Gap(DetailItemGap),
			mygostyle.Align(mygostyle.Center),
		)
		timeStyle := []mygostyle.Attr{
			mygostyle.FontSize(DetailFontLabel), mygostyle.FontWeight(600),
			mygostyle.FontFeatures("tnum"), mygostyle.TextColor(baseTh.TextMuted),
			mygostyle.NoWrap(true),
		}
		row.Children(func() {
			if showTimes {
				ui.Box().Style(mygostyle.Width(timeW)).Children(func() {
					ui.Dynamic(func() {
						cur := val.Get()
						ui.Text(formatScrubSeconds(cur)).
							Style(append(timeStyle, mygostyle.TextAlign(mygostyle.End))...)
					})
				})
			}

			track := ui.SliderBase(val, 0, duration, ui.SliderOptions{Step: step})
			track.Style(
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(40),
				mygostyle.Height(DetailScrubHitHeight),
				mygostyle.Cursor(mygostyle.CursorPointer),
			)
			if label != "" {
				track.Label(label)
			} else {
				track.Label("Progress")
			}
			if disabled {
				track.Disabled(true)
			} else {
				// External handlers run before the slider's own pointer handling,
				// so dragging is already true when the press sets the preview value.
				track.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						dragging, initial = true, val.Peek()
					case ui.PointerRelease:
						dragging = false
						if next := val.Peek(); next != initial {
							opts.fireActionArg(n.OnChangeID, max(0.0, min(duration, next)))
						}
					case ui.PointerCancel:
						dragging = false
						val.Set(initial)
					}
				}).OnChange(func() {
					if !dragging {
						opts.fireActionArg(n.OnChangeID, max(0.0, min(duration, val.Peek())))
					}
				})
			}
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				active := p.Hovered() || dragging
				thick := DetailScrubTrackHeight
				if active {
					thick = DetailScrubTrackActive
				}
				ty := r.Y + (r.H-thick)/2
				p.Fill(ui.Rect{X: r.X, Y: ty, W: r.W, H: thick}, baseTh.SurfaceSubtle, thick/2)
				frac := float32(0)
				if duration > 0 {
					frac = clampF(float32(val.Peek()/duration), 0, 1)
				}
				if buffered > 0 {
					bw := r.W * float32(min(buffered, duration)/duration)
					p.Fill(ui.Rect{X: r.X, Y: ty, W: bw, H: thick}, baseTh.Accent.Alpha(0.22), thick/2)
				}
				fw := r.W * frac
				if fw > 0 {
					p.Fill(ui.Rect{X: r.X, Y: ty, W: fw, H: thick}, baseTh.Accent, thick/2)
				}
				if active {
					kn := DetailScrubKnobSize
					kx := r.X + fw - kn/2
					if kx < r.X {
						kx = r.X
					}
					if kx > r.X+r.W-kn {
						kx = r.X + r.W - kn
					}
					knobRect := ui.Rect{X: kx, Y: r.Y + (r.H-kn)/2, W: kn, H: kn}
					p.Shadow(knobRect, kn/2, 0, 1, 3, 0, mygostyle.RGBA(0, 0, 0, 0.28))
					p.Fill(knobRect, baseTh.Accent, kn/2)
				}
			})
			ui.Effect(func() {
				val.Get()
				track.Repaint()
			})

			if showTimes {
				ui.Box().Style(mygostyle.Width(timeW)).Children(func() {
					if showRemaining {
						ui.Dynamic(func() {
							rest := duration - val.Get()
							if rest < 0 {
								rest = 0
							}
							ui.Text("-"+formatScrubSeconds(rest)).
								Style(append(timeStyle, mygostyle.TextAlign(mygostyle.Start))...)
						})
					} else {
						ui.Text(formatScrubSeconds(duration)).
							Style(append(timeStyle, mygostyle.TextAlign(mygostyle.Start))...)
					}
				})
			}
		})
	})
}

// formatScrubSeconds renders a position in seconds as m:ss (h:mm:ss past an
// hour), matching the tabular timecodes on media transport bars.
func formatScrubSeconds(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	return formatMediaDuration(time.Duration(sec * float64(time.Second)))
}

// renderTransport draws the standard media transport row — shuffle, previous,
// play/pause, next, repeat — with the MyGo Music glyph ratios (0.62 / 0.85 /
// 1.25 of the base icon size) and state feedback: shuffle and repeat tint with
// the accent while active and repeat-one swaps its glyph. onAction fires with
// the clicked control's role: "shuffle" | "prev" | "play" | "next" | "repeat".
func renderTransport(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	size := DetailTransportIcon
	if v, ok := PropFloat(props, "size"); ok && v > 0 {
		size = clampF(v, 10, 40)
	}
	playing := propBool(props, "playing", false)
	shuffleOn := propBool(props, "shuffle", false)
	repeatMode := strings.ToLower(strings.TrimSpace(func() string {
		s, _ := PropString(props, "repeat")
		return s
	}()))
	if repeatMode == "" {
		repeatMode = "off"
	}
	disabled := propBool(props, "disabled", false)

	row := ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Gap(DetailTransportGap),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	)
	if key, ok := PropString(props, "key"); ok && key != "" {
		row = row.Key("transport:" + key)
	}

	btn := func(role, a11y, icon string, glyph float32, tint bool) {
		hit := max(glyph+12, DetailTransportMinHit)
		ink := baseTh.TextMuted
		if tint {
			ink = baseTh.Accent
		}
		attrs := []mygostyle.Attr{
			mygostyle.Width(hit), mygostyle.Height(hit),
			mygostyle.Radius(DetailRadiusItem),
			mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Hover(mygostyle.Background(baseTh.SurfaceHover)),
			mygostyle.Pressed(mygostyle.Background(baseTh.SurfacePressed)),
		}
		b := ui.ButtonBase().Style(attrs...).Label(a11y).Tooltip(a11y)
		if disabled {
			b.Disabled(true)
		} else {
			roleCopy := role
			b.OnClick(func() {
				opts.fireActionArg(n.OnClickID, roleCopy)
			})
		}
		b.Children(func() {
			if svg := opts.lookupIcon(icon); svg != nil {
				ui.Icon(svg).Style(mygostyle.FontSize(glyph), mygostyle.TextColor(ink))
			}
		})
	}

	row.Children(func() {
		btn("shuffle", "Shuffle", "shuffle", size*0.62, shuffleOn)
		btn("prev", "Previous", "skip-back", size*0.85, false)
		playIcon, playLabel := "play", "Play"
		if playing {
			playIcon, playLabel = "pause", "Pause"
		}
		btn("play", playLabel, playIcon, size*1.25, false)
		btn("next", "Next", "skip-forward", size*0.85, false)
		repeatIcon := "repeat"
		if repeatMode == "one" {
			repeatIcon = "repeat-1"
		}
		btn("repeat", "Repeat", repeatIcon, size*0.62, repeatMode != "off")
	})
}
