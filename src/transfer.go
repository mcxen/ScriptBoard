package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// shareFormat tags the JSON a script is exported as, so that it can be
// recognised when it is imported again.
const shareFormat = "scriptboard/1"

// shareDoc is a script as it is shared: as JSON, in a file, a message or on
// the community.
type shareDoc struct {
	Format string `json:"format"`
	Name   string `json:"name"`
	Icon   string `json:"icon,omitempty"`
	Source string `json:"source"`
}

// exportScript returns sc as shareable JSON (or raw XML for .bar components).
func exportScript(sc store.Script) string {
	if sc.IsBar() {
		return sc.Source
	}
	doc := shareDoc{Format: shareFormat, Name: sc.Name, Source: sc.Source}
	if s, err := engine.Compile(sc.Name, sc.Source); err == nil {
		doc.Icon = s.Meta.Icon
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return string(b)
}

// parseScript reads a script from text: either the JSON of exportScript, or
// the bare source of an ES module. The source must compile and export meta().
func parseScript(text string) (store.Script, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return store.Script{}, errors.New(tr("没有内容"))
	}
	var src, name string
	if strings.HasPrefix(text, "{") {
		var doc shareDoc
		if err := json.Unmarshal([]byte(text), &doc); err != nil {
			return store.Script{}, fmt.Errorf(tr("JSON 格式不对：%w"), err)
		}
		src, name = doc.Source, doc.Name
	} else {
		src = text
	}
	s, err := engine.Compile(name, src)
	if err != nil {
		return store.Script{}, fmt.Errorf(tr("脚本无法运行：%w"), err)
	}
	if name == "" {
		name = s.Meta.Name
	}
	if name == "" {
		name = tr("导入的脚本")
	}
	return store.Script{Name: name, Source: src, Home: true}, nil
}

// importText saves the script in text as the user's own new script and opens it
// in the editor. It reports the problem instead when the text is not a script.
func (a *app) importText(text string) error {
	return a.importScript(text, store.OriginUser, "")
}

// importScript is importText for a script of a known origin: one downloaded
// from the community is kept with its community id.
func (a *app) importScript(text, origin, communityID string) error {
	fromHome := a.router.Path() == "/"
	if bar.IsBarSource(text) {
		sc, err := a.importBarComponent(text, origin, communityID, isMobile())
		if err != nil {
			return err
		}
		a.syncBarMenuBar()
		if sc.Home && a.supportsCard(sc) {
			a.syncScriptToActiveCustomView(sc.ID)
		}
		if fromHome {
			a.pushToast(tr("已导入"), "", "success", "", nil)
		} else {
			a.status = tr("已导入")
		}
		if strings.HasPrefix(a.router.Path(), "/edit") || !a.supported(sc) {
			a.openEditor(sc.ID)
			a.editorRouteID = sc.ID
			a.router.Push("/edit/" + sc.ID)
		} else {
			a.router.Push("/bar/" + sc.ID)
		}
		return nil
	}
	sc, err := parseScript(text)
	if err != nil {
		return err
	}
	sc.ID = fmt.Sprintf("import-%d", a.now().UnixNano())
	sc.Origin, sc.CommunityID = origin, communityID
	resolved := a.specOf(sc)
	sc.Home = !resolved.MenuOnly
	if resolved.MenuOnly && !isMobile() && a.supported(sc) {
		settings := a.set
		settings.SetPlacement(sc.ID, false, store.BarPlacement{Enabled: true, MenuBar: true})
		if err := a.store.SaveComponent(sc, &settings); err != nil {
			return err
		}
		a.set = settings
		a.syncMenuBar()
	} else if err := a.store.SaveScript(sc); err != nil {
		return err
	}
	if sc.Home && a.supportsCard(sc) {
		a.syncScriptToActiveCustomView(sc.ID)
	}
	a.editorID = ""
	a.openEditor(sc.ID)
	if fromHome {
		a.pushToast(tr("已导入"), "", "success", "", nil)
	} else {
		a.status = tr("已导入")
	}
	if resolved.MenuOnly && !strings.HasPrefix(a.router.Path(), "/edit") && a.supported(sc) {
		a.selectBarComponent(sc.ID)
		a.router.Push("/bar/" + sc.ID)
	} else if a.compact || strings.HasPrefix(a.router.Path(), "/edit") {
		a.editorRouteID = sc.ID
		a.router.Push("/edit/" + sc.ID)
	}
	return nil
}

// transferPanel shows the import or export form under the editor's header,
// when one is open.
func (a *app) transferPanel() {
	p := pal()
	if a.panel == "" {
		return
	}
	ui.Column().Style(style.Padding(14), style.Gap(10), style.Radius(radControl+2), style.Background(p.chip)).Children(func() {
		if a.panel == "import" {
			ui.Text(tr("导入脚本")).Style(style.FontWeight(style.Bold))
			hint(tr("粘贴脚本：JSON（导出的格式）或 ES 模块源码"))
			textArea(&a.transferText, "", 8).
				Capitalize(ui.CapitalizeNone).
				Autocorrect(false).
				Style(style.Font("monospace"), style.FontSize(fsSmall))
			if a.transferErr != "" {
				ui.Text(a.transferErr).Style(style.FontSize(fsSmall), style.TextColor(p.up))
			}
			ui.Row().Style(style.Gap(8)).Children(func() {
				primaryBtn(tr("导入")).OnClick(func() {
					if err := a.importText(a.transferText); err != nil {
						a.transferErr = err.Error()
					} else {
						a.transferErr = ""
						a.transferText = ""
						a.panel = ""
					}
					a.bump()
				})
				btn(tr("关闭")).OnClick(func() {
					a.panel = ""
					a.transferErr = ""
					a.bump()
				})
			})
			return
		}
		ui.Text(tr("导出脚本")).Style(style.FontWeight(style.Bold))
		hint(tr("复制后发给别人，或粘贴到「导入」里"))
		textArea(&a.transferText, "", 8).
			Capitalize(ui.CapitalizeNone).
			Autocorrect(false).
			Style(style.Font("monospace"), style.FontSize(fsSmall))
		ui.Row().Style(style.Gap(8)).Children(func() {
			if isMobile() {
				btn(tr("分享")).OnClick(func() {
					a.shareContent(mygo.ShareOptions{Text: a.transferText}, "")
				})
			}
			btn(tr("关闭")).OnClick(func() {
				a.panel = ""
				a.bump()
			})
		})
	})
}
