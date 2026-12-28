package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/mirrorcam"
	"scriptboard/src/internal/store"
)

func isBuiltinMirror(script store.Script) bool {
	if runtime.GOOS != "darwin" || script.ID != "sb-mirror" || !script.IsBar() {
		return false
	}
	if script.Source == bar.BuiltinMirrorBar {
		return true
	}
	// Reviewed Market updates of the sb-mirror wrapper evolve version/copy/i18n and
	// would otherwise silently lose the native camera flyout. Allow community
	// packages that still identify as sb-mirror and explicitly declare the
	// camera-preview permission; mirrorFlyout still gates camera startup on the
	// user's explicit a.granted(script, caps.CameraPreview) authorization.
	return script.Origin == store.OriginCommunity &&
		strings.Contains(script.Source, `id="sb-mirror"`) &&
		strings.Contains(script.Source, "<camera-preview")
}

func (a *app) mirrorViewport() barViewport {
	width, height := 400, 320
	switch a.set.ScriptVars["sb-mirror"]["mirrorSize"] {
	case "340x256":
		width, height = 340, 256
	case "480x384":
		width, height = 480, 384
	}
	return barViewport{width: width + 32, height: height + 232, stable: true}
}

type mirrorPosition struct {
	zoom, offsetX, offsetY float64
	mirrored               bool
}

func (position mirrorPosition) move(dx, dy, scale float64) mirrorPosition {
	zoom := min(4, max(1, position.zoom+scale))
	if zoom == 1 && (dx != 0 || dy != 0) {
		zoom = 1.5
	}
	limit := (zoom - 1) / 2
	ratio := zoom / position.zoom
	position.offsetX = min(limit, max(-limit, position.offsetX*ratio+dx))
	position.offsetY = min(limit, max(-limit, position.offsetY*ratio+dy))
	position.zoom = zoom
	return position
}

func mirrorFlyout(closePanel, grantCamera func()) {
	applySkin()
	camera, err := mirrorcam.NewPreview()
	if err != nil {
		camera = nil
	}
	mirrorPanel(camera, closePanel, grantCamera)
}

