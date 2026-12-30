package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/sba"
	"scriptboard/src/internal/sbadb"
	"scriptboard/src/internal/store"
)

// These relative content IDs belong to the host's install record (not to its
// live placement settings). Keep the exact, authored package outside the
// evictable market cache; store JSON is the commit point for an upgrade.
func (a *app) sbaArchivePath(ref string) (string, error) {
	if len(ref) != 64 {
		return "", errors.New("invalid installed SBA archive reference")
	}
	if _, err := hex.DecodeString(ref); err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(a.store.Path()), "sba-packages", ref+".sba"), nil
}
func (a *app) sbaArchive(ref string) ([]byte, error) {
	p, err := a.sbaArchivePath(ref)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}
func (a *app) stageSBA(raw []byte) (string, error) {
	ref := sourceSHA256(string(raw))
	p, err := a.sbaArchivePath(ref)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); err == nil {
		return ref, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	dir := filepath.Dir(p)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "pending-")
	if err != nil {
		return "", err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(raw); err != nil {
		f.Close()
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	if err = os.Rename(tmp, p); err != nil {
		return "", err
	}
	return ref, nil
}
func applySBAViews(sc *store.Script, d community.WidgetDetail) {
	sc.SBAWindows, sc.SBAPrimary = "", ""
	if d.SBA != nil {
		listing := d.SBA.Listing()
		if len(listing.Windows) > 0 {
			sc.SBAWindows = sba.WindowSet(strings.Join(listing.Windows, " "))
		}
		sc.SBAPrimary = listing.PrimaryWindow
	}
}

func (a *app) installedSBAMetadata(ref string) (community.SBAContent, bool) {
	if ref == "" {
		return community.SBAContent{}, false
	}
	if a.sbaMetaCache != nil {
		if cached, ok := a.sbaMetaCache[ref]; ok {
			return cached, true
		}
	}
	raw, err := a.sbaArchive(ref)
	if err != nil {
		return community.SBAContent{}, false
	}
	bundle, err := community.ReadPackagePresentation(raw, false)
	if err != nil || bundle.Detail.SBA == nil {
		return community.SBAContent{}, false
	}
	if a.sbaMetaCache == nil {
		a.sbaMetaCache = map[string]community.SBAContent{}
	}
	a.sbaMetaCache[ref] = *bundle.Detail.SBA
	return *bundle.Detail.SBA, true
}

func (a *app) rollbackInstalledSBA(sc store.Script) error {
	if sc.SBAPrevious == "" {
		return errors.New(tr("没有可回退的上一版原包"))
	}
	raw, err := a.sbaArchive(sc.SBAPrevious)
	if err != nil {
		return err
	}
	if err := a.importWidgetZipBytes(raw); err != nil {
		return err
	}
	if updated, ok := a.store.Script(sc.ID); ok {
		if a.draft.ID == sc.ID && !a.draftHasLocalEdits() {
			a.resetEditorBaseline(updated)
			a.closeBarDraftInst()
		}
	}
	a.bump()
	return nil
}

func advanceSBAArchive(sc *store.Script, ref string) {
	if sc.SBAPackage == ref {
		return
	}
	if sc.SBAPackage != "" {
		sc.SBAPrevious = sc.SBAPackage
	}
	sc.SBAPackage = ref
	if sc.SBAPrevious == ref {
		sc.SBAPrevious = ""
	}
}
func (a *app) dropUnreferencedSBA(refs ...string) {
	for _, r := range refs {
		if r == "" {
			continue
		}
		used := false
		for _, s := range a.store.Scripts() {
			if s.SBAPackage == r || s.SBAPrevious == r {
				used = true
				break
			}
		}
		if !used {
			delete(a.sbaMetaCache, r)
			if p, e := a.sbaArchivePath(r); e == nil {
				_ = os.Remove(p)
			}
		}
	}
}
func (a *app) checkInstalledSBASource(sc store.Script) error {
	if sc.SBAPackage == "" || sc.IsTable() {
		return nil
	} // table rows are local data, never executable source
	b, err := a.sbaArchive(sc.SBAPackage)
	if err != nil {
		return fmt.Errorf("read installed SBA before update: %w", err)
	}
	old, err := community.OpenComponentPackage(b)
	if err != nil {
		return err
	}
	// The generator may change between host releases. Compare a lowered
	// model against the installed runtime digest before regenerating it.
	if old.Detail.SBA != nil && old.Detail.SBA.Definition.Provider.Adapter == "model-js" && sc.CommunitySHA256 == sourceSHA256(sc.Source) {
		return nil
	}
	if strings.TrimSpace(old.Detail.Source) != strings.TrimSpace(sc.Source) {
		return errors.New(tr("已安装组件的源码有本地改动；请先备份，未覆盖"))
	}
	return nil
}

func (a *app) installedSBAExportButtons(sc store.Script) {
	if !isMobile() && sc.SBAPackage != "" {
		btn(tr("导出安装时的原包 (.sba)")).OnClick(func() { a.exportInstalledSBA(sc, false) })
	}
	if sc.SBAPrevious != "" {
		if !isMobile() {
			btn(tr("导出上一版原包 (.sba)")).OnClick(func() { a.exportInstalledSBA(sc, true) })
		}
		btn(tr("回退到上一版")).Key("sba-rollback:" + sc.ID).OnClick(func() {
			if err := a.rollbackInstalledSBA(sc); err != nil {
				a.pushToast(tr("回退失败：")+err.Error(), "", "error", "", nil)
				return
			}
			a.pushToast(tr("已回退到上一版"), a.scriptDisplayName(sc), "success", "", nil)
		})
	}
}

// Export a specific installed artifact exactly, even after cache eviction or
// local source edits. Reinstallation uses the normal compatibility checks.
func (a *app) exportInstalledSBA(sc store.Script, previous bool) {
	ref, label := sc.SBAPackage, tr("导出安装时的原包 (.sba)")
	if previous {
		ref = sc.SBAPrevious
		label = tr("导出上一版原包 (.sba)")
	}
	raw, err := a.sbaArchive(ref)
	if err != nil {
		a.pushToast(tr("打包失败：")+err.Error(), "", "error", "", nil)
		return
	}
	base := sc.CommunityID
	if sc.Origin == store.OriginBuiltin {
		base = sc.ID
	}
	if base == "" {
		base = "component"
	}
	if previous {
		base += "-previous"
	}
	go func() {
		p, e := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: label, DefaultPath: base + ".sba", Filters: []mygo.FileFilter{{Name: "ScriptBoard", Extensions: []string{"sba"}}}})
		if e != nil || p == "" {
			return
		}
		if filepath.Ext(p) == "" {
			p += ".sba"
		}
		if e = os.WriteFile(p, raw, 0644); e != nil {
			a.post(func() { a.pushToast(tr("保存组件包失败：")+e.Error(), "", "error", "", nil) })
			return
		}
		a.post(func() { a.pushToast(tr("已导出组件包"), filepath.Base(p), "success", "", nil) })
	}()
}

func wantsSBASQLite(d community.WidgetDetail) (bool, error) {
	if d.SBA == nil || d.SBA.Definition.Storage != sba.SQLiteKV {
		return false, nil
	}
	if err := sbadb.Available(); err != nil {
		return false, fmt.Errorf("sqlite-kv.v1 is not available on this host: %w", err)
	}
	return true, nil
}
func (a *app) componentSQLitePath(id string) string {
	return filepath.Join(a.dataDir, "sba-data", sourceSHA256(id)+".sqlite3")
}
func (a *app) componentSBAStorage(sc store.Script, legacyDir string) (*bar.KVStore, error) {
	if !sc.SBASQLite {
		return nil, nil
	}
	if sc.CommunityID == "" {
		return nil, errors.New("missing stable SBA package id")
	}
	return bar.NewSQLiteKVStore(a.componentSQLitePath(sc.CommunityID), filepath.Join(legacyDir, "storage.json"))
}
