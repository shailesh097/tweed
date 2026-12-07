package buildinfo

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestMergeKeepsLdflagsValues(t *testing.T) {
	bi := &debug.BuildInfo{Settings: []debug.BuildSetting{
		{Key: "vcs.revision", Value: "ffffffffffffffffffffffffffffffffffffffff"},
		{Key: "vcs.time", Value: "2026-01-01T00:00:00Z"},
	}}
	in := Info{Version: "0.2.3", Commit: "1a2b3c4d5e6f7a8b9c0d", Date: "2026-12-07T14:00:00Z"}
	if got := merge(in, bi, true); got != in {
		t.Errorf("merge() = %+v, want the ldflags values %+v unchanged", got, in)
	}
}

func TestMergeFallsBackToToolchainInfo(t *testing.T) {
	bi := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.2.3"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "1a2b3c4d5e6f7a8b9c0d"},
			{Key: "vcs.time", Value: "2026-12-07T14:00:00Z"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	want := Info{Version: "v0.2.3", Commit: "1a2b3c4d5e6f7a8b9c0d", Date: "2026-12-07T14:00:00Z", Dirty: true}
	if got := merge(Info{Version: "dev"}, bi, true); got != want {
		t.Errorf("merge() = %+v, want %+v", got, want)
	}
}

func TestMergeIgnoresDevelVersion(t *testing.T) {
	bi := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}
	if got := merge(Info{Version: "dev"}, bi, true); got.Version != "dev" {
		t.Errorf("Version = %q, want dev", got.Version)
	}
}

func TestString(t *testing.T) {
	s := Info{Version: "0.2.3", Commit: "1a2b3c4d5e6f7a8b9c0d", Date: "2026-12-07T14:00:00Z", Dirty: true}.String()
	for _, want := range []string{"tweed 0.2.3\n", "commit: 1a2b3c4d5e6f (dirty)", "built:  2026-12-07T14:00:00Z", "go:     go"} {
		if !strings.Contains(s, want) {
			t.Errorf("String() missing %q:\n%s", want, s)
		}
	}
	if s := (Info{Version: "dev"}).String(); strings.Contains(s, "commit:") || strings.Contains(s, "built:") {
		t.Errorf("String() should leave out unknown values:\n%s", s)
	}
}
