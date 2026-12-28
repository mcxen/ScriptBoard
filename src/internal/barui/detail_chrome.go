package barui

import (
	"fmt"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/colortheme"
)

type selectionHighlight struct {
	scope, control string
}

func (key selectionHighlight) transition() mygostyle.Attr {
	if key.scope == "" || key.control == "" || ui.Current().Preferences().ReduceMotion {
		return mygostyle.Attr{}
	}
	return ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		Match:        key,
		ScaleContent: true,
	})
}

func (key selectionHighlight) draw(background mygostyle.Color, radius float32) {
	ui.Box().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
		mygostyle.Radius(radius), mygostyle.Background(background),
		mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 1, Blur: 3, Color: mygostyle.RGBA(0, 0, 0, 0.14)}),
		key.transition(),
	)
}

// RenderDetailCapsule renders a pill-shaped capsule (segmented tabs, view
// switcher, or compact status pill) for Detail top or bottom shell chrome.
func RenderDetailCapsule(capSpec *bar.ChromeCapsuleSpec, th Theme, opts RenderOptions, keyPrefix string) {
	if capSpec == nil || (len(capSpec.Items) == 0 && capSpec.Label == "") {
		return
	}
	trayBG := th.SurfaceSubtle
	if th.Dark {
		trayBG = mygostyle.RGBA(255, 255, 255, 0.065)
	} else {
		trayBG = mygostyle.RGBA(24, 23, 21, 0.052)
	}
	ui.Row().Style(
		mygostyle.Padding(2.5),
		mygostyle.Radius(999),
		mygostyle.Gap(2),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Background(trayBG),
		mygostyle.BorderWidth(1),
		mygostyle.BorderColor(th.Border),
		mygostyle.NoShrink(true),
	).Children(func() {
		if capSpec.Label != "" && len(capSpec.Items) == 0 {
			ui.Text(capSpec.Label).Style(
				mygostyle.Padding(3, 10),
				mygostyle.FontSize(11.5),
				mygostyle.FontWeight(550),
				mygostyle.TextColor(th.TextMuted),
				mygostyle.NoWrap(true),
			)
			return
		}
		highlight := selectionHighlight{scope: keyPrefix, control: "capsule"}
		for idx, it := range capSpec.Items {
			it := it
			active := it.Active || (capSpec.Value != "" && it.ID == capSpec.Value)
			clickable := !it.Disabled && (it.ActionID != "" || capSpec.ActionID != "")

			btnAttrs := []mygostyle.Attr{
				mygostyle.Padding(4, 10),
				mygostyle.Radius(999),
				mygostyle.Gap(5),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.NoShrink(true),
			}
			fg := th.TextMuted
			activeBG := th.SurfaceElevated
			if active {
				fg = th.Text
				if it.Tone != "" {
					if tfg, tbg, ok := th.lookupTone(it.Tone); ok {
						activeBG = tbg
						fg = tfg
					}
				}
			} else if clickable {
				btnAttrs = append(btnAttrs,
					mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.Hover(mygostyle.Background(th.SurfaceHover)),
					mygostyle.Pressed(mygostyle.Background(th.SurfacePressed)),
				)
			}
			if it.Disabled {
				btnAttrs = append(btnAttrs, mygostyle.Opacity(0.45))
			}

			btn := ui.ButtonBase().
				Key(fmt.Sprintf("%s-cap-%d-%s", keyPrefix, idx, it.ID)).
				Label(it.Label).
				Disabled(it.Disabled).
				Style(btnAttrs...).Children(func() {
				if active {
					highlight.draw(activeBG, 999)
					highlight = selectionHighlight{}
				}
				if it.Icon != "" {
					if ic := opts.lookupIcon(it.Icon); ic != nil {
						ui.Icon(ic).Style(mygostyle.FontSize(12), mygostyle.TextColor(fg), mygostyle.NoShrink(true))
					}
				}
				if it.Label != "" {
					ui.Text(it.Label).Style(
						mygostyle.FontSize(11.5),
						mygostyle.FontWeight(550),
						mygostyle.TextColor(fg),
						mygostyle.NoWrap(true),
					)
				}
				if it.Badge != "" {
					bfg, bbg := th.toneColors("accent")
					if it.Tone != "" {
						bfg, bbg = th.toneColors(it.Tone)
					}
					ui.Row().Style(
						mygostyle.Padding(1, 5),
						mygostyle.Radius(999),
						mygostyle.Background(bbg),
						mygostyle.NoShrink(true),
					).Children(func() {
						ui.Text(it.Badge).Style(
							mygostyle.FontSize(9.5),
							mygostyle.FontWeight(650),
							mygostyle.FontFeatures("tnum"),
							mygostyle.TextColor(bfg),
							mygostyle.NoWrap(true),
						)
					})
				}
			})
			if clickable {
				btn.OnClick(func() {
					if it.ActionID != "" {
						opts.fireAction(it.ActionID)
					} else if capSpec.ActionID != "" {
						opts.fireActionArg(capSpec.ActionID, it.ID)
					}
				})
			}
		}
	})
}

