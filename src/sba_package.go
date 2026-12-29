package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"scriptboard/src/internal/community"
	"scriptboard/src/internal/store"
)

// The same extension dispatch is used by the actual save dialog and the
// offline import/export integration test.
func encodeComponentFile(filename string, b community.WidgetBundle) ([]byte, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".sba":
		// A catalog can advertise remote images which haven't been downloaded.
		// Only list files actually included when wrapping that old catalog record.
		if b.Detail.SBA == nil {
			if len(b.PreviewLight) == 0 {
				b.Detail.Manifest.Preview = ""
			}
			if len(b.PreviewDark) == 0 {
				b.Detail.Manifest.PreviewDark = ""
			}
		}
		return community.PackSBA(b)
	case ".zip", ".sbwidget":
		if b.Detail.Manifest.Kind == "table" {
			return nil, errors.New("table templates require .sba")
		}
		return community.PackWidgetZip(b)
	default:
		return nil, fmt.Errorf("unknown component file extension %q", filepath.Ext(filename))
	}
}

// A table is a local data object, not executable JS. Do not run it through
// the script compiler or overwrite a user's rows/binding on an update.
func (a *app) installSBATable(d community.WidgetDetail, archiveRef string) error {
	if d.SBA == nil {
		return errors.New("table templates require SBA v1")
	}
	t, e := community.ReadTableTemplate(d.Source)
	if e != nil {
		return e
	}
	m := d.Manifest
	sc, exists := a.installedCommunityScript(m.ID)
	if exists {
		if !sc.IsTable() || sc.Table == nil {
			return errors.New("the installed component is not a table")
		}
		if !community.SameColumns(sc.Table.Columns, t.Columns) {
			if len(sc.Table.Rows) > 0 || sc.Table.Metric != "" {
				return errors.New("table columns changed; the installed table and its data were kept")
			}
			tbl := sc.Table.Clone()
			tbl.Columns = t.Columns
			sc.Table = tbl
		}
	} else {
		id := "community-table-" + m.ID
		if _, taken := a.store.Script(id); taken {
			return errors.New("local table id already exists")
		}
		sc = store.Script{ID: id, Name: m.Name, Kind: store.KindTable, Table: &store.Table{Columns: t.Columns}, Home: true, Origin: store.OriginCommunity, CommunityID: m.ID}
	}
	defer a.dropUnreferencedSBA(sc.SBAPrevious)
	advanceSBAArchive(&sc, archiveRef)
	sc.CommunityVersion = m.Version
	sc.CommunitySHA256 = sourceSHA256(d.Source)
	if a.now != nil {
		sc.CommunityUpdatedAt = a.now().Unix()
	}
	if e = a.store.SaveScript(sc); e != nil {
		return e
	}
	a.bump()
	return nil
}
