package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateServerURL(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"https://top9.cc", "https://top9.cc"},
		{"https://top9.cc/", "https://top9.cc"},
		{"http://localhost:18088", "http://localhost:18088"},
		{"http://127.0.0.1:18088/", "http://127.0.0.1:18088"},
		{"http://[::1]:18088", "http://[::1]:18088"},
	}
	for _, tc := range valid {
		got, err := ValidateServerURL(tc.in)
		if err != nil {
			t.Errorf("ValidateServerURL(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ValidateServerURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	invalid := []string{
		"",
		"http://top9.cc",
		"http://example.com:8080",
		"ftp://top9.cc",
		"top9.cc",
	}
	for _, in := range invalid {
		if _, err := ValidateServerURL(in); err == nil {
			t.Errorf("ValidateServerURL(%q) expected error, got nil", in)
		}
	}
}

func TestMaskAPIKey(t *testing.T) {
	if got := MaskAPIKey(""); got != "" {
		t.Errorf("got %q, want empty", got)
	}
	if got := MaskAPIKey("short"); got != "****" {
		t.Errorf("got %q, want ****", got)
	}
	if got := MaskAPIKey("sk_1234567890abcdef"); got != "sk_1****cdef" {
		t.Errorf("got %q, want sk_1****cdef", got)
	}
}

func TestSaveAndResolvePriority(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("IZHUOPIAN_CONFIG_DIR", tmp)
	t.Setenv("IZHUOPIAN_API_KEY", "")
	t.Setenv("AI_DOUYIN_API_KEY", "")
	t.Setenv("IZHUOPIAN_SERVER", "")
	t.Setenv("AI_DOUYIN_BASE_URL", "")

	if err := Save(tmp, File{Server: "https://top9.cc", APIKey: "sk_from_config_1234"}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(filepath.Join(tmp, "config.json"))
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("config.json perm = %o, want 600", perm)
	}

	eff, err := Resolve("", "")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if eff.APIKey != "sk_from_config_1234" || eff.APIKeySource != "config" {
		t.Fatalf("unexpected api key resolution: %+v", eff)
	}

	t.Setenv("AI_DOUYIN_API_KEY", "sk_from_legacy_env")
	eff, err = Resolve("", "")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if eff.APIKey != "sk_from_legacy_env" || eff.APIKeySource != "env:AI_DOUYIN_API_KEY" {
		t.Fatalf("unexpected legacy env resolution: %+v", eff)
	}

	t.Setenv("IZHUOPIAN_API_KEY", "sk_from_env")
	eff, err = Resolve("", "")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if eff.APIKey != "sk_from_env" || eff.APIKeySource != "env:IZHUOPIAN_API_KEY" {
		t.Fatalf("unexpected env resolution: %+v", eff)
	}

	eff, err = Resolve("http://127.0.0.1:18088", "sk_from_flag")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if eff.APIKey != "sk_from_flag" || eff.APIKeySource != "flag" {
		t.Fatalf("unexpected flag resolution: %+v", eff)
	}
	if eff.Server != "http://127.0.0.1:18088" || eff.ServerSource != "flag" {
		t.Fatalf("unexpected server flag resolution: %+v", eff)
	}
}
