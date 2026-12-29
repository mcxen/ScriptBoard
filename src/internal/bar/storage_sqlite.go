package bar

import (
	"scriptboard/src/internal/sbadb"
)

// NewSQLiteKVStore binds the existing $metrix.storage/localStorage API to an
// opt-in component-specific SQLite file. Legacy JSON is copied once, inside
// the first DB transaction; the old file is never modified or exported.
func NewSQLiteKVStore(dbPath, legacyPath string) (*KVStore, error) {
	db, err := sbadb.Open(dbPath, func() (map[string]string, error) {
		old, e := NewKVStore(legacyPath)
		if e != nil {
			return nil, e
		}
		return old.All(), nil
	})
	if err != nil {
		return nil, err
	}
	s := &KVStore{db: db}
	if err = s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}
