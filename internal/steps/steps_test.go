package steps

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/shailesh097/tweed/internal/config"
	"github.com/shailesh097/tweed/internal/runner"
	"github.com/shailesh097/tweed/internal/ui"
)

var ctx = context.Background()

func TestDNFPackagesOnlyInstallsMissing(t *testing.T) {
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"rpm -q --whatprovides git fish btop": {
			Out: "git-2.47.0-1.fc44.x86_64\nno package provides fish\nbtop-1.4.0-1.fc44.x86_64\n",
			Err: errors.New("exit status 1"),
		},
	}}
	s := &dnfPackagesStep{pkgs: []string{"git", "fish", "btop"}}
	done, err := s.Check(ctx, f)
	if err != nil || done {
		t.Fatalf("Check = %v, %v; want false, nil", done, err)
	}
	if err := s.Apply(ctx, f); err != nil {
		t.Fatal(err)
	}
	want := []string{"sudo dnf install -y --skip-unavailable fish"}
	if !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran = %v, want %v", f.Ran, want)
	}
}

func TestDNFPackagesProvidedByOtherPackage(t *testing.T) {
	// On Fedora 44 "wget" and "npm" are provided by wget2-wget and nodejs22-npm.
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"rpm -q --whatprovides wget npm": {
			Out: "wget2-wget-2.3.0-3.fc44.x86_64\nnodejs22-npm-10.9.8-1.22.23.1.2.fc44.noarch\n",
		},
	}}
	done, err := (&dnfPackagesStep{pkgs: []string{"wget", "npm"}}).Check(ctx, f)
	if err != nil || !done {
		t.Fatalf("Check = %v, %v; want true, nil", done, err)
	}
}

func TestFlatpakAlreadyInstalled(t *testing.T) {
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"flatpak list --app --columns=application": {Out: "com.spotify.Client\nmd.obsidian.Obsidian\n"},
	}}
	done, err := (&flatpakStep{apps: []string{"md.obsidian.Obsidian"}}).Check(ctx, f)
	if err != nil || !done {
		t.Fatalf("Check = %v, %v; want true, nil", done, err)
	}
}

func TestNormalizeGVariant(t *testing.T) {
	for in, want := range map[string]string{
		"uint32 960\n":    "960",
		"'nothing'\n":     "nothing",
		"nothing":         "nothing",
		"@as []":          "[]",
		"'appmenu:close'": "appmenu:close",
	} {
		if got := NormalizeGVariant(in); got != want {
			t.Errorf("NormalizeGVariant(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGSettingIdempotent(t *testing.T) {
	g := config.GSetting{Schema: "org.gnome.desktop.session", Key: "idle-delay", Value: "960"}
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"gsettings get org.gnome.desktop.session idle-delay": {Out: "uint32 960\n"},
	}}
	done, _ := (&gsettingStep{g: g}).Check(ctx, f)
	if !done {
		t.Error("expected idle-delay 960 to be detected as already set")
	}
}

func TestDNFConfig(t *testing.T) {
	dir := t.TempDir()
	DNFConfPath = filepath.Join(dir, "dnf.conf")
	t.Cleanup(func() { DNFConfPath = "/etc/dnf/dnf.conf" })
	if err := os.WriteFile(DNFConfPath, []byte("[main]\ngpgcheck=True\nmax_parallel_downloads=3\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Existing key with a different value → sed replace.
	f := &runner.Fake{}
	s := &dnfConfigStep{key: "max_parallel_downloads", value: "10"}
	if done, _ := s.Check(ctx, f); done {
		t.Fatal("should not be done")
	}
	_ = s.Apply(ctx, f)
	// Missing key → append.
	s2 := &dnfConfigStep{key: "defaultyes", value: "True"}
	_ = s2.Apply(ctx, f)
	want := []string{
		"sudo sed -i 's|^max_parallel_downloads=.*|max_parallel_downloads=10|' " + DNFConfPath,
		"sudo tee -a " + DNFConfPath + "  <<< defaultyes=True",
	}
	if !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran =\n%v\nwant\n%v", f.Ran, want)
	}
	// Matching value (case-insensitive) → done.
	if done, _ := (&dnfConfigStep{key: "gpgcheck", value: "true"}).Check(ctx, f); !done {
		t.Error("gpgcheck=True should satisfy gpgcheck=true")
	}
}

func TestCoprCheckUsesRepoFile(t *testing.T) {
	dir := t.TempDir()
	ReposDir = dir
	t.Cleanup(func() { ReposDir = "/etc/yum.repos.d" })
	s := &coprStep{project: "atim/starship"}
	if done, _ := s.Check(ctx, &runner.Fake{}); done {
		t.Fatal("should not be done before repo file exists")
	}
	_ = os.WriteFile(filepath.Join(dir, "_copr:copr.fedorainfracloud.org:atim:starship.repo"), nil, 0o644)
	if done, _ := s.Check(ctx, &runner.Fake{}); !done {
		t.Fatal("should be done once repo file exists")
	}
}

func TestExecuteStopsOnFailureUnlessKeepGoing(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{
		"m": {Commands: []config.Command{
			{Name: "one", Run: "true"},
			{Name: "two", Run: "true"},
		}},
	}}
	var buf bytes.Buffer
	log := &ui.Logger{Out: &buf, Err: &buf}

	failing := &failRunner{}
	sum, err := Execute(ctx, cfg, []string{"m"}, failing, log, Options{})
	if err == nil || sum.Failed != 1 || failing.runs != 1 {
		t.Fatalf("stop mode: sum=%+v err=%v runs=%d", sum, err, failing.runs)
	}
	failing = &failRunner{}
	sum, err = Execute(ctx, cfg, []string{"m"}, failing, log, Options{KeepGoing: true})
	if err == nil || sum.Failed != 2 || failing.runs != 2 {
		t.Fatalf("keep-going mode: sum=%+v err=%v runs=%d", sum, err, failing.runs)
	}
}

type failRunner struct{ runs int }

func (f *failRunner) DryRun() bool { return false }
func (f *failRunner) Query(context.Context, runner.Cmd) (string, error) {
	return "", errors.New("nope")
}
func (f *failRunner) Run(context.Context, runner.Cmd) error {
	f.runs++
	return errors.New("boom")
}

func TestUpgradeCheck(t *testing.T) {
	const check = "dnf check-upgrade -q"
	tests := []struct {
		name     string
		err      error
		wantDone bool
		wantErr  bool
	}{
		{"nothing to upgrade", nil, true, false},
		{"upgrades available", runner.ExitError(100), false, false},
		{"check failed", runner.ExitError(1), false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &runner.Fake{Responses: map[string]runner.FakeResponse{check: {Err: tt.err}}}
			done, err := (&upgradeStep{}).Check(ctx, f)
			if done != tt.wantDone || (err != nil) != tt.wantErr {
				t.Errorf("Check = %v, %v; want done=%v, err=%v", done, err, tt.wantDone, tt.wantErr)
			}
		})
	}
}

