package crabswarm_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

// The Claude Code mods this repository publishes, each an apm package of its
// own under mods/<name>/.
var modPackages = []string{"report-agent-state", "handle-events"}

func modPackageDir(name string) string {
	return filepath.Join(repoRoot(), "mods", name)
}

// A mod reaches Claude Code only as a skill directory apm copies whole into
// `~/.claude/skills/<name>/`, where the plugin manifest inside it makes Claude
// Code adopt the directory as `<name>@skills-dir`.
//
// The manifest must not sit at the package root. apm 0.39 installs a package
// with a root manifest as a native Claude plugin, vets that manifest, and parks
// the plugin when it holds a field apm does not know, so the mod is never
// deployed.
func TestModPackages_ShipTheModAsASkillDirectory(t *testing.T) {
	for _, name := range modPackages {
		t.Run(name, func(t *testing.T) {
			root := modPackageDir(name)
			skill := filepath.Join(root, ".apm", "skills", name)

			var pkg struct {
				Name        string `yaml:"name"`
				Version     string `yaml:"version"`
				Description string `yaml:"description"`
			}
			b, err := os.ReadFile(filepath.Join(root, "apm.yml"))
			if err != nil {
				t.Fatalf("read apm.yml: %v", err)
			}
			if err := yaml.Unmarshal(b, &pkg); err != nil {
				t.Fatalf("decode apm.yml: %v", err)
			}

			if _, err := os.Stat(
				filepath.Join(root, ".claude-plugin"),
			); !errors.Is(
				err,
				fs.ErrNotExist,
			) {
				t.Errorf(
					"the package root carries a plugin manifest (%v); apm would install it as a native one",
					err,
				)
			}
			if _, err := os.Stat(filepath.Join(skill, "SKILL.md")); err != nil {
				t.Errorf("no SKILL.md at the skill root: %v", err)
			}

			var manifest struct {
				Name        string `json:"name"`
				Version     string `json:"version"`
				Description string `json:"description"`
			}
			readJSONFile(t, filepath.Join(skill, ".claude-plugin", "plugin.json"), &manifest)
			if pkg.Name != name || manifest.Name != name {
				t.Errorf(
					"apm.yml name = %q, plugin.json name = %q; want both %q",
					pkg.Name,
					manifest.Name,
					name,
				)
			}
			if manifest.Version != pkg.Version {
				t.Errorf("plugin.json version = %q, apm.yml version = %q; want them equal",
					manifest.Version, pkg.Version)
			}
			if manifest.Description != pkg.Description {
				t.Errorf("plugin.json description = %q, apm.yml description = %q; want them equal",
					manifest.Description, pkg.Description)
			}

			// apm merges a hooks file whose values are all lists into the
			// user's settings.json. The string-valued description stops that.
			var hooks struct {
				Description string   `json:"description"`
				Modules     []string `json:"modules"`
			}
			readJSONFile(t, filepath.Join(skill, "hooks", "hooks.json"), &hooks)
			if hooks.Description == "" {
				t.Error("hooks.json has no description; apm would merge it into settings.json")
			}
			if len(hooks.Modules) == 0 {
				t.Fatal("hooks.json loads no module")
			}
			for _, module := range hooks.Modules {
				if _, err := os.Stat(filepath.Join(skill, "hooks", module)); err != nil {
					t.Errorf("hooks.json names a module that is not shipped: %v", err)
				}
			}
		})
	}
}
