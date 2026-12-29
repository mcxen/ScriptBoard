//go:build ((linux && !android) || (darwin && !ios)) && (amd64 || arm64)

package sbadb

import (
	"fmt"
	"github.com/ebitengine/purego"
	"runtime"
)

func systemSQLite() (func(string) (uintptr, error), error) {
	name := "libsqlite3.so.0"
	if runtime.GOOS == "darwin" {
		name = "/usr/lib/libsqlite3.dylib"
	}
	h, e := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if e != nil {
		return nil, fmt.Errorf("optional system SQLite unavailable: %w", e)
	}
	return func(s string) (uintptr, error) { return purego.Dlsym(h, s) }, nil
}
