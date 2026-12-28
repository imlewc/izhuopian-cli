package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/output"
)

type mcpTarget struct {
	Name string
	Path string
}

func resolveMCPTargets(targetFlag string) ([]mcpTarget, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}
	desktopPath := filepath.Join(home, ".config", "Claude", "claude_desktop_config.json")
	if runtime.GOOS == "darwin" {
		desktopPath = filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json")
	} else if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			desktopPath = filepath.Join(appData, "Claude", "claude_desktop_config.json")
		}
	}

	all := map[string]mcpTarget{
		"claude-code":    {Name: "claude-code", Path: filepath.Join(home, ".claude.json")},
		"claude-desktop": {Name: "claude-desktop", Path: desktopPath},
		"cursor":         {Name: "cursor", Path: filepath.Join(home, ".cursor", "mcp.json")},
	}

	switch strings.ToLower(strings.TrimSpace(targetFlag)) {
	case "", "all":
		return []mcpTarget{all["claude-code"], all["claude-desktop"], all["cursor"]}, nil
	case "claude-code", "claude-desktop", "cursor":
		return []mcpTarget{all[strings.ToLower(strings.TrimSpace(targetFlag))]}, nil
	default:
		return nil, fmt.Errorf("invalid --target %q (expected all, claude-code, claude-desktop, or cursor)", targetFlag)
	}
}

func newMCPCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Configure the remote i琢片 MCP Server for Claude Code, Claude Desktop, and Cursor",
	}

	var target string
	var endpoint string
	var name string
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Write remote i琢片 MCP server config with your API Key",
		Run: func(cmd *cobra.Command, args []string) {
			apiKey := strings.TrimSpace(app.eff.APIKey)
			if apiKey == "" {
				app.ExitCode = app.printer.Error(
					output.ExitAuthFailed,
					"missing_api_key",
					"API Key not configured. Run `izhuopian auth login` first or pass --api-key.",
					0,
				)
				return
			}
			targets, err := resolveMCPTargets(target)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_target", err.Error(), 0)
				return
			}
			ep := strings.TrimSpace(endpoint)
			if ep == "" {
				ep = strings.TrimRight(app.eff.Server, "/") + "/api/mcp"
			}
			serverName := strings.TrimSpace(name)
			if serverName == "" {
				serverName = "izhuopian"
			}

			var updated []map[string]string
			for _, t := range targets {
				if err := upsertMCPServer(t.Path, serverName, ep, apiKey); err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "mcp_install_failed", fmt.Sprintf("%s: %v", t.Name, err), 0)
					return
				}
				updated = append(updated, map[string]string{
					"target": t.Name,
					"path":   t.Path,
					"name":   serverName,
					"url":    ep,
				})
			}

			payload := map[string]any{
				"installed": true,
				"name":      serverName,
				"endpoint":  ep,
				"api_key":   config.MaskAPIKey(apiKey),
				"targets":   updated,
			}
			app.ExitCode = app.printer.Success(payload, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "Configured remote MCP server %q -> %s (key: %s):\n", serverName, ep, config.MaskAPIKey(apiKey))
				for _, u := range updated {
					_, _ = fmt.Fprintf(w, "- %-14s %s\n", u["target"], u["path"])
				}
			})
		},
	}
	installCmd.Flags().StringVar(&target, "target", "all", "Target client: all, claude-code, claude-desktop, or cursor")
	installCmd.Flags().StringVar(&endpoint, "endpoint", "", "Remote MCP endpoint URL (default <server>/api/mcp)")
	installCmd.Flags().StringVar(&name, "name", "izhuopian", "MCP server entry name")

	var statusTarget string
	var statusName string
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Check whether i琢片 MCP server is configured in local AI clients",
		Run: func(cmd *cobra.Command, args []string) {
			targets, err := resolveMCPTargets(statusTarget)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_target", err.Error(), 0)
				return
			}
			serverName := strings.TrimSpace(statusName)
			if serverName == "" {
				serverName = "izhuopian"
			}
			var entries []map[string]any
			for _, t := range targets {
				configured, urlVal := inspectMCPServer(t.Path, serverName)
				entries = append(entries, map[string]any{
					"target":     t.Name,
					"path":       t.Path,
					"configured": configured,
					"url":        urlVal,
				})
			}
			app.ExitCode = app.printer.Success(map[string]any{"name": serverName, "targets": entries}, func(w io.Writer) {
				for _, e := range entries {
					state := "not configured"
					if e["configured"].(bool) {
						state = fmt.Sprintf("configured (%s)", e["url"])
					}
					_, _ = fmt.Fprintf(w, "- %-14s %s [%s]\n", e["target"], state, e["path"])
				}
			})
		},
	}
	statusCmd.Flags().StringVar(&statusTarget, "target", "all", "Target client: all, claude-code, claude-desktop, or cursor")
	statusCmd.Flags().StringVar(&statusName, "name", "izhuopian", "MCP server entry name")

	var uninstallTarget string
	var uninstallName string
	uninstallCmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the i琢片 MCP server entry from local AI clients",
		Run: func(cmd *cobra.Command, args []string) {
			targets, err := resolveMCPTargets(uninstallTarget)
			if err != nil {
				app.ExitCode = app.printer.Error(output.ExitUsage, "invalid_target", err.Error(), 0)
				return
			}
			serverName := strings.TrimSpace(uninstallName)
			if serverName == "" {
				serverName = "izhuopian"
			}
			var removed []string
			for _, t := range targets {
				didRemove, err := removeMCPServer(t.Path, serverName)
				if err != nil {
					app.ExitCode = app.printer.Error(output.ExitError, "mcp_uninstall_failed", fmt.Sprintf("%s: %v", t.Name, err), 0)
					return
				}
				if didRemove {
					removed = append(removed, t.Path)
				}
			}
			app.ExitCode = app.printer.Success(map[string]any{"name": serverName, "removed": removed}, func(w io.Writer) {
				if len(removed) == 0 {
					_, _ = fmt.Fprintf(w, "No MCP entry named %q found.\n", serverName)
					return
				}
				for _, p := range removed {
					_, _ = fmt.Fprintf(w, "Removed %q from %s\n", serverName, p)
				}
			})
		},
	}
	uninstallCmd.Flags().StringVar(&uninstallTarget, "target", "all", "Target client: all, claude-code, claude-desktop, or cursor")
	uninstallCmd.Flags().StringVar(&uninstallName, "name", "izhuopian", "MCP server entry name")

	cmd.AddCommand(installCmd, statusCmd, uninstallCmd)
	return cmd
}