func TestUpgradeRunsAfterReposBeforePackages(t *testing.T) {
	m := config.Module{
		Repos:    []config.Repo{{Copr: "atim/starship"}},
		Upgrade:  true,
		DNF:      []string{"starship"},
		Commands: []config.Command{{Name: "c", Run: "true"}},
	}
	var got []string
	for _, st := range FromModule(m) {
		got = append(got, st.Describe())
	}
	want := []string{"repo: COPR atim/starship", "upgrade: system packages", "dnf: 1 package(s)", "command: c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("steps = %v, want %v", got, want)
	}
}

func TestExecuteNoUpgrade(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{"m": {Upgrade: true}}}
	var buf bytes.Buffer
	log := &ui.Logger{Out: &buf, Err: &buf}
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"dnf check-upgrade -q": {Err: runner.ExitError(100)},
	}}

	if _, err := Execute(ctx, cfg, []string{"m"}, f, log, Options{NoUpgrade: true}); err != nil {
		t.Fatal(err)
	}
	if len(f.Ran) != 0 {
		t.Errorf("--no-upgrade: Ran = %v, want nothing", f.Ran)
	}

	if _, err := Execute(ctx, cfg, []string{"m"}, f, log, Options{}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"sudo dnf upgrade -y --refresh"}; !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran = %v, want %v", f.Ran, want)
	}
}

func TestExecuteDryRunWarnsWhenCheckFails(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{
		"m": {GSettings: []config.GSetting{{Schema: "org.example", Key: "k", Value: "true"}}},
	}}
	var buf bytes.Buffer
	log := &ui.Logger{Out: &buf, Err: &buf}
	f := &runner.Fake{Dry: true} // no responses: the gsettings check fails

	sum, err := Execute(ctx, cfg, []string{"m"}, f, log, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Unchecked != 1 || sum.Applied != 1 {
		t.Errorf("sum = %+v, want 1 unchecked and 1 applied", sum)
	}
	if !strings.Contains(buf.String(), "could not check state") {
		t.Errorf("no warning in dry-run output:\n%s", buf.String())
	}
	if want := []string{"gsettings set org.example k true"}; !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran = %v, want %v", f.Ran, want)
	}
}

func TestSummaryStringMentionsUnchecked(t *testing.T) {
	if got := (Summary{Applied: 1}).String(); strings.Contains(got, "could not be checked") {
		t.Errorf("String() = %q, should not mention unchecked steps when there are none", got)
	}
	if got := (Summary{Applied: 1, Unchecked: 2}).String(); !strings.Contains(got, "2 could not be checked") {
		t.Errorf("String() = %q, want it to mention 2 unchecked steps", got)
	}
}

