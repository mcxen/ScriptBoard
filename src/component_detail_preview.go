package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Positive values are manual zoom factors. Fit preserves the native window's
// layout. Stretch reflows it at the available size without distorting text.
const (
	detailFit     float32 = 0
	detailStretch float32 = -1
	detailMinZoom float32 = .1
	detailMaxZoom float32 = 2
)

func detailGeometry(w, h, nativeW, nativeH, zoom float32) (width, height, scale float32) {
	if zoom == detailStretch {
		return w, h, 1
	}
	if zoom == detailFit {
		zoom = min(1, w/nativeW, h/nativeH)
	}
	return nativeW, nativeH, zoom
}

// The viewport belongs to this editor (or the community's scratch app).
// Transforms affect the live subtree, including hit testing, without changing
// the component's preferred size or using a second instance for the preview.
func (a *app) detailPreview(frameW, frameH, nativeW, nativeH float32, draw func(w, h float32)) {
	const inset, toolbarH = 10, 36
	if frameW <= 2*inset || frameH <= toolbarH+2*inset {
		return
	}
	if a.stage.detailZoom == nil {
		a.stage.detailZoom = ui.NewSignal(detailFit)
		a.stage.detailPan = ui.NewScrollState()
	}
	mode := a.stage.detailZoom
	p := pal()
	viewH := frameH - toolbarH
	ui.DynamicOn(mode.Get, func(zoom float32) {
		w, h, scale := detailGeometry(frameW-2*inset, viewH-2*inset, nativeW, nativeH, zoom)
		paintW, paintH := w*scale, h*scale
		// Only the painted area should count towards scrollable overflow.
		// Center small pages, but keep the top and left reachable when zoomed.
		ui.ScrollView().Key("detail-canvas").TrackScroll(a.stage.detailPan).Style(s.Overflow(s.ScrollBoth), s.Width(frameW), s.Height(viewH), s.NoShrink(true)).Children(func() {
			ui.Column().Style(s.Width(max(frameW, paintW+2*inset)), s.Height(max(viewH, paintH+2*inset)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Box().Key("detail-page").Label(tr("详情预览")).Style(s.Position(s.Relative), s.Width(paintW), s.Height(paintH), s.Overflow(s.Clip), s.Radius(4)).Children(func() {
					ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(w), s.Height(h), s.Origin(0, 0), s.Scale(scale)).Children(func() {
						draw(w, h)
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(toolbarH), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 7), s.Gap(2), s.Background(p.card)).Children(func() {
			if frameW >= 400 {
				ui.Text(fmt.Sprintf("%.0f × %.0f", w, h)).Style(s.TextColor(p.muted), s.FontSize(fsTiny), s.FontFeatures("tnum"), s.Padding(0, 4))
			}
			ui.Spacer()
			button := func(key, title, tip string, selected bool, value float32) ui.Element {
				fg := p.muted
				b := ui.ButtonBase().Key("detail-"+key).Tooltip(tip).Label(tip).Style(s.Height(26), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 8), s.Radius(radControl), s.Cursor(s.CursorPointer), s.Hover(s.Background(p.hover)))
				if selected {
					fg = p.accent
					b.Style(s.Background(p.accentSoft))
				}
				b.Children(func() {
					ui.Text(title).Style(s.TextColor(fg), s.FontWeight(500), s.FontSize(fsCaption), s.FontFeatures("tnum"), s.NoWrap(true))
				}).OnClick(func() { mode.Set(value) })
				return b
			}
			step := func(dir float32) {
				next := (float32(math.Round(float64(scale*10))) + dir) / 10
				mode.Set(min(detailMaxZoom, max(detailMinZoom, next)))
			}
			stretching := zoom == detailStretch
			actualSelected := !stretching && zoom != detailFit && math.Abs(float64(zoom-1)) < 0.005
			stageIconBtn("detail-out", nil, "minus", tr("缩小预览"), false).Disabled(stretching || scale <= detailMinZoom).OnClick(func() { step(-1) })
			button("actual", fmtScale(scale), tr("实际大小"), actualSelected, 1).Disabled(stretching)
			stageIconBtn("detail-in", nil, "plus", tr("放大预览"), false).Disabled(stretching || scale >= detailMaxZoom).OnClick(func() { step(1) })
			ui.Box().Style(s.Width(1), s.Height(13), s.Background(p.border), s.Margin(0, 4))
			button("fit", tr("适应"), tr("完整显示详情页"), zoom == detailFit, detailFit)
			button("stretch", tr("拉伸"), tr("按预览框宽度重新布局"), stretching, detailStretch)
		})
	})
}
