package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
)

// Navigation belongs to the host presenting the panel (tray, workbench or
// isolated community preview). Never bind a click to the shared content
// tree itself: the same node can also be an interactive card or detail.
func sbaPanelEntry(snap bar.Snapshot, th barui.Theme, prefix string, open func()) func() {
	if !snap.WantsPanelDetailLink() || open == nil {
		return nil
	}
	return func() {
		label := tr("打开详情页")
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(4, 8, 0, 8), s.Justify(s.End)).Children(func() {
			if isMac() {
				paperToolbarIconBtn(prefix+":open-detail", "maximize-2", label, label).OnClick(open)
				return
			}
			b := ui.ButtonBase().Key(prefix+":open-detail").Label(label).Tooltip(label).
				Style(s.Height(30), s.Padding(0, 7), s.Radius(6), s.Gap(4), s.Align(s.Center),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(th.SurfaceHover)))
			b.Children(func() {
				buttonIcon(b, "maximize-2", 12, th.TextMuted)
				ui.Text(label).Style(s.TextColor(th.TextMuted), s.FontSize(12), s.NoWrap(true))
			}).OnClick(open)
		})
	}
}