// RenderDetailChromeActions renders compact shell pill/icon action buttons for
// Detail top bar or bottom floating capsule dock.
func RenderDetailChromeActions(actions []bar.ChromeActionSpec, th Theme, opts RenderOptions, keyPrefix string) {
	if len(actions) == 0 {
		return
	}
	for idx, act := range actions {
		act := act
		clickable := !act.Disabled && act.ActionID != ""
		tone := strings.ToLower(strings.TrimSpace(act.Tone))

		bg := th.SurfaceSubtle
		fg := th.Text
		borderCol := th.Border
		switch tone {
		case "primary":
			bg = th.Accent
			fg = colortheme.OnColor(bg)
			borderCol = bg
		case "accent":
			bg = th.AccentSurface
			fg = th.Accent
			borderCol = th.Accent.Alpha(0.28)
		case "success":
			bg = th.SuccessSurface
			fg = th.Success
			borderCol = th.Success.Alpha(0.28)
		case "warning":
			bg = th.WarningSurface
			fg = th.Warning
			borderCol = th.Warning.Alpha(0.28)
		case "danger":
			bg = th.DangerSurface
			fg = th.Danger
			borderCol = th.Danger.Alpha(0.28)
		default:
			if act.Active {
				bg = th.AccentSurface
				fg = th.Accent
				borderCol = th.Accent.Alpha(0.28)
			}
		}

		iconOnly := act.Label == "" && act.Badge == ""
		attrs := []mygostyle.Attr{
			mygostyle.Radius(999),
			mygostyle.Gap(5),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Background(bg),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(borderCol),
			mygostyle.NoShrink(true),
		}
		if iconOnly {
			attrs = append(attrs, mygostyle.Width(28), mygostyle.Height(28))
		} else {
			attrs = append(attrs, mygostyle.Height(28), mygostyle.Padding(0, 10))
		}
		if clickable {
			hoverBG := th.SurfaceHover
			pressBG := th.SurfacePressed
			if tone == "primary" {
				hoverBG = bg.Alpha(0.90)
				pressBG = bg.Alpha(0.80)
			}
			attrs = append(attrs,
				mygostyle.Cursor(mygostyle.CursorPointer),
				mygostyle.Hover(mygostyle.Background(hoverBG)),
				mygostyle.Pressed(mygostyle.Background(pressBG), mygostyle.Scale(0.97)),
			)
		}
		if act.Disabled {
			attrs = append(attrs, mygostyle.Opacity(0.45))
		}

		btnKey := fmt.Sprintf("%s-act-%d", keyPrefix, idx)
		if act.ID != "" {
			btnKey = keyPrefix + "-act-" + act.ID
		}
		btn := ui.ButtonBase().Key(btnKey).Disabled(act.Disabled).Style(attrs...)
		if act.Tooltip != "" {
			btn = btn.Tooltip(act.Tooltip)
		} else if act.Label != "" {
			btn = btn.Label(act.Label)
		}
		res := btn.Children(func() {
			if act.Icon != "" {
				if ic := opts.lookupIcon(act.Icon); ic != nil {
					ui.Icon(ic).Style(mygostyle.FontSize(12.5), mygostyle.TextColor(fg), mygostyle.NoShrink(true))
				}
			}
			if act.Label != "" {
				ui.Text(act.Label).Style(
					mygostyle.FontSize(11.5),
					mygostyle.FontWeight(600),
					mygostyle.TextColor(fg),
					mygostyle.NoWrap(true),
				)
			}
			if act.Badge != "" {
				ui.Text(act.Badge).Style(
					mygostyle.FontSize(10.5),
					mygostyle.FontWeight(650),
					mygostyle.FontFeatures("tnum"),
					mygostyle.TextColor(fg.Alpha(0.85)),
					mygostyle.NoWrap(true),
				)
			}
		})
		if clickable {
			res.OnClick(func() {
				opts.fireAction(act.ActionID)
			})
		}
	}
}

