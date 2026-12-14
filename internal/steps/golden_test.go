package steps

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shailesh097/tweed/configs"
	"github.com/shailesh097/tweed/internal/config"
	"github.com/shailesh097/tweed/internal/runner"
	"github.com/shailesh097/tweed/internal/ui"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

// freshSystem is a Runner that answers like a fresh Fedora 44 install on which
// nothing from the config is set up yet. Like `tweed apply --dry-run`, it
// prints the commands it would run instead of running them.
type freshSystem struct{ log *ui.Logger }

func (freshSystem) DryRun() bool { return true }

func (s freshSystem) Run(_ context.Context, c runner.Cmd) error {
	s.log.Command(true, c.String())
	return nil
}

func (freshSystem) Query(_ context.Context, c runner.Cmd) (string, error) {
	switch {
	case c.String() == "rpm -E %fedora":
		return "44\n", nil
	case c.Name == "rpm" && len(c.Args) > 1 && c.Args[1] == "--whatprovides":
		var b strings.Builder
		for _, pkg := range c.Args[2:] {
			fmt.Fprintf(&b, "no package provides %s\n", pkg)
		}
		return b.String(), runner.ExitError(1)
	case c.String() == "dnf check-upgrade -q":
		return "", runner.ExitError(dnfUpgradesAvailable)
	case c.Name == "flatpak": // no remotes, no apps
		return "", nil
	case c.Name == "gsettings": // a value no config uses
		return "'fresh-install-default'\n", nil
	default: // rpm -q <release package>, `unless` commands: not there yet
		return "", runner.ExitError(1)
	}
}

// TestGoldenDryRun compares the dry-run output of every module in the
// built-in config with testdata/dryrun-<module>.golden. After an intended
// change, refresh the files with `make golden` and review the diff.
func TestGoldenDryRun(t *testing.T) {
	cfg, err := config.Parse(configs.Default)
	if err != nil {
		t.Fatal(err)
	}

	// Files the steps read live under a temp "root"; it is cut out of the
	// output again so the golden files show the real paths.
	root := t.TempDir()
	DNFConfPath = filepath.Join(root, "/etc/dnf/dnf.conf")
	ReposDir = filepath.Join(root, "/etc/yum.repos.d")
	t.Cleanup(func() { DNFConfPath, ReposDir = "/etc/dnf/dnf.conf", "/etc/yum.repos.d" })
	if err := os.MkdirAll(filepath.Dir(DNFConfPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(DNFConfPath, []byte("[main]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, name := range cfg.ModuleNames() {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			log := &ui.Logger{Out: &buf, Err: &buf}
			sum, err := Execute(context.Background(), cfg, []string{name}, freshSystem{log}, log, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if sum.Unchecked > 0 {
				t.Fatalf("%d step(s) could not be checked: teach freshSystem.Query to answer them", sum.Unchecked)
			}
			fmt.Fprintf(&buf, "summary: %d would change, %d already done\n", sum.Applied, sum.Skipped)
			got := strings.ReplaceAll(buf.String(), root, "")

			golden := filepath.Join("testdata", "dryrun-"+name+".golden")
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (create it with `make golden`)", err)
			}
			if got != string(want) {
				t.Errorf("dry-run output of module %s differs from %s:\n%s\nIf the change is intended, run `make golden` and review `git diff`.",
					name, golden, firstDiff(got, string(want)))
			}
		})
	}
}

// firstDiff describes the first line where got and want differ.
func firstDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var gl, wl string
		if i < len(g) {
			gl = g[i]
		}
		if i < len(w) {
			wl = w[i]
		}
		if gl != wl {
			return fmt.Sprintf("line %d:\n  got:  %q\n  want: %q", i+1, gl, wl)
		}
	}
	return "(no difference)"
}
