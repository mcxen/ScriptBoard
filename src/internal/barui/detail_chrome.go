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
