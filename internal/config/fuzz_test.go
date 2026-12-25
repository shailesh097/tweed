package config

import (
	"slices"
	"testing"

	"github.com/shailesh097/tweed/configs"
)

// FuzzParse feeds random input to Parse. We can't know the right answer for
// random input, so it checks rules that must hold for every input:
//
//  1. Parse never panics (Go checks this for us).
//  2. Parse returns a config or an error, never both and never neither.
//  3. A config that Parse accepts is safe to use: every profile resolves to
//     modules that exist, without duplicates, and every repo has a known kind.
//
// `go test` only runs the seeds below and the files in testdata/fuzz.
// `make fuzz` also tries new random inputs.
func FuzzParse(f *testing.F) {
	seeds := []string{
		string(configs.Default),
		validYAML,
		// Odd files.
		"",
		"# only a comment\n",
		"modules: {core: }\n",
		"modules: {a: &a {dnf: [git, ~]}, b: *a}\n",
		"modules: {core: {}}\n---\nmodules: {extra: {}}\n",
		// One small config per section. Short seeds are easier to change into
		// something interesting than the long built-in config.
		"profiles: {ws: [core, core]}\nmodules: {core: {}}\n",
		"modules: {core: {dnf_config: {defaultyes: yes}, upgrade: true}}\n",
		"modules: {core: {repos: [{builtin: flathub}, {copr: a/b}, {repofile: x/y.repo}]}}\n",
		"modules: {core: {repos: [{id: code, name: Code, baseurl: x, gpgkey: y}]}}\n",
		"modules: {core: {gsettings: [{schema: a, key: b, value: c}]}}\n",
		"modules: {core: {commands: [{name: a, run: b, unless: c, sudo: true}]}}\n",
		// Configs that Validate must reject.
		"profiles: {ws: [missing], empty: []}\nmodules: {core: {}}\n",
		"modules: {core: {repos: [{}, {builtin: x}, {id: x}], gsettings: [{}], commands: [{}]}}\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := Parse(data)
		if err != nil {
			if c != nil {
				t.Errorf("Parse returned a config and an error: %v", err)
			}
			return // rejecting bad input is fine
		}
		if c == nil {
			t.Fatal("Parse returned no config and no error")
		}

		for _, p := range c.ProfileNames() {
			names, err := c.Resolve(p, nil)
			if err != nil {
				t.Errorf("valid config, but profile %q does not resolve: %v", p, err)
			}
			for i, n := range names {
				if _, ok := c.Modules[n]; !ok {
					t.Errorf("profile %q resolves to unknown module %q", p, n)
				}
				if slices.Contains(names[:i], n) {
					t.Errorf("profile %q lists module %q twice", p, n)
				}
			}
		}
		for _, name := range c.ModuleNames() {
			for i, r := range c.Modules[name].Repos {
				if r.Kind() == "" {
					t.Errorf("module %q repo #%d was accepted without a kind", name, i+1)
				}
			}
		}
	})
}