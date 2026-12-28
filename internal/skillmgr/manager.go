package skillmgr

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/version"
	"github.com/imlewc/izhuopian-cli/skills"
)

const SkillName = "izhuopian"

// Target defines a well-known AI Agent skill directory.
type Target struct {
	Name       string `json:"name"`
	DetectRoot string `json:"detect_root"`
	SkillDir   string `json:"skill_dir"`
}

// TargetStatus describes installation state for one skill directory.
type TargetStatus struct {
	Name             string `json:"name"`
	SkillDir         string `json:"skill_dir"`
	Installed        bool   `json:"installed"`
	InstalledVersion string `json:"installed_version,omitempty"`
	EmbeddedVersion  string `json:"embedded_version"`
	Outdated         bool   `json:"outdated"`
}

// InstallOptions controls skill installation/sync behavior.
type InstallOptions struct {
	Target    string
	CustomDir string
	SyncOnly  bool
	ConfigDir string
	HomeDir   string
}

// InstallResult summarizes directories updated during Install.
type InstallResult struct {
	Version   string   `json:"version"`
	Installed []string `json:"installed"`
	Synced    []string `json:"synced,omitempty"`
	Skipped   bool     `json:"skipped,omitempty"`
}

// KnownTargets returns the default Agent skill installation targets under homeDir.
func KnownTargets(homeDir string) []Target {
	return []Target{
		{
			Name:       "agents",
			DetectRoot: filepath.Join(homeDir, ".agents"),
			SkillDir:   filepath.Join(homeDir, ".agents", "skills", SkillName),
		},
		{
			Name:       "claude",
			DetectRoot: filepath.Join(homeDir, ".claude"),
			SkillDir:   filepath.Join(homeDir, ".claude", "skills", SkillName),
		},
		{
			Name:       "codex",
			DetectRoot: filepath.Join(homeDir, ".codex"),
			SkillDir:   filepath.Join(homeDir, ".codex", "skills", SkillName),
		},
		{
			Name:       "gemini",
			DetectRoot: filepath.Join(homeDir, ".gemini", "config"),
			SkillDir:   filepath.Join(homeDir, ".gemini", "config", "skills", SkillName),
		},
	}
}

// Install writes embedded skill files to selected directories and records them in state.json.
func Install(opts InstallOptions) (*InstallResult, error) {
	homeDir := opts.HomeDir
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home directory: %w", err)
		}
	}
	cfgDir := opts.ConfigDir
	if cfgDir == "" {
		var err error
		cfgDir, err = config.Dir()
		if err != nil {
			return nil, err
		}
	}

	st, _ := config.LoadState(cfgDir)
	targets := KnownTargets(homeDir)

	var destDirs []string
	switch {
	case strings.TrimSpace(opts.CustomDir) != "":
		d := filepath.Clean(strings.TrimSpace(opts.CustomDir))
		if filepath.Base(d) != SkillName {
			d = filepath.Join(d, SkillName)
		}
		destDirs = []string{d}
	case opts.SyncOnly:
		seen := make(map[string]bool)
		for _, d := range st.InstalledSkillDirs {
			d = filepath.Clean(strings.TrimSpace(d))
			if d != "" && !seen[d] {
				if dirHasSkill(d) {
					destDirs = append(destDirs, d)
					seen[d] = true
				}
			}
		}
		for _, t := range targets {
			if !seen[t.SkillDir] && dirHasSkill(t.SkillDir) {
				destDirs = append(destDirs, t.SkillDir)
				seen[t.SkillDir] = true
			}
		}
		if len(destDirs) == 0 {
			return &InstallResult{
				Version:   version.Version,
				Installed: []string{},
				Synced:    []string{},
				Skipped:   true,
			}, nil
		}
	default:
		resolved, err := resolveTargets(targets, opts.Target)
		if err != nil {
			return nil, err
		}
		destDirs = resolved
	}

	var updated []string
	for _, dir := range destDirs {
		if err := writeEmbeddedSkill(dir); err != nil {
			return nil, err
		}
		updated = append(updated, dir)
	}

	st.InstalledSkillDirs = mergeUniquePaths(st.InstalledSkillDirs, updated)
	_ = config.SaveState(cfgDir, st)

	res := &InstallResult{
		Version:   version.Version,
		Installed: updated,
	}
	if opts.SyncOnly {
		res.Synced = updated
	}
	return res, nil
}