func upsertMCPServer(filePath, serverName, endpoint, apiKey string) error {
	root := make(map[string]any)
	raw, err := os.ReadFile(filePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &root); err != nil {
			return fmt.Errorf("parse existing JSON: %w", err)
		}
	}
	servers, _ := root["mcpServers"].(map[string]any)
	if servers == nil {
		servers = make(map[string]any)
	}
	servers[serverName] = map[string]any{
		"type": "http",
		"url":  endpoint,
		"headers": map[string]string{
			"Authorization": "Bearer " + apiKey,
		},
	}
	root["mcpServers"] = servers

	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(filePath), ".mcp-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, filePath); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func inspectMCPServer(filePath, serverName string) (bool, string) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return false, ""
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, ""
	}
	servers, _ := root["mcpServers"].(map[string]any)
	entry, ok := servers[serverName].(map[string]any)
	if !ok {
		return false, ""
	}
	u, _ := entry["url"].(string)
	return true, u
}

func removeMCPServer(filePath, serverName string) (bool, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return false, fmt.Errorf("parse existing JSON: %w", err)
	}
	servers, _ := root["mcpServers"].(map[string]any)
	if _, exists := servers[serverName]; !exists {
		return false, nil
	}
	delete(servers, serverName)
	root["mcpServers"] = servers

	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return false, err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(filePath), ".mcp-tmp-*")
	if err != nil {
		return false, err
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return false, err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return false, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return false, err
	}
	if err := os.Rename(tmpName, filePath); err != nil {
		_ = os.Remove(tmpName)
		return false, err
	}
	return true, nil
}
