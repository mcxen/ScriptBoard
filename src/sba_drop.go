package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/community"
)

// Drops over the main native window and OS Open With events converge here.
// An event only picks .sba files; other dropped file kinds belong to their own
// controls. Order matters for a batch containing multiple releases of one ID.
func (a *app) bindSBADrop(root ui.Element) {
	if !isMobile() {
		root.OnFileDrop(a.installDroppedSBAs)
	}
}
func sbaDropPaths(paths []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range paths {
		if !strings.EqualFold(filepath.Ext(p), ".sba") || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

const maxLocalSBAArchive = 20 << 20

func readLocalSBA(p string) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("expected an SBA file")
	}
	if st.Size() > maxLocalSBAArchive {
		return nil, fmt.Errorf("SBA file exceeds 20 MiB")
	}
	data, e := io.ReadAll(io.LimitReader(f, maxLocalSBAArchive+1))
	if e != nil {
		return nil, e
	}
	if len(data) > maxLocalSBAArchive {
		return nil, fmt.Errorf("SBA file exceeds 20 MiB")
	}
	return data, nil
}
func (a *app) installDroppedSBAs(paths []string) {
	input := sbaDropPaths(paths)
	if len(input) == 0 {
		return
	}
	run := func() {
		for _, p := range input {
			raw, e := readLocalSBA(p)
			id := ""
			if e == nil {
				var b community.WidgetBundle
				b, e = community.ReadPackagePresentation(raw, false)
				if e == nil && b.Detail.SBA == nil {
					e = fmt.Errorf("expected a versioned SBA package")
				}
				if e == nil {
					id = b.Detail.Manifest.ID
				}
			}
			finish := func() {
				if e == nil {
					e = a.importWidgetZipBytes(raw)
				}
				if e != nil {
					a.pushToast(tr("导入组件包失败：")+e.Error(), filepath.Base(p), "error", "", nil)
					return
				}
				sc, ok := a.installedCommunityScript(id)
				if ok {
					a.pushToast(tr("已从组件包导入并安装"), sc.Name, "success", tr("查看"), func() { a.router.Push("/edit/" + sc.ID) })
				} else {
					a.pushToast(tr("已从组件包导入并安装"), filepath.Base(p), "success", "", nil)
				}
			}
			if a.win == nil {
				finish()
			} else {
				a.post(finish)
			}
		}
	}
	if a.win == nil {
		run()
	} else {
		go run()
	}
}