// Status inspects known targets plus any custom paths stored in state.json.
func Status(homeDir, cfgDir string) ([]TargetStatus, error) {
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home directory: %w", err)
		}
	}
	if cfgDir == "" {
		var err error
		cfgDir, err = config.Dir()
		if err != nil {
			return nil, err
		}
	}

	st, _ := config.LoadState(cfgDir)
	targets := KnownTargets(homeDir)
	seen := make(map[string]bool)
	var statuses []TargetStatus

	checkDir := func(name, dir string) {
		dir = filepath.Clean(dir)
		if seen[dir] {
			return
		}
		seen[dir] = true
		ts := TargetStatus{
			Name:            name,
			SkillDir:        dir,
			EmbeddedVersion: version.Version,
		}
		if dirHasSkill(dir) {
			ts.Installed = true
			if b, err := os.ReadFile(filepath.Join(dir, "VERSION")); err == nil {
				ts.InstalledVersion = strings.TrimSpace(string(b))
			}
			ts.Outdated = ts.InstalledVersion == "" || version.CompareSemver(ts.InstalledVersion, version.Version) < 0
		}
		statuses = append(statuses, ts)
	}

	for _, t := range targets {
		checkDir(t.Name, t.SkillDir)
	}
	for _, custom := range st.InstalledSkillDirs {
		if strings.TrimSpace(custom) != "" {
			checkDir("custom", custom)
		}
	}
	return statuses, nil
}

// Uninstall removes managed izhuopian skill directories.
func Uninstall(homeDir, cfgDir, rawTarget string) ([]string, error) {
	if homeDir == "" {
		var err error
		homeDir, err = os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("resolve home directory: %w", err)
		}
	}
	if cfgDir == "" {
		var err error
		cfgDir, err = config.Dir()
		if err != nil {
			return nil, err
		}
	}

	st, _ := config.LoadState(cfgDir)
	targets := KnownTargets(homeDir)
	var toRemove []string

	t := strings.ToLower(strings.TrimSpace(rawTarget))
	if t == "" || t == "all" || t == "auto" {
		seen := make(map[string]bool)
		for _, kt := range targets {
			if dirHasSkill(kt.SkillDir) && !seen[kt.SkillDir] {
				toRemove = append(toRemove, kt.SkillDir)
				seen[kt.SkillDir] = true
			}
		}
		for _, d := range st.InstalledSkillDirs {
			d = filepath.Clean(strings.TrimSpace(d))
			if d != "" && !seen[d] && dirHasSkill(d) {
				toRemove = append(toRemove, d)
				seen[d] = true
			}
		}
	} else {
		resolved, err := resolveTargets(targets, t)
		if err != nil {
			return nil, err
		}
		for _, d := range resolved {
			if dirHasSkill(d) {
				toRemove = append(toRemove, d)
			}
		}
	}

	var removed []string
	removedSet := make(map[string]bool)
	for _, d := range toRemove {
		if err := os.RemoveAll(d); err != nil {
			return removed, fmt.Errorf("remove %s: %w", d, err)
		}
		removed = append(removed, d)
		removedSet[filepath.Clean(d)] = true
	}

	var remaining []string
	for _, d := range st.InstalledSkillDirs {
		if !removedSet[filepath.Clean(d)] {
			remaining = append(remaining, d)
		}
	}
	st.InstalledSkillDirs = remaining
	_ = config.SaveState(cfgDir, st)

	return removed, nil
}

func resolveTargets(targets []Target, raw string) ([]string, error) {
	spec := strings.ToLower(strings.TrimSpace(raw))
	if spec == "" || spec == "auto" {
		var detected []string
		for _, t := range targets {
			if info, err := os.Stat(t.DetectRoot); err == nil && info.IsDir() {
				detected = append(detected, t.SkillDir)
			}
		}
		if len(detected) == 0 {
			return []string{targets[0].SkillDir}, nil
		}
		return detected, nil
	}
	if spec == "all" {
		out := make([]string, 0, len(targets))
		for _, t := range targets {
			out = append(out, t.SkillDir)
		}
		return out, nil
	}

	byName := make(map[string]Target, len(targets))
	for _, t := range targets {
		byName[t.Name] = t
	}
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.Split(spec, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		t, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("unknown skill target %q (expected auto, all, or comma-separated agents,claude,codex,gemini)", name)
		}
		if !seen[t.SkillDir] {
			out = append(out, t.SkillDir)
			seen[t.SkillDir] = true
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no skill targets specified")
	}
	return out, nil
}

func writeEmbeddedSkill(destDir string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create skill dir %s: %w", destDir, err)
	}
	embeddedFS := skills.FS()
	err := fs.WalkDir(embeddedFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(embeddedFS, p)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", p, err)
		}
		target := filepath.Join(destDir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create dir for %s: %w", target, err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(destDir, "VERSION"), []byte(version.Version+"\n"), 0o644); err != nil {
		return fmt.Errorf("write VERSION in %s: %w", destDir, err)
	}
	return nil
}

func dirHasSkill(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "SKILL.md"))
	return err == nil && !info.IsDir()
}

func mergeUniquePaths(existing, added []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, list := range [][]string{existing, added} {
		for _, p := range list {
			c := filepath.Clean(strings.TrimSpace(p))
			if c != "" && !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	sort.Strings(out)
	return out
}
