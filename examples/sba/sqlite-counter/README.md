# Local counter

The panel button increments a value in this component's own SQLite database. The menu title, card and detail read the same value. The archive contains no database or user values. Build with `go run ./src/cmd/sba pack -in examples/sba/sqlite-counter -out counter.sba`. Requires the optional desktop `sqlite-kv.v1` capability; see [SBA documentation](../../../docs/sba.md).
