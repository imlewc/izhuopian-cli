package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/imlewc/izhuopian-cli/internal/config"
	"github.com/imlewc/izhuopian-cli/internal/version"
)

const checkInterval = 24 * time.Hour

// Manifest describes a published CLI release.
type Manifest struct {
	LatestVersion       string           `json:"latest_version"`
	MinSupportedVersion string           `json:"min_supported_version,omitempty"`
	ReleaseNotes        string           `json:"release_notes,omitempty"`
	ReleaseURL          string           `json:"release_url,omitempty"`
	PublishedAt         string           `json:"published_at,omitempty"`
	Assets              map[string]Asset `json:"assets"`
}

// Asset describes a single platform archive.
type Asset struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Format string `json:"format,omitempty"` // tar.gz or zip
}

// Options configures SelfUpdate.
type Options struct {
	CheckOnly  bool
	Force      bool
	Mirror     string
	HTTPClient *http.Client
	ExecPath   string
	SkipSync   bool
}

// Result summarizes a check or update run.
type Result struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	Updated         bool   `json:"updated"`
	BinaryPath      string `json:"binary_path,omitempty"`
	AssetURL        string `json:"asset_url,omitempty"`
	SkillsSynced    bool   `json:"skills_synced,omitempty"`
	SkillSyncOutput string `json:"skill_sync_output,omitempty"`
	ReleaseNotes    string `json:"release_notes,omitempty"`
	ReleaseURL      string `json:"release_url,omitempty"`
}

// PassiveCheck checks for a newer version at most once every 24h without modifying files.
// Errors are silently ignored so normal CLI commands never break offline.
func PassiveCheck(ctx context.Context, cfgDir string) string {
	st, err := config.LoadState(cfgDir)
	if err != nil {
		return ""
	}
	if !st.LastUpdateCheck.IsZero() && time.Since(st.LastUpdateCheck) < checkInterval {
		if st.LatestKnownVersion != "" && version.CompareSemver(version.Version, st.LatestKnownVersion) < 0 {
			return st.LatestKnownVersion
		}
		return ""
	}

	checkCtx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	hc := &http.Client{Timeout: 1500 * time.Millisecond}
	mirror := strings.TrimSpace(os.Getenv("IZHUOPIAN_UPDATE_MIRROR"))
	manifest, err := FetchManifest(checkCtx, hc, mirror)
	st.LastUpdateCheck = time.Now().UTC()
	if err == nil && manifest != nil && manifest.LatestVersion != "" {
		st.LatestKnownVersion = manifest.LatestVersion
	}
	_ = config.SaveState(cfgDir, st)

	if st.LatestKnownVersion != "" && version.CompareSemver(version.Version, st.LatestKnownVersion) < 0 {
		return st.LatestKnownVersion
	}
	return ""
}

// FetchManifest fetches manifest.json from an explicit mirror, or tries the domestic mirror
// first (fast timeout) before falling back to GitHub Releases and the GitHub API.
func FetchManifest(ctx context.Context, hc *http.Client, mirror string) (*Manifest, error) {
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	m := strings.TrimRight(strings.TrimSpace(mirror), "/")
	if m != "" {
		return getManifestJSON(ctx, hc, m+"/manifest.json")
	}

	if config.DefaultMirrorURL != "" {
		mirrorCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		manifest, err := getManifestJSON(mirrorCtx, hc, strings.TrimRight(config.DefaultMirrorURL, "/")+"/manifest.json")
		cancel()
		if err == nil {
			return manifest, nil
		}
	}

	primaryURL := fmt.Sprintf("https://github.com/%s/releases/latest/download/manifest.json", config.DefaultGitHubRepo)
	manifest, err := getManifestJSON(ctx, hc, primaryURL)
	if err == nil {
		return manifest, nil
	}
	return fetchFromGitHubAPI(ctx, hc)
}

func getManifestJSON(ctx context.Context, hc *http.Client, manifestURL string) (*Manifest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "izhuopian-cli/"+version.Version)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("manifest returned HTTP %d from %s", resp.StatusCode, manifestURL)
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2*1024*1024)).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	if strings.TrimSpace(m.LatestVersion) == "" {
		return nil, fmt.Errorf("manifest missing latest_version")
	}
	return &m, nil
}

