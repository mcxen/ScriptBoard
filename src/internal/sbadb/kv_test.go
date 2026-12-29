package sbadb

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSBASQLitePersistIsolationAndMigration(t *testing.T) {
	if err := Available(); err != nil {
		t.Skipf("optional system SQLite missing: %v", err)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "a.sqlite3")
	n := 0
	seed := func() (map[string]string, error) { n++; return map[string]string{"seed": "历史", "x": "old"}, nil }
	a, e := Open(p, seed)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(p)
	if e != nil || !bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
		t.Fatal("not a real SQLite file", e)
	}
	if e = a.Put("x", "new\x00value 水"); e != nil {
		t.Fatal(e)
	}
	if e = a.Put("zero", ""); e != nil {
		t.Fatal(e)
	}
	again, e := Open(p, seed)
	if e != nil || n != 1 {
		t.Fatalf("seed repeated: %d %v", n, e)
	}
	m, e := again.Load()
	if e != nil || len(m) != 3 || m["x"] != "new\x00value 水" || m["seed"] != "历史" {
		t.Fatalf("incorrect state %#v, %v", m, e)
	}
	b, e := Open(filepath.Join(dir, "b.sqlite3"), nil)
	if e != nil {
		t.Fatal(e)
	}
	other, e := b.Load()
	if e != nil || len(other) != 0 {
		t.Fatal("component B received A's data")
	}
	if e = again.Delete("x"); e != nil {
		t.Fatal(e)
	}
	if e = again.Clear(); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(p, seed)
	if e != nil {
		t.Fatal(e)
	}
	m, e = reopened.Load()
	if e != nil || len(m) != 0 || n != 1 {
		t.Fatal("cleared DB unexpectedly reseeded", e, m, n)
	}
}
func TestSBASQLiteMigrationFailureLeavesRetryableFile(t *testing.T) {
	if err := Available(); err != nil {
		t.Skipf("optional system SQLite missing: %v", err)
	}
	p := filepath.Join(t.TempDir(), "db.sqlite3")
	if _, e := Open(p, func() (map[string]string, error) { return nil, errors.New("invalid synthetic legacy state") }); e == nil {
		t.Fatal("accepted incomplete migration")
	}
	db, e := Open(p, func() (map[string]string, error) { return map[string]string{"recovered": "yes"}, nil })
	if e != nil {
		t.Fatal(e)
	}
	m, e := db.Load()
	if e != nil || m["recovered"] != "yes" {
		t.Fatal("failed transaction incorrectly committed", m, e)
	}
}

// A normal reader can proceed while another connection holds a reserved
// write lock. The previous unconditional BEGIN IMMEDIATE would time out.
func TestSBASQLiteReopenDoesNotTakeWriteLock(t *testing.T) {
	if err := Available(); err != nil {
		t.Skipf("optional system SQLite missing: %v", err)
	}
	p := filepath.Join(t.TempDir(), "warm.sqlite3")
	db, e := Open(p, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.Put("current", "ready"); e != nil {
		t.Fatal(e)
	}
	e = db.with(func(c conn) error {
		if e := c.statement("BEGIN IMMEDIATE", nil, nil); e != nil {
			return e
		}
		defer c.statement("ROLLBACK", nil, nil)
		_, items, e := OpenAndLoad(p, func() (map[string]string, error) { return nil, errors.New("unexpected reseed") })
		if e != nil {
			return e
		}
		if items["current"] != "ready" {
			return errors.New("reader lost existing value")
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
}