func TestDNFPackagesWarnsWhenStillMissing(t *testing.T) {
	// "fsih" is a typo: dnf --skip-unavailable succeeds, but it stays missing.
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"rpm -q --whatprovides git fsih": {
			Out: "git-2.47.0-1.fc44.x86_64\nno package provides fsih\n",
			Err: runner.ExitError(1),
		},
	}}
	s := &dnfPackagesStep{pkgs: []string{"git", "fsih"}}
	if _, err := s.Check(ctx, f); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, f); err != nil {
		t.Fatal(err)
	}
	w := s.Warnings()
	if len(w) != 1 || !strings.Contains(w[0], "fsih") {
		t.Errorf("Warnings() = %q, want one warning naming fsih", w)
	}
}

func TestDNFPackagesNoRecheckInDryRun(t *testing.T) {
	f := &runner.Fake{Dry: true, Responses: map[string]runner.FakeResponse{
		"rpm -q --whatprovides fish": {Out: "no package provides fish\n", Err: runner.ExitError(1)},
	}}
	s := &dnfPackagesStep{pkgs: []string{"fish"}}
	if _, err := s.Check(ctx, f); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, f); err != nil {
		t.Fatal(err)
	}
	if w := s.Warnings(); len(w) != 0 {
		t.Errorf("Warnings() = %q, want none in dry-run (nothing was installed)", w)
	}
}

func TestExecuteReportsStepWarnings(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{"m": {DNF: []string{"fsih"}}}}
	var buf bytes.Buffer
	log := &ui.Logger{Out: &buf, Err: &buf}
	f := &runner.Fake{Responses: map[string]runner.FakeResponse{
		"rpm -q --whatprovides fsih": {Out: "no package provides fsih\n", Err: runner.ExitError(1)},
	}}

	sum, err := Execute(ctx, cfg, []string{"m"}, f, log, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Applied != 1 || sum.Warnings != 1 {
		t.Errorf("sum = %+v, want 1 applied and 1 warning", sum)
	}
	if !strings.Contains(buf.String(), "could not be found in enabled repos") {
		t.Errorf("no warning in output:\n%s", buf.String())
	}
	if got := sum.String(); !strings.Contains(got, "1 warning(s)") {
		t.Errorf("String() = %q, want it to mention 1 warning", got)
	}
}

func TestEveryStepHasAType(t *testing.T) {
	m := config.Module{
		DNFConfig: map[string]string{"k": "v"},
		Repos: []config.Repo{
			{Builtin: "rpmfusion-free"}, {Builtin: "flathub"}, {Copr: "a/b"},
			{RepoFile: "https://example.com/x.repo"}, {ID: "x", BaseURL: "https://example.com"},
		},
		Upgrade:   true,
		DNF:       []string{"git"},
		Flatpak:   []string{"org.example.App"},
		GSettings: []config.GSetting{{Schema: "s", Key: "k", Value: "v"}},
		Commands:  []config.Command{{Name: "c", Run: "true"}},
	}
	seen := map[string]bool{}
	for _, st := range FromModule(m) {
		typ := TypeOf(st)
		if !slices.Contains(StepTypes, typ) {
			t.Errorf("%s: TypeOf = %q, not in StepTypes", st.Describe(), typ)
		}
		seen[typ] = true
	}
	if len(seen) != len(StepTypes) {
		t.Errorf("module produced types %v, want all of %v", seen, StepTypes)
	}
}

func TestExecuteSkip(t *testing.T) {
	cfg := &config.Config{Modules: map[string]config.Module{"m": {
		GSettings: []config.GSetting{{Schema: "s", Key: "k", Value: "v"}},
		Commands:  []config.Command{{Name: "c", Run: "true"}},
	}}}
	var buf bytes.Buffer
	log := &ui.Logger{Out: &buf, Err: &buf}
	f := &runner.Fake{}

	if _, err := Execute(ctx, cfg, []string{"m"}, f, log, Options{Skip: map[string]bool{"gsettings": true}}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"sh -c true"}; !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran = %v, want %v", f.Ran, want)
	}
}

func TestFlathubAddsRemoteWithSudo(t *testing.T) {
	f := &runner.Fake{}
	if err := (&flathubStep{}).Apply(ctx, f); err != nil {
		t.Fatal(err)
	}
	want := []string{"sudo flatpak remote-add --if-not-exists flathub " + flathubURL}
	if !reflect.DeepEqual(f.Ran, want) {
		t.Errorf("Ran = %v, want %v", f.Ran, want)
	}
}
