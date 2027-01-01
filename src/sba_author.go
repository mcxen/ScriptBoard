package main

import (
	"fmt"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/store"
)

// The starter authors the card once. Detail reflows that same card; only
// the panel adds different controls. Module source stays directly editable.
const sbaStarter = `export default {
  render(env) {
    const copy = {
      zh: ["计数器", "打开详情"], en: ["Counter", "Open details"],
      ja: ["カウンター", "詳細を開く"], ru: ["Счётчик", "Открыть подробнее"]
    };
    const [title, open] = copy[env.lang] || copy.en;
    const count = Number(localStorage.getItem("count") || 0);
    const increment = () => localStorage.setItem("count", String(count + 1));
    const card = h("Summary", {title, big: String(count)});
    return {
      title, big: count, card,
      panel: h("Column", {preferredWidth: 352, padding: 16, gap: 10},
        card,
        h("Row", {gap: 8},
          h("Button", {onClick: increment}, "+1"),
          h("Button", {onClick: () => $metrix.openDetail()}, open)))
    };
  }
};`

func (a *app) newSBADraft() {
	id := fmt.Sprintf("sba-%d", a.now().UnixNano())
	m := sba.Module{ID: id, Name: tr("新建组件"), Version: "1.0.0", Definition: sba.Native("sba", "component.js")}
	source, err := m.Source(sbaStarter)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.closeBarDraftInst()
	a.editorID, a.editorRouteID = id, id
	a.draft = store.Script{ID: id, Name: m.Name, Kind: store.KindBar, Origin: store.OriginUser, Home: true, Source: source, SBAWindows: m.Definition.WindowSet()}
	a.editorBase = store.Script{}
	a.stage = componentEditorStage{id: id, lastSurface: "home"}
	a.editMode, a.barDetailTab = 0, 0
	a.status = tr("未保存")
	a.resetCookieEditor(id)
	a.afterOpenTable()
}

// Preserve any authored previews, metadata and documentation when exporting
// an edited installation. Its original archive remains available separately.
func (a *app) moduleArchive(sc store.Script) ([]byte, error) {
	m, body, err := sba.ParseModule(sc.Source)
	if err != nil {
		return nil, err
	}
	var b community.WidgetBundle
	if sc.SBAPackage != "" {
		raw, err := a.sbaArchive(sc.SBAPackage)
		if err != nil {
			return nil, err
		}
		b, err = community.OpenComponentPackage(raw)
		if err != nil {
			return nil, err
		}
	}
	if b.Detail.SBA == nil {
		b.Detail.SBA = &community.SBAContent{Manifest: community.SBAManifest{Format: sba.Format, FormatVersion: sba.Version, Entry: sba.ModelFile, HostAPI: community.RuntimeAPI{Min: 1}}}
	}
	c := b.Detail.SBA
	if c.ProviderSource != body || c.Manifest.Name != sc.Name {
		c.Manifest.Source = nil
	}
	c.Definition, c.ProviderSource = m.Definition, body
	c.Manifest.ID, c.Manifest.Name, c.Manifest.Version = m.ID, sc.Name, m.Version
	c.Manifest.SHA256 = sourceSHA256(body)
	return community.PackSBA(b)
}
