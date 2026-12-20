package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

//go:embed commands/*.yaml
var builtinFS embed.FS

// Command is one entry of the catalog or of the user's own list.
type Command struct {
	Tech    string   `yaml:"tech,omitempty" json:"tech"`
	Cmd     string   `yaml:"cmd" json:"cmd"`
	Desc    string   `yaml:"desc" json:"desc"`
	Tags    []string `yaml:"tags,omitempty" json:"tags,omitempty"`
	Note    string   `yaml:"note,omitempty" json:"note,omitempty"`
	Example string   `yaml:"example,omitempty" json:"example,omitempty"`
	Danger  bool     `yaml:"-" json:"danger,omitempty"`
	Mine    bool     `yaml:"-" json:"-"`
}

func key(c Command) string { return c.Tech + "\x00" + c.Cmd }

func dataDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "cmdbook")
}

func minePath() string    { return filepath.Join(dataDir(), "mine.yaml") }
func usagePath() string   { return filepath.Join(dataDir(), "usage.json") }
func catalogPath() string { return filepath.Join(dataDir(), "catalog.json") }

// parseCatalogFile reads one commands/<tech>.yaml file and validates it.
func parseCatalogFile(name string, b []byte) ([]Command, error) {
	var f struct {
		Tech     string    `yaml:"tech"`
		Commands []Command `yaml:"commands"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if f.Tech == "" || len(f.Commands) == 0 {
		return nil, fmt.Errorf("%s: necesita 'tech' y al menos un comando", name)
	}
	for i := range f.Commands {
		c := &f.Commands[i]
		if c.Cmd == "" || c.Desc == "" {
			return nil, fmt.Errorf("%s: comando #%d sin 'cmd' o 'desc'", name, i+1)
		}
		c.Tech = f.Tech
	}
	return f.Commands, nil
}

// loadEmbedded returns the catalog compiled into the binary.
func loadEmbedded() ([]Command, error) {
	names, _ := fs.Glob(builtinFS, "commands/*.yaml")
	var all []Command
	for _, n := range names {
		b, _ := builtinFS.ReadFile(n)
		cs, err := parseCatalogFile(n, b)
		if err != nil {
			return nil, err
		}
		all = append(all, cs...)
	}
	return all, nil
}

// loadAll merges embedded catalog, the one downloaded by `update`, and the user's commands.
func loadAll() ([]Command, error) {
	all, err := loadEmbedded()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, c := range all {
		seen[key(c)] = true
	}
	// shortcut: a downloaded catalog only adds entries, it never removes ones the binary ships.
	if b, err := os.ReadFile(catalogPath()); err == nil {
		var extra []Command
		if json.Unmarshal(b, &extra) == nil {
			for _, c := range extra {
				if c.Cmd != "" && !seen[key(c)] {
					seen[key(c)] = true
					all = append(all, c)
				}
			}
		}
	}
	mine, err := loadMine()
	if err != nil {
		return nil, err
	}
	all = append(all, mine...)
	for i := range all {
		all[i].Danger = isDangerous(all[i].Cmd)
	}
	return all, nil
}

func loadMine() ([]Command, error) {
	b, err := os.ReadFile(minePath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cs []Command
	if err := yaml.Unmarshal(b, &cs); err != nil {
		return nil, fmt.Errorf("%s: %w", minePath(), err)
	}
	for i := range cs {
		cs[i].Mine = true
	}
	return cs, nil
}

func saveMine(cs []Command) error {
	b, err := yaml.Marshal(cs)
	if err != nil {
		return err
	}
	return writeFile(minePath(), b)
}

func loadUsage() map[string]int {
	u := map[string]int{}
	if b, err := os.ReadFile(usagePath()); err == nil {
		_ = json.Unmarshal(b, &u)
	}
	return u
}

func bumpUsage(c Command) error {
	u := loadUsage()
	u[key(c)]++
	b, _ := json.Marshal(u)
	return writeFile(usagePath(), b)
}

// writeFile writes atomically so a crash never leaves a half-written file.
func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
