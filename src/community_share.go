package main

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/barui"
	"scriptboard/src/internal/community"
)

var sharedID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,47}$`)

func widgetShareURL(id string) string {
	if id == "publish" || !sharedID.MatchString(id) {
		return ""
	}
	return community.OfficialRepoURL + "/blob/main/share/" + id + ".md"
}

func sharedWidgetID(raw string) string {
	id, ok := strings.CutPrefix(raw, "scriptboard://widget/")
	if !ok || widgetShareURL(id) == "" {
		return ""
	}
	return id
}

func (a *app) canShareWidget(id string) bool {
	if widgetShareURL(id) == "" {
		return false
	}
	base := strings.TrimRight(a.effectiveCommunityURL(), "/")
	return base == community.DefaultBaseURL || base == community.OfficialRepoURL
}

func (a *app) openWidgetLink(raw string) {
	id := sharedWidgetID(raw)
	if id == "" {
		return
	}
	if a.win != nil && !isMobile() {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.showWindow()
	}
	if !a.canShareWidget(id) {
		a.pushToast(tr("请先切换到官方社区源"), "", "info", "", nil)
		a.bump()
		return
	}
	a.comm.shareOpen = false
	a.fetchCommunityDetail(id, true)
	a.router.Push("/community/" + id)
	a.bump()
}

func (a *app) widgetShareMenuItem(id string, closeMenu func()) {
	if a.canShareWidget(id) {
		paperMenuRow("", lucideShare2(), tr("分享组件"), false, false).OnClick(func() {
			closeMenu()
			a.shareInstalledWidget(id)
		})
	}
}

func (a *app) shareInstalledWidget(id string) {
	widget, ok := a.findCommunityWidget(id)
	if !ok {
		widget = community.Widget{ID: id, Name: id}
	}
	a.showWidgetShare(widget)
}

func (a *app) showWidgetShare(widget community.Widget) {
	if !a.canShareWidget(widget.ID) {
		return
	}
	a.comm.sharedWidget = widget
	a.comm.shareOpen = true
	a.bump()
}

func (a *app) widgetShareDialog(compact bool) {
	widget := a.comm.sharedWidget
	if !a.comm.shareOpen || !a.canShareWidget(widget.ID) {
		return
	}
	link := widgetShareURL(widget.ID)
	caption := strings.TrimSpace(widget.Name + " · ScriptBoard\n" + widget.Description)
	closeDialog := func() {
		a.comm.shareOpen = false
		a.bump()
	}
	copyValue := func(value string) {
		copyText(value)
		a.pushToast(tr("已复制到剪贴板"), "", "success", "", nil)
		closeDialog()
	}
	paperModal(&a.comm.shareOpen, closeDialog, 392, 0, tr("分享组件"), compact, func(_ ui.Element) {
		ui.ScrollView().Style(s.Width(s.Fill), s.Padding(18), s.Gap(12), s.Align(s.Center), s.Shrink(1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Icon(lucideShare2()).Style(s.FontSize(16), s.TextColor(pal().accent))
				ui.Text(widget.Name).Style(s.FontWeight(600), s.FontSize(fsHeading), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				toolbarIconBtn("share-close", "x", tr("关闭"), false, false).OnClick(closeDialog)
			})
			barui.RenderNode(&bar.Node{Type: "QRCode", Props: map[string]any{
				"value": link, "size": 180.0, "quietZone": 4.0, "radius": 8.0, "ec": "M",
			}}, barui.ThemeFor(pal().dark, false), barui.RenderOptions{})
			ui.Text("GitHub  ·  ScriptBoard-Market  /  "+widget.ID).Style(s.FontSize(fsSmall), s.TextColor(pal().muted), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(s.Percent(100)))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				primaryBtn(tr("复制链接")).Style(s.Grow(1)).OnClick(func() { copyValue(link) })
				btn(tr("复制文案")).Style(s.Grow(1)).OnClick(func() { copyValue(caption + "\n" + link) })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				btn(tr("保存海报")).Style(s.Grow(1)).OnClick(func() {
					closeDialog()
					if isMobile() {
						_ = mygo.Shell.OpenExternal(widgetPosterURL(widget.ID))
					} else {
						a.saveWidgetPoster(widget.ID)
					}
				})
				btn(tr("打开分享页")).Style(s.Grow(1)).OnClick(func() { _ = mygo.Shell.OpenExternal(link) })
			})
			if isMobile() {
				btn(tr("系统分享")).Style(s.Width(s.Fill)).OnClick(func() {
					a.shareContent(mygo.ShareOptions{Text: caption, URL: link}, "")
				})
			}
		})
	})
}

func widgetPosterURL(id string) string {
	return community.StaticAssetsURL + "/w/" + id + "/poster.png"
}

func (a *app) saveWidgetPoster(id string) {
	if a.communityOfflineBlocked() {
		a.pushToast(tr("离线模式"), "", "info", "", nil)
		a.bump()
		return
	}
	title := tr("保存海报")
	client := a.communityClient()
	a.background(func() (string, error) {
		if isMobile() {
			data, err := client.FetchBytes(context.Background(), widgetPosterURL(id))
			if err != nil {
				return "", err
			}
			if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
				return "", err
			}
			saved, err := saveDialogBytes(mygo.SaveDialogOptions{Title: title, DefaultPath: id + ".png"}, data)
			if err != nil || saved == "" {
				return "", err
			}
			return filepath.Base(saved), nil
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: title, DefaultPath: id + ".png"})
		if err != nil || path == "" {
			return "", err
		}
		if filepath.Ext(path) == "" {
			path += ".png"
		}
		data, err := client.FetchBytes(context.Background(), widgetPosterURL(id))
		if err != nil {
			return "", err
		}
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", err
		}
		return filepath.Base(path), os.WriteFile(path, data, 0o644)
	}, func(file string, err error) {
		if err != nil {
			a.pushToast(tr("保存失败：")+err.Error(), "", "error", "", nil)
		} else if file != "" {
			a.pushToast(tr("已保存海报"), file, "success", "", nil)
		}
	})
}