func fetchFromGitHubAPI(ctx context.Context, hc *http.Client) (*Manifest, error) {
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", config.DefaultGitHubRepo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "izhuopian-cli/"+version.Version)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("GitHub releases API returned HTTP %d", resp.StatusCode)
	}
	var rel struct {
		TagName     string `json:"tag_name"`
		Body        string `json:"body"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4*1024*1024)).Decode(&rel); err != nil {
		return nil, err
	}
	checksums := make(map[string]string)
	for _, a := range rel.Assets {
		if a.Name == "checksums.txt" {
			if cMap, err := fetchChecksums(ctx, hc, a.BrowserDownloadURL); err == nil {
				checksums = cMap
			}
			break
		}
	}
	assets := make(map[string]Asset)
	for _, a := range rel.Assets {
		key, format := parseAssetPlatform(a.Name)
		if key == "" {
			continue
		}
		assets[key] = Asset{
			URL:    a.BrowserDownloadURL,
			SHA256: checksums[a.Name],
			Format: format,
		}
	}
	return &Manifest{
		LatestVersion: version.Normalize(rel.TagName),
		ReleaseNotes:  rel.Body,
		ReleaseURL:    rel.HTMLURL,
		PublishedAt:   rel.PublishedAt,
		Assets:        assets,
	}, nil
}

func fetchChecksums(ctx context.Context, hc *http.Client, url string) (map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("checksums HTTP %d", resp.StatusCode)
	}
	out := make(map[string]string)
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 {
			out[strings.TrimPrefix(fields[1], "*")] = strings.ToLower(fields[0])
		}
	}
	return out, sc.Err()
}

func parseAssetPlatform(name string) (key, format string) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".tar.gz"):
		format = "tar.gz"
		lower = strings.TrimSuffix(lower, ".tar.gz")
	case strings.HasSuffix(lower, ".zip"):
		format = "zip"
		lower = strings.TrimSuffix(lower, ".zip")
	default:
		return "", ""
	}
	parts := strings.Split(lower, "_")
	if len(parts) < 2 {
		return "", ""
	}
	goos := parts[len(parts)-2]
	goarch := parts[len(parts)-1]
	return goos + "_" + goarch, format
}

// SelfUpdate checks for updates and optionally downloads, verifies SHA256, replaces the binary, and syncs installed skills.
func SelfUpdate(ctx context.Context, opts Options) (*Result, error) {
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 2 * time.Minute}
	}
	mirror := strings.TrimSpace(opts.Mirror)
	if mirror == "" {
		mirror = strings.TrimSpace(os.Getenv("IZHUOPIAN_UPDATE_MIRROR"))
	}

	manifest, err := FetchManifest(ctx, hc, mirror)
	if err != nil {
		return nil, err
	}

	updateAvail := version.CompareSemver(version.Version, manifest.LatestVersion) < 0
	res := &Result{
		CurrentVersion:  version.Version,
		LatestVersion:   manifest.LatestVersion,
		UpdateAvailable: updateAvail,
		ReleaseNotes:    manifest.ReleaseNotes,
		ReleaseURL:      manifest.ReleaseURL,
	}

	if opts.CheckOnly || (!updateAvail && !opts.Force) {
		return res, nil
	}

	platformKey := runtime.GOOS + "_" + runtime.GOARCH
	asset, ok := manifest.Assets[platformKey]
	if !ok {
		return res, fmt.Errorf("no release asset found for platform %s", platformKey)
	}
	expectedHash := strings.ToLower(strings.TrimSpace(asset.SHA256))
	if expectedHash == "" {
		return res, fmt.Errorf("refusing to update: missing SHA256 checksum for %s", platformKey)
	}
	res.AssetURL = asset.URL

	archiveBytes, err := downloadAssetVerified(ctx, hc, asset.URL, expectedHash)
	if err != nil && mirror == "" {
		if fallbackURL := githubAssetFallbackURL(manifest.LatestVersion, asset.URL); fallbackURL != "" && fallbackURL != asset.URL {
			if fbBytes, fbErr := downloadAssetVerified(ctx, hc, fallbackURL, expectedHash); fbErr == nil {
				archiveBytes = fbBytes
				res.AssetURL = fallbackURL
				err = nil
			}
		}
	}
	if err != nil {
		return res, err
	}

	binName := "izhuopian"
	if runtime.GOOS == "windows" {
		binName = "izhuopian.exe"
	}
	format := asset.Format
	if format == "" {
		if strings.HasSuffix(strings.ToLower(asset.URL), ".zip") {
			format = "zip"
		} else {
			format = "tar.gz"
		}
	}
	binBytes, err := extractBinary(archiveBytes, format, binName)
	if err != nil {
		return res, err
	}

	execPath := opts.ExecPath
	if execPath == "" {
		rawExec, err := os.Executable()
		if err != nil {
			return res, fmt.Errorf("resolve executable path: %w", err)
		}
		execPath, err = filepath.EvalSymlinks(rawExec)
		if err != nil {
			execPath = rawExec
		}
	}

	if err := replaceBinaryAtomic(execPath, binBytes); err != nil {
		return res, err
	}
	res.Updated = true
	res.BinaryPath = execPath

	if !opts.SkipSync {
		cmd := exec.CommandContext(ctx, execPath, "skill", "install", "--sync", "--output", "json")
		out, syncErr := cmd.CombinedOutput()
		if syncErr == nil {
			res.SkillsSynced = true
		} else {
			res.SkillSyncOutput = strings.TrimSpace(string(out))
		}
	}

	return res, nil
}

func githubAssetFallbackURL(latestVersion, assetURL string) string {
	ver := version.Normalize(latestVersion)
	if ver == "" {
		return ""
	}
	base := ""
	if u, err := url.Parse(strings.TrimSpace(assetURL)); err == nil && u.Path != "" {
		base = path.Base(u.Path)
	} else {
		base = path.Base(strings.TrimSpace(assetURL))
	}
	if base == "" || base == "." || base == "/" {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s/%s", config.DefaultGitHubRepo, ver, base)
}

func downloadAssetVerified(ctx context.Context, hc *http.Client, url, expectedSHA256 string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "izhuopian-cli/"+version.Version)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download release asset: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("download release asset returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 100*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read release asset: %w", err)
	}
	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actual, expectedSHA256) {
		return nil, fmt.Errorf("SHA256 checksum mismatch: got %s, want %s", actual, expectedSHA256)
	}
	return data, nil
}

func extractBinary(archive []byte, format, wantName string) ([]byte, error) {
	switch format {
	case "tar.gz":
		gzr, err := gzip.NewReader(bytes.NewReader(archive))
		if err != nil {
			return nil, fmt.Errorf("open gzip archive: %w", err)
		}
		defer gzr.Close()
		tr := tar.NewReader(gzr)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("read tar entry: %w", err)
			}
			if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == wantName {
				return io.ReadAll(io.LimitReader(tr, 100*1024*1024))
			}
		}
		return nil, fmt.Errorf("binary %q not found in tar.gz archive", wantName)
	case "zip":
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("open zip archive: %w", err)
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) == wantName {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				data, err := io.ReadAll(io.LimitReader(rc, 100*1024*1024))
				_ = rc.Close()
				return data, err
			}
		}
		return nil, fmt.Errorf("binary %q not found in zip archive", wantName)
	default:
		return nil, fmt.Errorf("unsupported archive format %q", format)
	}
}

func replaceBinaryAtomic(targetPath string, content []byte) error {
	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".izhuopian-update-*")
	if err != nil {
		return fmt.Errorf("create temp binary in %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp binary: %w", err)
	}
	if err := tmp.Chmod(0o755); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp binary: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp binary: %w", err)
	}
	if err := os.Rename(tmpName, targetPath); err != nil {
		return fmt.Errorf("replace binary %s: %w", targetPath, err)
	}
	cleanup = false
	return nil
}