// RenderDetailBottomDock renders a floating frosted capsule dock anchored at
// the bottom center of a Detail viewport when chrome declares bottom slots.
func RenderDetailBottomDock(chrome *bar.DetailChromeSpec, th Theme, opts RenderOptions, keyPrefix string) {
	if !chrome.HasBottom() {
		return
	}
	dockBG := mygostyle.RGBA(255, 255, 255, 0.92)
	dockBorder := mygostyle.RGBA(28, 25, 23, 0.12)
	dockShadow := mygostyle.BoxShadow{X: 0, Y: 8, Blur: 24, Color: mygostyle.RGBA(0, 0, 0, 0.14)}
	if th.Dark {
		dockBG = mygostyle.RGBA(30, 31, 36, 0.94)
		dockBorder = mygostyle.RGBA(255, 255, 255, 0.14)
		dockShadow = mygostyle.BoxShadow{X: 0, Y: 10, Blur: 28, Color: mygostyle.RGBA(0, 0, 0, 0.45)}
	}

	ui.Row().Style(
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Left(16),
		mygostyle.Right(16),
		mygostyle.Bottom(14),
		mygostyle.Justify(mygostyle.Center),
	).Children(func() {
		ui.Row().Style(
			mygostyle.Padding(5, 8),
			mygostyle.Radius(999),
			mygostyle.Gap(8),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Background(dockBG),
			mygostyle.BorderWidth(1),
			mygostyle.BorderColor(dockBorder),
			mygostyle.Shadow(dockShadow),
		).Children(func() {
			if chrome.BottomStatus != "" {
				ui.Text(chrome.BottomStatus).Style(
					mygostyle.Padding(0, 4, 0, 6),
					mygostyle.FontSize(11.5),
					mygostyle.FontWeight(550),
					mygostyle.FontFeatures("tnum"),
					mygostyle.TextColor(th.TextMuted),
					mygostyle.NoWrap(true),
				)
			}
			if chrome.BottomCapsule != nil {
				RenderDetailCapsule(chrome.BottomCapsule, th, opts, keyPrefix+"-bot")
			}
			if len(chrome.BottomActions) > 0 {
				ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(5), mygostyle.NoShrink(true)).Children(func() {
					RenderDetailChromeActions(chrome.BottomActions, th, opts, keyPrefix+"-bot")
				})
			}
		})
	})
}

// Floating surfaces use platform presence transitions, not timers or invisible
// input shields. Exiting nodes are retired from hit testing by MyGo.
func floatingPanelMotion(key string) mygostyle.Attr {
	if ui.Current().Preferences().ReduceMotion {
		return mygostyle.Attr{}
	}
	return mygostyle.Of(
		ui.Animate(&ui.Transition{
			Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
			ExitDuration: 100 * time.Millisecond, ExitEase: ui.EaseOut,
			Opacity: true, Pose: true,
			Match: floatingMotionKey(key),
		}),
		mygostyle.Enter(mygostyle.Opacity(0), mygostyle.Translate(0, 4)),
		mygostyle.Exit(mygostyle.Opacity(0), mygostyle.Translate(0, 4)),
	)
}

