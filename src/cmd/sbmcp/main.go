// sbmcp is ScriptBoard's MCP server over stdio, for a client that starts a
// program. It can build and inspect SBA files offline. Installation uses
// the running app over HTTP (Settings › MCP).
//
//	go build -o sbmcp ./cmd/sbmcp
//	{ "mcpServers": { "scriptboard": { "command": "/path/to/sbmcp" } } }
package main

import (
	"log"
	"os"

	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/plugins"
)

func main() {
	dir, err := plugins.DefaultDataDir()
	if err != nil {
		log.Fatal(err)
	}
	if err := (mcpsvc.Server{RequireSBA: true, DataDir: dir}).Serve(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
