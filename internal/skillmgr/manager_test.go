package skillmgr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/imlewc/izhuopian-cli/internal/version"
)

func TestInstallSyncStatusUninstall(t *testing.T) {
	home := t.TempDir()
	cfgDir := t.TempDir()

	// Create .claude root so auto-detect picks agents fallback? No, it should pick .claude.
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Sync before install should be a no-op.
	syncEmpty, err := Install(InstallOptions{HomeDir: home, ConfigDir: cfgDir, SyncOnly: true})
	if err != nil {
		t.Fatalf("SyncOnly failed: %v", err)
	}
	if !syncEmpty.Skipped || len(syncEmpty.Synced) != 0 {
		t.Fatalf("expected skipped empty sync, got %+v", syncEmpty)
	}

	// Auto install detects ~/.claude.
	res, err := Install(InstallOptions{HomeDir: home, ConfigDir: cfgDir, Target: "auto"})
	if err != nil {
		t.Fatalf("Install auto failed: %v", err)
	}
	wantClaude := filepath.Join(home, ".claude", "skills", SkillName)
	if len(res.Installed) != 1 || res.Installed[0] != wantClaude {
		t.Fatalf("installed = %v, want [%s]", res.Installed, wantClaude)
	}

	// Simulate older VERSION on disk, verify Status flags it outdated.
	if err := os.WriteFile(filepath.Join(wantClaude, "VERSION"), []byte("0.0.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	statuses, err := Status(home, cfgDir)
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}
	foundOutdated := false
	for _, s := range statuses {
		if s.SkillDir == wantClaude {
			if !s.Installed || !s.Outdated || s.InstalledVersion != "0.0.1" {
				t.Fatalf("unexpected claude status: %+v", s)
			}
			foundOutdated = true
		}
	}
	if !foundOutdated {
		t.Fatalf("did not find claude target in status: %+v", statuses)
	}

	// Sync upgrades it back to embedded version.
	syncRes, err := Install(InstallOptions{HomeDir: home, ConfigDir: cfgDir, SyncOnly: true})
	if err != nil {
		t.Fatalf("SyncOnly upgrade failed: %v", err)
	}
	if len(syncRes.Synced) != 1 || syncRes.Synced[0] != wantClaude {
		t.Fatalf("synced = %v, want [%s]", syncRes.Synced, wantClaude)
	}
	verBytes, _ := os.ReadFile(filepath.Join(wantClaude, "VERSION"))
	if strings.TrimSpace(string(verBytes)) != version.Version {
		t.Fatalf("VERSION after sync = %q, want %q", string(verBytes), version.Version)
	}

	// Uninstall removes it.
	removed, err := Uninstall(home, cfgDir, "all")
	if err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if len(removed) != 1 || removed[0] != wantClaude {
		t.Fatalf("removed = %v, want [%s]", removed, wantClaude)
	}
	if _, err := os.Stat(wantClaude); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be deleted", wantClaude)
	}
}
