//go:build ((!linux || android) && (!darwin || ios) && !windows) || (!amd64 && !arm64)

package sbadb

import "errors"

func platformDriver() (*api, error) {
	return nil, errors.New("sqlite-kv.v1 requires a supported desktop system SQLite")
}
