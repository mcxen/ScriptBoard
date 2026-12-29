//go:build windows && (amd64 || arm64)

package sbadb

import "golang.org/x/sys/windows"

func systemSQLite() (func(string) (uintptr, error), error) {
	d := windows.NewLazySystemDLL("winsqlite3.dll")
	if e := d.Load(); e != nil {
		return nil, e
	}
	return func(n string) (uintptr, error) {
		p := d.NewProc(n)
		if e := p.Find(); e != nil {
			return 0, e
		}
		return p.Addr(), nil
	}, nil
}