func mirrorPanel(camera mirrorcam.Preview, closePanel, grantCamera func()) {
	colors := pal()
	initial := mirrorPosition{zoom: 1, mirrored: true}
	position := ui.NewSignal(initial)
	startState := "starting"
	gap := float32(20)
	if camera == nil {
		if grantCamera != nil {
			startState = "permission"
			gap = 10
		} else if closePanel == nil {
			startState = "preview"
			gap = 10
		} else {
			startState = "unavailable"
		}
	}
	status := ui.NewSignal(startState)
	move := func(dx, dy, scale float64) {
		position.Set(position.Peek().move(dx, dy, scale))
	}
	if camera != nil {
		closed := false
		ui.OnCleanup(func() {
			closed = true
			camera.Close()
		})
		camera.Start(func(state string) {
			if !closed {
				status.Set(state)
			}
		}, func(dx, dy, scale float64) {
			if !closed && status.Peek() == "live" {
				move(dx, dy, scale)
			}
		})
		ui.Effect(func() {
			current := position.Get()
			camera.Adjust(current.zoom, current.offsetX, current.offsetY, current.mirrored)
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10, 16, 16, 16), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Height(26), s.Gap(7)).Children(func() {
			widgetIcon("kubai:mirror", 16, colors.text)
			ui.Text(tr("化妆镜")).Style(s.FontSize(14), s.FontWeight(600))
			ui.Spacer()
			ui.Show(func() bool { return status.Get() == "live" }, func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(colors.down))
			})
			hint(tr("仅本机预览"))
			if closePanel != nil {
				ghostIconBtn(icon("x"), tr("关闭"), false).OnClick(closePanel)
			}
		})
		ui.NativeView(camera).Label(tr("镜面")).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Radius(16),
			s.Background(s.Hex("#18181A")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				state := status.Get()
				if state == "live" {
					return
				}
				message := tr("正在打开相机…")
				switch state {
				case "denied":
					message = tr("请在系统设置中允许 ScriptBoard 使用相机，然后重新打开化妆镜。")
				case "permission":
					message = tr("此社区组件需要本机摄像头预览授权。画面只在本机显示，不录制、不保存、不上传。")
				case "unavailable":
					message = tr("相机不可用，请检查连接后重新打开化妆镜。")
				case "preview":
					message = tr("点击菜单栏的镜子图标开启相机")
				}
				ink := s.Hex("#F0EFEA")
				ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Align(s.Center), s.Gap(12)).Children(func() {
					widgetIcon("kubai:scan-face", 38, ink)
					ui.Text(message).Style(s.FontSize(13), s.TextColor(ink), s.TextAlign(s.Center), s.LineHeight(1.45))
					if state == "permission" {
						btn(tr("授权摄像头预览")).OnClick(grantCamera)
					} else if state == "denied" {
						btn(tr("相机权限")).OnClick(func() {
							_ = mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_Camera")
						})
					}
				})
			})
		})
		disabled := func() bool { return status.Get() != "live" && status.Get() != "preview" }
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(gap)).
			OnScroll(func(event ui.ScrollEvent) bool {
				if disabled() || event.DY == 0 {
					return false
				}
				if !event.Momentum {
					move(0, 0, -float64(event.DY)/240)
				}
				return true
			}).Children(func() {
			mirrorRocker(func() {
				mirrorKey("plus", tr("放大"), 40, func() { move(0, 0, 0.5) }).
					Disabled(func() bool { return disabled() || position.Get().zoom >= 4 })
				mirrorSeam()
				mirrorKey("minus", tr("缩小"), 40, func() { move(0, 0, -0.5) }).
					Disabled(func() bool { return disabled() || position.Get().zoom <= 1 })
			})
			mirrorDial(position, move, disabled)
			mirrorRocker(func() {
				mirrorKey("arrow-left-right", tr("水平镜像"), 40, func() {
					current := position.Peek()
					current.mirrored = !current.mirrored
					current.offsetX = -current.offsetX
					position.Set(current)
				}).Style(s.Background(func() s.Color {
					if position.Get().mirrored {
						return mirrorLight.Alpha(0.16)
					}
					return s.Transparent
				})).Disabled(disabled)
				mirrorSeam()
				mirrorKey("rotate-ccw", tr("恢复原始画面"), 40, func() { position.Set(initial) }).Disabled(disabled)
			})
		})
	})
}

var (
	mirrorLight    = s.Hex("#FFFFFF")
	mirrorDark     = s.Hex("#000000")
	mirrorGraphite = ui.LinearGradient{From: s.Hex("#424245"), To: s.Hex("#212124"), Angle: 90}
)

func mirrorRocker(build func()) {
	ui.Column().Style(s.Padding(2), s.Gap(4), s.Align(s.Center), s.Radius(24), ui.GradientFill(mirrorGraphite),
		s.BorderWidth(1), s.BorderColor(s.Hex("#19191B")),
		s.Shadow(s.BoxShadow{Y: 1, Inset: true, Color: mirrorLight.Alpha(0.19)},
			s.BoxShadow{Y: 2, Blur: 4, Color: mirrorDark.Alpha(0.16)})).Children(build)
}

func mirrorSeam() {
	ui.Box().Style(s.Width(24), s.Height(1), s.Background(mirrorDark.Alpha(0.45)),
		s.Shadow(s.BoxShadow{Y: 1, Color: mirrorLight.Alpha(0.09)}))
}

func mirrorKey(symbol, title string, size float32, action func()) ui.Element {
	return ui.ButtonBase().Label(title).Tooltip(title).OnClick(action).Style(
		s.Width(size), s.Height(size), s.Radius(size/2), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(mirrorLight.Alpha(0.12))), s.Pressed(s.Background(mirrorDark.Alpha(0.28))),
	).Children(func() {
		if symbol == "plus" || symbol == "minus" {
			ui.Icon(icon(symbol)).Style(s.FontSize(17), s.TextColor(mirrorLight))
		} else {
			widgetIcon("kubai:"+symbol, 17, s.Hex("#F0EFEA"))
		}
	})
}

