// Command tweed sets up a Fedora installation from a declarative config file.
package main

import (
	"os"

	"github.com/shailesh097/tweed/internal/buildinfo"
	"github.com/shailesh097/tweed/internal/cli"
)

// Set at build time with -ldflags "-X main.version=... -X main.commit=... -X main.date=...".
// GoReleaser and `make build` set all three.
var (
	version = "dev"
	commit  = ""
	date    = ""
)

func main() {
	os.Exit(cli.Run(os.Args[1:], buildinfo.Get(version, commit, date)))
}
