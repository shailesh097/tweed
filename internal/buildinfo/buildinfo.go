// Package buildinfo describes how the running tweed binary was built.
package buildinfo

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Info is what `tweed version` prints.
type Info struct {
	Version string // e.g. "0.2.3", or "dev" for a local build
	Commit  string // git commit hash; "" if unknown
	Date    string // build time (RFC 3339); commit time as a fallback; "" if unknown
	Dirty   bool   // built from a tree with uncommitted changes
}

// Get starts from the values set with -ldflags "-X main.version=..." (by
// GoReleaser or make) and fills gaps from what the Go toolchain embeds in
// every binary, so plain `go build` and `go install` builds still report
// something useful.
func Get(version, commit, date string) Info {
	bi, ok := debug.ReadBuildInfo()
	return merge(Info{Version: version, Commit: commit, Date: date}, bi, ok)
}

func merge(info Info, bi *debug.BuildInfo, ok bool) Info {
	if !ok || bi == nil {
		return info
	}
	// `go install github.com/shailesh097/tweed/cmd/tweed@v0.2.3` sets this.
	if info.Version == "" || info.Version == "dev" {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			info.Version = v
		}
	}
	// `go build` inside a git checkout embeds the vcs.* settings.
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if info.Commit == "" {
				info.Commit = s.Value
			}
		case "vcs.time":
			if info.Date == "" {
				info.Date = s.Value
			}
		case "vcs.modified":
			info.Dirty = s.Value == "true"
		}
	}
	return info
}

// String formats the info for `tweed version`. The first line stays
// "tweed <version>" so scripts that read it keep working; lines for
// unknown values are left out.
func (i Info) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "tweed %s\n", i.Version)
	if i.Commit != "" {
		commit := i.Commit
		if len(commit) > 12 {
			commit = commit[:12]
		}
		if i.Dirty {
			commit += " (dirty)"
		}
		fmt.Fprintf(&b, "  commit: %s\n", commit)
	}
	if i.Date != "" {
		fmt.Fprintf(&b, "  built:  %s\n", i.Date)
	}
	fmt.Fprintf(&b, "  go:     %s %s/%s", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	return b.String()
}