func mirrorDial(position *ui.Signal[mirrorPosition], move func(float64, float64, float64), disabled func() bool) {
	const radius = 78
	var lastAngle float64
	var turning bool
	ui.Box().Label(tr("旋转外环或滚动缩放")).Tooltip(tr("旋转外环或滚动缩放")).
		Style(s.Width(radius*2), s.Height(radius*2), s.Radius(radius), s.NoShrink(true),
			s.Background(s.Hex("#131315")), s.Cursor(s.CursorPointer),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 5, Color: mirrorDark.Alpha(0.22)})).
		OnPointer(func(event ui.PointerEvent) {
			if event.Button != 0 || disabled() {
				return
			}
			horizontal, vertical := float64(event.X-radius), float64(event.Y-radius)
			angle := math.Atan2(vertical, horizontal)
			distance := math.Hypot(horizontal, vertical)
			switch event.Kind {
			case ui.PointerPress:
				turning = distance >= 55 && distance <= radius
				lastAngle = angle
			case ui.PointerMove:
				if turning {
					if distance >= 36 {
						delta := math.Remainder(angle-lastAngle, 2*math.Pi)
						move(0, 0, delta*2/math.Pi)
					}
					lastAngle = angle
				}
			case ui.PointerRelease, ui.PointerCancel:
				turning = false
			}
		}).Children(func() {
		ui.DynamicOn(func() float64 { return position.Get().zoom }, func(zoom float64) {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(radius*2), s.Height(radius*2)).
				Draw(func(painter *ui.Painter, bounds ui.Rect) { drawMirrorDial(painter, bounds, zoom) })
		})
		direction := func(symbol, title string, horizontal, vertical float32) {
			mirrorKey(symbol, title, 30, func() {
				move(float64(horizontal)*0.1, float64(vertical)*0.1, 0)
			}).Style(s.Position(s.Absolute), s.Left(63+horizontal*41), s.Top(63+vertical*41)).Disabled(disabled)
		}
		direction("chevron-up", tr("上移画面"), 0, -1)
		direction("chevron-left", tr("左移画面"), -1, 0)
		direction("chevron-right", tr("右移画面"), 1, 0)
		direction("chevron-down", tr("下移画面"), 0, 1)
		ui.ButtonBase().Label(tr("画面居中")).Tooltip(tr("画面居中")).Disabled(disabled).
			Style(s.Position(s.Absolute), s.Left(52), s.Top(52), s.Width(52), s.Height(52), s.Radius(26),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(mirrorLight.Alpha(0.1))), s.Pressed(s.Background(mirrorDark.Alpha(0.2)))).
			OnClick(func() {
				current := position.Peek()
				current.offsetX, current.offsetY = 0, 0
				position.Set(current)
			}).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%.2f×", position.Get().zoom) }).
				Style(s.FontFeatures("tnum"), s.FontSize(12), s.FontWeight(550), s.TextColor(mirrorLight))
		})
	})
}

func drawMirrorDial(painter *ui.Painter, bounds ui.Rect, zoom float64) {
	center := bounds.Center()
	disc := func(radius float32, top, bottom string) {
		box := ui.Rect{X: center.X - radius, Y: center.Y - radius, W: 2 * radius, H: 2 * radius}
		painter.FillGradient(box, ui.LinearGradient{From: s.Hex(top), To: s.Hex(bottom), Angle: 90}, radius)
	}
	disc(77, "#88888C", "#333336")
	disc(76, "#464649", "#232325")
	disc(57, "#101012", "#5D5D60")
	disc(55, "#525255", "#29292C")
	disc(54, "#37373A", "#242426")
	disc(28, "#111113", "#56565A")
	disc(26, "#404044", "#2B2B2E")
	tick := func(angle float64, length, width float32, color s.Color) {
		horizontal, vertical := float32(math.Sin(angle)), -float32(math.Cos(angle))
		painter.Line(center.X+horizontal*(71-length), center.Y+vertical*(71-length),
			center.X+horizontal*71, center.Y+vertical*71, width, color)
	}
	for index := range 60 {
		angle := float64(index) * math.Pi / 30
		if index%5 == 0 {
			tick(angle, 8, 1.5, mirrorLight.Alpha(0.65))
		} else {
			tick(angle, 4, 1, mirrorLight.Alpha(0.32))
		}
	}
	tick((zoom-1)*math.Pi/2, 10, 3, mirrorLight)
}
