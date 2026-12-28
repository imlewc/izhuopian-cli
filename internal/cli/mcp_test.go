package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMCPUpsertInspectRemove(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "mcp.json")

	// Pre-populate unrelated key to ensure safe merge.
	initial := map[string]any{
		"theme": "dark",
		"mcpServers": map[string]any{
			"other": map[string]any{"url": "https://example.com/mcp"},
		},
	}
	raw, _ := json.Marshal(initial)
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := upsertMCPServer(cfgPath, "izhuopian", "https://top9.cc/api/mcp", "sk_test123"); err != nil {
		t.Fatalf("upsert failed: %v", err)
	}
	ok, gotURL := inspectMCPServer(cfgPath, "izhuopian")
	if !ok || gotURL != "https://top9.cc/api/mcp" {
		t.Fatalf("unexpected inspect result: ok=%v url=%q", ok, gotURL)
	}
	if otherOK, _ := inspectMCPServer(cfgPath, "other"); !otherOK {
		t.Fatalf("unrelated MCP server entry was clobbered")
	}

	removed, err := removeMCPServer(cfgPath, "izhuopian")
	if err != nil || !removed {
		t.Fatalf("remove failed: removed=%v err=%v", removed, err)
	}
	if ok, _ := inspectMCPServer(cfgPath, "izhuopian"); ok {
		t.Fatalf("izhuopian entry should be removed")
	}
}
