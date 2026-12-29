//go:build ((linux && !android) || (darwin && !ios) || windows) && (amd64 || arm64)

package sbadb

import "github.com/ebitengine/purego"

func platformDriver() (*api, error) {
	find, e := systemSQLite()
	if e != nil {
		return nil, e
	}
	d := &api{}
	for _, b := range []struct {
		name string
		fn   any
	}{
		{"sqlite3_open_v2", &d.open}, {"sqlite3_close", &d.close}, {"sqlite3_prepare_v2", &d.prepare}, {"sqlite3_step", &d.step},
		{"sqlite3_finalize", &d.finalize}, {"sqlite3_bind_text", &d.bindText}, {"sqlite3_column_bytes", &d.colBytes},
		{"sqlite3_column_text", &d.colText}, {"sqlite3_errmsg", &d.message}, {"sqlite3_busy_timeout", &d.timeout},
	} {
		p, e := find(b.name)
		if e != nil {
			return nil, e
		}
		purego.RegisterFunc(b.fn, p)
	}
	return d, nil
}