// The native layer removes direct children before playing the root exit;
// put the exit on the complete surface child to keep its contents visible.
func floatingContentExit() mygostyle.Attr {
	if ui.Current().Preferences().ReduceMotion {
		return mygostyle.Attr{}
	}
	return mygostyle.Of(ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:   true, Pose: true,
	}), mygostyle.Exit(mygostyle.Opacity(0), mygostyle.Translate(0, 4)))
}

type floatingMotionKey string

// RenderDetailFloating adds only the actual toolbar and inspector to the hit
// tree, not a full-window transparent shield. The background remains usable.
func RenderDetailFloating(f *bar.FloatingDetailSpec, th Theme, opts RenderOptions, w, h float32, dock bool) {
	if f == nil || f.Menu == nil || w <= 0 || h <= 0 {
		return
	}
	gutter := float32(12)
	if w < 480 {
		gutter = 8
	}
	width := f.Width
	if !(width > 0) {
		width = 284
	}
	width = min(clampF(width, 180, 480), max(float32(1), w-2*gutter))
	reserve := float32(0)
	if dock {
		reserve = 64
	}
	opts.Width = width
	bg := th.SurfaceElevated
	if th.Dark {
		bg = mygostyle.Hex("#252629")
	}
	key := "floating:" + f.Key
	var open *ui.Signal[bool]
	if opts.PopoverState != nil {
		open = opts.PopoverState(opts.pageScrollKey(key))
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	title := f.Title
	if title == "" {
		title = "Menu"
	}
	maxBody := max(float32(1), h-2*gutter-reserve-52)
	maxMenu := max(float32(1), h-2*gutter-reserve-56)
	surface := []mygostyle.Attr{mygostyle.MinWidth(0), mygostyle.Radius(12), mygostyle.BorderWidth(1), mygostyle.BorderColor(th.BorderStrong), mygostyle.Background(bg), mygostyle.Shadow(mygostyle.BoxShadow{Y: 4, Blur: 16, Color: mygostyle.RGBA(0, 0, 0, 0.18)})}
	ui.Column().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(gutter), mygostyle.Right(gutter), mygostyle.Width(width), mygostyle.Gap(6)).Children(func() {
		header := ui.Row().Style(surface...).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(44), mygostyle.Align(mygostyle.Center), mygostyle.Padding(3), mygostyle.Gap(0), mygostyle.Overflow(mygostyle.Clip))
		var trigger ui.Element
		header.Children(func() {
			trigger = ui.ButtonBase().Key(key+":trigger").Label(title).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Height(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8), mygostyle.Padding(0, 9), mygostyle.Radius(7), mygostyle.Hover(mygostyle.Background(th.SurfaceHover))).Children(func() {
				if f.Tone != "" {
					dot, _ := th.toneColors(f.Tone)
					ui.Box().Style(mygostyle.Width(7), mygostyle.Height(7), mygostyle.Radius(4), mygostyle.Background(dot), mygostyle.NoShrink(true))
				}
				ui.Text(title).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.Ellipsis("…"), mygostyle.FontSize(13), mygostyle.FontWeight(600), mygostyle.TextColor(th.Text))
				ui.Icon(DefaultIcon("chevron-down")).Style(
					mygostyle.FontSize(16), mygostyle.TextColor(th.TextMuted), mygostyle.NoShrink(true),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}, Pose: true}),
					mygostyle.Dynamic(func() mygostyle.Attr {
						if open.Get() {
							return mygostyle.Rotate(180)
						}
						return mygostyle.Rotate(0)
					}),
				)
			}).OnClick(func() { open.Set(!open.Peek()) })
			// The host retains field focus state across script snapshots. Use
			// the same mechanism for this focusable toolbar, not an unconditional
			// AutoFocus that would steal focus from the canvas.
			if focus := opts.FieldFocus; focus != nil {
				focusKey := opts.pageScrollKey(key + ":trigger")
				restore := focus.key == focusKey
				trigger.OnFocus(func(active bool) {
					if active {
						focus.key = focusKey
					} else if focus.key == focusKey {
						*focus = FieldFocus{}
					}
				})
				if restore {
					trigger.AutoFocus(ui.FocusOptions{PreventScroll: true})
				}
			}
			if f.Actions != nil {
				ui.Box().Style(mygostyle.Width(1), mygostyle.Height(24), mygostyle.NoShrink(true), mygostyle.Background(th.BorderStrong))
				ui.Row().Style(mygostyle.Padding(0, 2, 0, 3), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center)).Children(func() {
					RenderNode(f.Actions, th, opts)
				})
			}
		})
		ui.PopoverBase(header, open, func(panel ui.Element) {
			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				open.Set(false)
				trigger.Focus(ui.FocusOptions{PreventScroll: true})
			})
			panel.Style(mygostyle.Width(width), floatingPanelMotion(opts.pageScrollKey(key+":surface")), mygostyle.Exit()).Children(func() {
				ui.Column().Style(surface...).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(4), floatingContentExit()).Children(func() {
					ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(maxMenu), mygostyle.MinHeight(0)).Children(func() {
						st := renderState{pal: th.Palette().WithSurface(bg), floatingMenu: true, popoverClose: func() { open.Set(false); trigger.Focus() }}
						renderMenu(f.Menu, th, opts, st)
					})
				})
			})
		}, ui.Placement{Side: ui.SideBottom, Align: mygostyle.End, Offset: 2})
		if f.Inspector != nil {
			ui.Dynamic(func() {
				if open.Get() {
					return
				}
				// Both surfaces are native anchored layers. A child inside the
				// rebuilt snapshot disappears with its parent without exiting;
				// AttachTo preserves only its non-interactive visual exit.
				ui.AttachTo(header, ui.Placement{Side: ui.SideBottom, Align: mygostyle.End, Offset: 6}, func(panel ui.Element) {
					panel.Style(mygostyle.Width(width), floatingPanelMotion(opts.pageScrollKey(key+":surface")), mygostyle.Exit()).Children(func() {
						ui.Column().Style(surface...).Style(mygostyle.Width(mygostyle.Fill), floatingContentExit()).Children(func() {
							el := ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(maxBody), mygostyle.Padding(12), mygostyle.MinHeight(0))
							if opts.ScrollState != nil {
								el = el.TrackScroll(opts.ScrollState(opts.pageScrollKey(key + ":panel:" + asPropStr(f.Inspector.Props["key"]))))
							}
							el.Children(func() {
								panelOpts := opts
								// The generated inspector uses two independent action IDs
								// for the close button and its Escape binding.
								escapeID := f.Inspector.Shortcuts["Escape"]
								closeID := ""
								if len(f.Inspector.Children) > 0 {
									for _, child := range f.Inspector.Children[0].Children {
										if asPropStr(child.Props["key"]) == f.Key+":close" {
											closeID = child.OnClickID
											break
										}
									}
								}
								if escapeID != "" || closeID != "" {
									restore := func(id string) {
										if id == escapeID || id == closeID {
											trigger.Focus(ui.FocusOptions{PreventScroll: true})
										}
									}
									panelOpts.OnAction = func(id string) {
										restore(id)
										opts.fireAction(id)
									}
									panelOpts.OnActionArg = func(id string, arg any) {
										restore(id)
										opts.fireActionArg(id, arg)
									}
								}
								RenderNode(f.Inspector, th, panelOpts)
							})
						})
					})
				})
			})
		}
	})
}
