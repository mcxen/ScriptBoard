// Package sbadb implements the optional sqlite-kv.v1 state store. It is not a
// SQL interpreter for plugins: every statement is host-owned. Widget state is
// stored in an ordinary SQLite 3 file outside the distributable archive.
package sbadb

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"unsafe"
)

type api struct {
	open     func(string, *uintptr, int32, uintptr) int32
	close    func(uintptr) int32
	prepare  func(uintptr, string, int32, *uintptr, uintptr) int32
	step     func(uintptr) int32
	finalize func(uintptr) int32
	bindText func(uintptr, int32, string, int32, uintptr) int32
	colBytes func(uintptr, int32) int32
	colText  func(uintptr, int32) *byte
	message  func(uintptr) string
	timeout  func(uintptr, int32) int32
}

var driver = sync.OnceValues(platformDriver)

func Available() error { _, e := driver(); return e }

type conn struct {
	*api
	h uintptr
}

const row, done = 100, 101

func (c conn) err(rc int32) error {
	if rc == 0 {
		return nil
	}
	return fmt.Errorf("SBA SQLite %d: %s", rc, c.message(c.h))
}
func (c conn) statement(query string, args []string, read func(uintptr) error) error {
	var s uintptr
	if rc := c.prepare(c.h, query, -1, &s, 0); rc != 0 {
		return c.err(rc)
	}
	defer c.finalize(s)
	for i, v := range args {
		// SQLite copies each string before the call returns (SQLITE_TRANSIENT).
		if rc := c.bindText(s, int32(i+1), v, int32(len(v)), ^uintptr(0)); rc != 0 {
			return c.err(rc)
		}
	}
	for {
		switch rc := c.step(s); rc {
		case done:
			return nil
		case row:
			if read != nil {
				if e := read(s); e != nil {
					return e
				}
			}
		default:
			return c.err(rc)
		}
	}
}
func (c conn) text(s uintptr, index int32) string {
	p := c.colText(s, index)
	n := c.colBytes(s, index)
	if p == nil || n <= 0 {
		return ""
	}
	return string(unsafe.Slice(p, int(n)))
}

type Store struct{ path string }

func (s *Store) with(fn func(conn) error) error {
	d, e := driver()
	if e != nil {
		return e
	}
	var h uintptr
	rc := d.open(s.path, &h, 2|4, 0) // READWRITE | CREATE
	if h == 0 {
		return fmt.Errorf("SBA SQLite could not open state (%d)", rc)
	}
	c := conn{d, h}
	defer d.close(h)
	if e = c.err(rc); e != nil {
		return e
	}
	if e = c.err(d.timeout(h, 1000)); e != nil {
		return e
	}
	return fn(c)
}
func Open(path string, initial func() (map[string]string, error)) (*Store, error) {
	s, _, e := openState(path, initial, false)
	return s, e
}

// OpenAndLoad returns an existing store and its state on one connection. Normal
// startup only reads; the exclusive initialization transaction is for a new DB.
func OpenAndLoad(path string, initial func() (map[string]string, error)) (*Store, map[string]string, error) {
	return openState(path, initial, true)
}
func openState(path string, initial func() (map[string]string, error), wantRows bool) (*Store, map[string]string, error) {
	if e := Available(); e != nil {
		return nil, nil, e
	}
	if path == "" {
		return nil, nil, errors.New("missing component state path")
	}
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return nil, nil, e
	}
	s := &Store{path}
	var items map[string]string
	e := s.with(func(c conn) error {
		v, e := c.schemaVersion()
		if e != nil {
			return e
		}
		switch v {
		case "0":
			if e = c.initialize(initial); e != nil {
				return e
			}
		case "1":
		default:
			return fmt.Errorf("unsupported local SBA SQLite data version %s", v)
		}
		if wantRows {
			items, e = c.load()
		}
		return e
	})
	if e != nil {
		return nil, nil, e
	}
	return s, items, nil
}
func (c conn) schemaVersion() (string, error) {
	v := ""
	e := c.statement("PRAGMA user_version", nil, func(st uintptr) error { v = c.text(st, 0); return nil })
	return v, e
}
func (c conn) initialize(seed func() (map[string]string, error)) error {
	if e := c.statement("BEGIN IMMEDIATE", nil, nil); e != nil {
		return e
	}
	committed := false
	defer func() {
		if !committed {
			_ = c.statement("ROLLBACK", nil, nil)
		}
	}()
	// A concurrent opener may have finished initialization since our first read.
	version, e := c.schemaVersion()
	if e != nil {
		return e
	}
	switch version {
	case "0":
		if e = c.statement("CREATE TABLE IF NOT EXISTS sba_kv (k TEXT PRIMARY KEY NOT NULL,v TEXT NOT NULL)", nil, nil); e != nil {
			return e
		}
		if seed != nil {
			m, e := seed()
			if e != nil {
				return e
			}
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if e = c.statement("INSERT OR IGNORE INTO sba_kv(k,v) VALUES(?,?)", []string{k, m[k]}, nil); e != nil {
					return e
				}
			}
		}
		if e = c.statement("PRAGMA user_version=1", nil, nil); e != nil {
			return e
		}
	case "1":
	default:
		return fmt.Errorf("unsupported local SBA SQLite data version %s", version)
	}
	if e = c.statement("COMMIT", nil, nil); e != nil {
		return e
	}
	committed = true
	return nil
}
func (c conn) load() (map[string]string, error) {
	m := map[string]string{}
	e := c.statement("SELECT k,v FROM sba_kv", nil, func(st uintptr) error { m[c.text(st, 0)] = c.text(st, 1); return nil })
	return m, e
}
func (s *Store) Load() (map[string]string, error) {
	var m map[string]string
	e := s.with(func(c conn) error { var e error; m, e = c.load(); return e })
	return m, e
}
func (s *Store) Put(k, v string) error {
	return s.with(func(c conn) error {
		return c.statement("INSERT OR REPLACE INTO sba_kv(k,v) VALUES(?,?)", []string{k, v}, nil)
	})
}
func (s *Store) Delete(k string) error {
	return s.with(func(c conn) error { return c.statement("DELETE FROM sba_kv WHERE k=?", []string{k}, nil) })
}
func (s *Store) Clear() error {
	return s.with(func(c conn) error { return c.statement("DELETE FROM sba_kv", nil, nil) })
}
