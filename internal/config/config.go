package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DefaultServer is the production i琢片 API base URL.
	DefaultServer = "https://top9.cc"
	// DefaultMirrorURL is the domestic release mirror base URL.
	DefaultMirrorURL = "https://top9.cc/cli"
	// DefaultGitHubRepo hosts official releases and manifest.json.
	DefaultGitHubRepo = "imlewc/izhuopian-cli"
)

// File holds persisted user configuration (0600).
type File struct {
	Server string `json:"server,omitempty"`
	APIKey string `json:"api_key,omitempty"`
}

// State holds non-secret CLI runtime state.
type State struct {
	InstalledSkillDirs []string  `json:"installed_skill_dirs,omitempty"`
	LastUpdateCheck    time.Time `json:"last_update_check,omitempty"`
	LatestKnownVersion string    `json:"latest_known_version,omitempty"`
}

// Effective holds resolved config values along with where they came from.
type Effective struct {
	Server       string
	ServerSource string
	APIKey       string
	APIKeySource string
	ConfigDir    string
	ConfigPath   string
	StatePath    string
}

// Dir returns the config directory ($IZHUOPIAN_CONFIG_DIR or ~/.config/izhuopian).
func Dir() (string, error) {
	if override := strings.TrimSpace(os.Getenv("IZHUOPIAN_CONFIG_DIR")); override != "" {
		return override, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "izhuopian"), nil
}

// Load reads config.json; returns an empty File if it does not exist.
func Load(dir string) (File, error) {
	var cfg File
	p := filepath.Join(dir, "config.json")
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read config %s: %w", p, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", p, err)
	}
	return cfg, nil
}

// Save atomically writes config.json with 0700 dir and 0600 file permissions.
func Save(dir string, cfg File) error {
	return writeAtomicJSON(dir, filepath.Join(dir, "config.json"), cfg, 0o600)
}

// LoadState reads state.json; returns an empty State if missing or unreadable.
func LoadState(dir string) (State, error) {
	var st State
	p := filepath.Join(dir, "state.json")
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return st, nil
		}
		return st, fmt.Errorf("read state %s: %w", p, err)
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("parse state %s: %w", p, err)
	}
	return st, nil
}

// SaveState atomically writes state.json with 0700 dir and 0600 file permissions.
func SaveState(dir string, st State) error {
	return writeAtomicJSON(dir, filepath.Join(dir, "state.json"), st, 0o600)
}

func writeAtomicJSON(dir, path string, v any, mode os.FileMode) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	cleanup = false
	return nil
}

// Resolve merges flag > env > config.json > default and validates the server URL.
func Resolve(flagServer, flagAPIKey string) (Effective, error) {
	dir, err := Dir()
	if err != nil {
		return Effective{}, err
	}
	cfg, err := Load(dir)
	if err != nil {
		return Effective{}, err
	}

	eff := Effective{
		ConfigDir:  dir,
		ConfigPath: filepath.Join(dir, "config.json"),
		StatePath:  filepath.Join(dir, "state.json"),
	}

	// API Key priority: flag > IZHUOPIAN_API_KEY > AI_DOUYIN_API_KEY > config.json
	switch {
	case strings.TrimSpace(flagAPIKey) != "":
		eff.APIKey = strings.TrimSpace(flagAPIKey)
		eff.APIKeySource = "flag"
	case strings.TrimSpace(os.Getenv("IZHUOPIAN_API_KEY")) != "":
		eff.APIKey = strings.TrimSpace(os.Getenv("IZHUOPIAN_API_KEY"))
		eff.APIKeySource = "env:IZHUOPIAN_API_KEY"
	case strings.TrimSpace(os.Getenv("AI_DOUYIN_API_KEY")) != "":
		eff.APIKey = strings.TrimSpace(os.Getenv("AI_DOUYIN_API_KEY"))
		eff.APIKeySource = "env:AI_DOUYIN_API_KEY"
	case strings.TrimSpace(cfg.APIKey) != "":
		eff.APIKey = strings.TrimSpace(cfg.APIKey)
		eff.APIKeySource = "config"
	default:
		eff.APIKeySource = "none"
	}

	// Server URL priority: flag > IZHUOPIAN_SERVER > AI_DOUYIN_BASE_URL > config.json > DefaultServer
	switch {
	case strings.TrimSpace(flagServer) != "":
		eff.Server = strings.TrimSpace(flagServer)
		eff.ServerSource = "flag"
	case strings.TrimSpace(os.Getenv("IZHUOPIAN_SERVER")) != "":
		eff.Server = strings.TrimSpace(os.Getenv("IZHUOPIAN_SERVER"))
		eff.ServerSource = "env:IZHUOPIAN_SERVER"
	case strings.TrimSpace(os.Getenv("AI_DOUYIN_BASE_URL")) != "":
		eff.Server = strings.TrimSpace(os.Getenv("AI_DOUYIN_BASE_URL"))
		eff.ServerSource = "env:AI_DOUYIN_BASE_URL"
	case strings.TrimSpace(cfg.Server) != "":
		eff.Server = strings.TrimSpace(cfg.Server)
		eff.ServerSource = "config"
	default:
		eff.Server = DefaultServer
		eff.ServerSource = "default"
	}

	normalized, err := ValidateServerURL(eff.Server)
	if err != nil {
		return Effective{}, err
	}
	eff.Server = normalized
	return eff, nil
}

// ValidateServerURL requires https:// for remote hosts and allows http:// only for loopback addresses.
func ValidateServerURL(raw string) (string, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", errors.New("server URL must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid server URL %q: %w", raw, err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid server URL %q: missing host", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
		return trimmed, nil
	case "http":
		if isLoopbackHost(u.Hostname()) {
			return trimmed, nil
		}
		return "", fmt.Errorf("insecure server URL %q: remote servers must use https://", raw)
	default:
		return "", fmt.Errorf("invalid server URL %q: unsupported scheme %q", raw, u.Scheme)
	}
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	if h == "localhost" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback()
	}
	return false
}

// MaskAPIKey returns a redacted representation safe for logs and display.
func MaskAPIKey(key string) string {
	k := strings.TrimSpace(key)
	if k == "" {
		return ""
	}
	if len(k) <= 8 {
		return "****"
	}
	return k[:4] + "****" + k[len(k)-4:]
}
