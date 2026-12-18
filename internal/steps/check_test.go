package steps

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/shailesh097/tweed/internal/config"
	"github.com/shailesh097/tweed/internal/runner"
)

// The three situations every step type must handle.
const (
	kindDone  = "already done" // Check says done; Apply must not be needed
	kindApply = "needs apply"  // Check says not done; Apply runs the right command
	kindFails = "check error"  // the query behind Check fails (missing tool, no network, ...)
)

// stepCase is one row of TestStepStates.
type stepCase struct {
	kind  string // kindDone, kindApply or kindFails
	step  Step
	files map[string]string              // files to create first, relative to the fake root
	resp  map[string]runner.FakeResponse // answers for Query; anything else fails
	// What Check must return.
	wantDone, wantErr bool
	// Commands Apply runs; only checked for apply rows.
	wantRun []string
}

func TestStepStates(t *testing.T) {
	exit1 := runner.ExitError(1)
	cases := []stepCase{
		// ---- dnf_config -----------------------------------------------------
		{kind: kindDone, step: &dnfConfigStep{key: "defaultyes", value: "True"},
			files: map[string]string{"etc/dnf/dnf.conf": "[main]\ndefaultyes=true\n"}, wantDone: true},
		{kind: kindApply, step: &dnfConfigStep{key: "defaultyes", value: "True"},
			files:   map[string]string{"etc/dnf/dnf.conf": "[main]\n"},
			wantRun: []string{"sudo tee -a /etc/dnf/dnf.conf  <<< defaultyes=True"}},
		{kind: kindFails, step: &dnfConfigStep{key: "defaultyes", value: "True"}, wantErr: true}, // no dnf.conf

		// ---- repos: RPM Fusion ----------------------------------------------
		{kind: kindDone, step: &rpmFusionStep{variant: "free"},
			resp: map[string]runner.FakeResponse{"rpm -q rpmfusion-free-release": {Out: "rpmfusion-free-release-44-1.noarch\n"}}, wantDone: true},
		{kind: kindApply, step: &rpmFusionStep{variant: "free"},
			resp: map[string]runner.FakeResponse{
				"rpm -q rpmfusion-free-release": {Err: exit1},
				"rpm -E %fedora":                {Out: "44\n"},
			},
			wantRun: []string{"sudo dnf install -y https://download1.rpmfusion.org/free/fedora/rpmfusion-free-release-44.noarch.rpm"}},
		// rpm failing for any reason means "not installed", never an error.
		{kind: kindFails, step: &rpmFusionStep{variant: "free"}},

		// ---- repos: Flathub ---------------------------------------------------
		{kind: kindDone, step: &flathubStep{},
			resp: map[string]runner.FakeResponse{"flatpak remotes --columns=name": {Out: "fedora\nflathub\n"}}, wantDone: true},
		{kind: kindApply, step: &flathubStep{},
			resp:    map[string]runner.FakeResponse{"flatpak remotes --columns=name": {Out: "fedora\n"}},
			wantRun: []string{"sudo flatpak remote-add --if-not-exists flathub " + flathubURL}},
		{kind: kindFails, step: &flathubStep{}, wantErr: true}, // e.g. flatpak not installed

		// ---- repos: COPR ------------------------------------------------------
		{kind: kindDone, step: &coprStep{project: "atim/starship"},
			files: map[string]string{"etc/yum.repos.d/_copr:copr.fedorainfracloud.org:atim:starship.repo": ""}, wantDone: true},
		{kind: kindApply, step: &coprStep{project: "atim/starship"},
			wantRun: []string{"sudo dnf copr enable -y atim/starship"}},
		// Only looks for a file, so there is nothing that can fail: missing means not done.
		{kind: kindFails, step: &coprStep{project: "atim/starship"}},

		// ---- repos: repo file -------------------------------------------------
		{kind: kindDone, step: &repoFileStep{url: "https://example.com/rpm/example.repo"},
			files: map[string]string{"etc/yum.repos.d/example.repo": ""}, wantDone: true},
		{kind: kindApply, step: &repoFileStep{url: "https://example.com/rpm/example.repo"},
			wantRun: []string{"sudo dnf config-manager addrepo --from-repofile=https://example.com/rpm/example.repo"}},
		{kind: kindFails, step: &repoFileStep{url: "https://example.com/rpm/example.repo"}},

		// ---- repos: inline ----------------------------------------------------
		{kind: kindDone, step: &inlineRepoStep{r: config.Repo{ID: "ex", BaseURL: "https://example.com/rpm"}},
			files: map[string]string{"etc/yum.repos.d/ex.repo": ""}, wantDone: true},
		{kind: kindApply, step: &inlineRepoStep{r: config.Repo{ID: "ex", BaseURL: "https://example.com/rpm"}},
			wantRun: []string{`sudo tee /etc/yum.repos.d/ex.repo  <<< [ex]\nname=ex\nbaseurl=https://example.com/rpm\nenabled=1`}},
		{kind: kindFails, step: &inlineRepoStep{r: config.Repo{ID: "ex", BaseURL: "https://example.com/rpm"}}},

		// ---- upgrade ----------------------------------------------------------
		{kind: kindDone, step: &upgradeStep{},
			resp: map[string]runner.FakeResponse{"dnf check-upgrade -q": {}}, wantDone: true},
		{kind: kindApply, step: &upgradeStep{},
			resp:    map[string]runner.FakeResponse{"dnf check-upgrade -q": {Err: runner.ExitError(dnfUpgradesAvailable)}},
			wantRun: []string{"sudo dnf upgrade -y --refresh"}},
		{kind: kindFails, step: &upgradeStep{}, // e.g. no network
			resp: map[string]runner.FakeResponse{"dnf check-upgrade -q": {Err: exit1}}, wantErr: true},

		// ---- dnf --------------------------------------------------------------
		{kind: kindDone, step: &dnfPackagesStep{pkgs: []string{"git", "fish"}},
			resp: map[string]runner.FakeResponse{"rpm -q --whatprovides git fish": {Out: "git-2.52.0-1.fc44.x86_64\nfish-4.2.1-1.fc44.x86_64\n"}}, wantDone: true},
		{kind: kindApply, step: &dnfPackagesStep{pkgs: []string{"git", "fish"}},
			resp: map[string]runner.FakeResponse{"rpm -q --whatprovides git fish": {
				Out: "git-2.52.0-1.fc44.x86_64\nno package provides fish\n", Err: exit1}},
			wantRun: []string{"sudo dnf install -y --skip-unavailable fish"}},
		{kind: kindFails, step: &dnfPackagesStep{pkgs: []string{"git", "fish"}}, wantErr: true}, // rpm printed nothing

		// ---- flatpak ----------------------------------------------------------
		{kind: kindDone, step: &flatpakStep{apps: []string{"md.obsidian.Obsidian"}},
			resp: map[string]runner.FakeResponse{"flatpak list --app --columns=application": {Out: "md.obsidian.Obsidian\n"}}, wantDone: true},
		{kind: kindApply, step: &flatpakStep{apps: []string{"md.obsidian.Obsidian", "com.spotify.Client"}},
			resp:    map[string]runner.FakeResponse{"flatpak list --app --columns=application": {Out: "md.obsidian.Obsidian\n"}},
			wantRun: []string{"flatpak install -y --noninteractive flathub com.spotify.Client"}},
		{kind: kindFails, step: &flatpakStep{apps: []string{"md.obsidian.Obsidian"}}, wantErr: true},

		// ---- gsettings --------------------------------------------------------
		{kind: kindDone, step: &gsettingStep{g: config.GSetting{Schema: "org.gnome.desktop.session", Key: "idle-delay", Value: "500"}},
			resp: map[string]runner.FakeResponse{"gsettings get org.gnome.desktop.session idle-delay": {Out: "uint32 500\n"}}, wantDone: true},
		{kind: kindApply, step: &gsettingStep{g: config.GSetting{Schema: "org.gnome.desktop.session", Key: "idle-delay", Value: "500"}},
			resp:    map[string]runner.FakeResponse{"gsettings get org.gnome.desktop.session idle-delay": {Out: "uint32 300\n"}},
			wantRun: []string{"gsettings set org.gnome.desktop.session idle-delay 500"}},
		{kind: kindFails, step: &gsettingStep{g: config.GSetting{Schema: "org.gnome.desktop.session", Key: "idle-delay", Value: "500"}},
			wantErr: true}, // e.g. no GNOME session, unknown schema

		// ---- commands ---------------------------------------------------------
		{kind: kindDone, step: &commandStep{c: config.Command{Name: "ws", Run: "mkdir ws", Unless: "test -d ws"}},
			resp: map[string]runner.FakeResponse{"sh -c 'test -d ws'": {}}, wantDone: true},
		{kind: kindApply, step: &commandStep{c: config.Command{Name: "ws", Run: "mkdir ws", Unless: "test -d ws"}},
			resp:    map[string]runner.FakeResponse{"sh -c 'test -d ws'": {Err: exit1}},
			wantRun: []string{"sh -c 'mkdir ws'"}},
		// A failing `unless` just means "not done": that is how unless works.
		{kind: kindFails, step: &commandStep{c: config.Command{Name: "ws", Run: "mkdir ws", Unless: "test -d ws"}}},
	}

	kinds := map[string]map[string]bool{} // Go type of the step → kinds of rows
	types := map[string]bool{}            // step types with at least one row
	for _, tc := range cases {
		goType := fmt.Sprintf("%T", tc.step)
		if kinds[goType] == nil {
			kinds[goType] = map[string]bool{}
		}
		kinds[goType][tc.kind] = true
		types[TypeOf(tc.step)] = true

		t.Run(tc.step.Describe()+"/"+tc.kind, func(t *testing.T) {
			root := useFakeRoot(t, tc.files)
			f := &runner.Fake{Responses: tc.resp}

			gotDone, err := tc.step.Check(ctx, f)
			if gotDone != tc.wantDone || (err != nil) != tc.wantErr {
				t.Fatalf("Check = %v, %v; want done=%v, error=%v", gotDone, err, tc.wantDone, tc.wantErr)
			}
			if tc.kind != kindApply {
				return
			}
			if err := tc.step.Apply(ctx, f); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			var ran []string
			for _, c := range f.Ran {
				ran = append(ran, strings.ReplaceAll(c, root, ""))
			}
			if !reflect.DeepEqual(ran, tc.wantRun) {
				t.Errorf("Apply ran\n  %q\nwant\n  %q", ran, tc.wantRun)
			}
		})
	}

	// Every step needs all three rows, and every step type needs rows, so new
	// steps can't be added without these tests.
	for goType, has := range kinds {
		for _, kind := range []string{kindDone, kindApply, kindFails} {
			if !has[kind] {
				t.Errorf("%s has no %q case", goType, kind)
			}
		}
	}
	for _, typ := range StepTypes {
		if !types[typ] {
			t.Errorf("step type %s has no cases", typ)
		}
	}
}

// useFakeRoot points the paths that steps read (dnf.conf, the repos dir) into
// a temp dir, creates files there, and returns the temp dir.
func useFakeRoot(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	oldConf, oldRepos := DNFConfPath, ReposDir
	DNFConfPath = filepath.Join(root, "etc/dnf/dnf.conf")
	ReposDir = filepath.Join(root, "etc/yum.repos.d")
	t.Cleanup(func() { DNFConfPath, ReposDir = oldConf, oldRepos })
	for name, content := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
