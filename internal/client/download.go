package client

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const browserUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"

// SelectDownloadCandidates selects candidate URLs and matched quality label.
func SelectDownloadCandidates(res *VideoDownloadURLResponse, qualityPref string, strict bool) (candidates []string, matchedQuality string, err error) {
	pref := strings.ToLower(strings.TrimSpace(qualityPref))
	if pref == "" {
		pref = "best"
	}

	if pref != "best" {
		var available []string
		for _, g := range res.DownloadURLsByQuality {
			if len(g.DownloadURLs) == 0 {
				continue
			}
			available = append(available, g.Quality)
			if strings.EqualFold(strings.TrimSpace(g.Quality), pref) {
				return append([]string(nil), g.DownloadURLs...), g.Quality, nil
			}
		}
		if strict {
			if len(available) == 0 {
				return nil, "", fmt.Errorf("requested quality %q not available (no quality groups returned)", qualityPref)
			}
			return nil, "", fmt.Errorf("requested quality %q not available; available qualities: %s", qualityPref, strings.Join(available, ", "))
		}
	}

	for _, g := range res.DownloadURLsByQuality {
		if len(g.DownloadURLs) > 0 {
			return append([]string(nil), g.DownloadURLs...), g.Quality, nil
		}
	}

	var fallback []string
	if strings.TrimSpace(res.DownloadURL) != "" {
		fallback = append(fallback, strings.TrimSpace(res.DownloadURL))
	}
	for _, u := range res.DownloadURLs {
		u = strings.TrimSpace(u)
		if u != "" && !containsString(fallback, u) {
			fallback = append(fallback, u)
		}
	}
	if len(fallback) == 0 {
		return nil, "", fmt.Errorf("no downloadable URLs returned")
	}
	return fallback, "default", nil
}

// DownloadVideo fetches download URLs and streams the selected video to disk safely.
// X-API-Key is ONLY attached when target origin (scheme + host) matches c.BaseURL.
func (c *Client) DownloadVideo(ctx context.Context, videoURL, qualityPref, outputPath string, strictQuality bool) (*DownloadResult, *VideoDownloadURLResponse, error) {
	meta, err := c.GetVideoDownloadURL(ctx, videoURL)
	if err != nil {
		return nil, nil, err
	}
	candidates, matchedQuality, err := SelectDownloadCandidates(meta, qualityPref, strictQuality)
	if err != nil {
		return nil, meta, err
	}

	baseParsed, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, meta, fmt.Errorf("invalid base URL: %w", err)
	}

	var lastErr error
	dlClient := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			if !sameOrigin(baseParsed, req.URL) {
				// Never forward API keys or CLI metadata across origin redirects.
				req.Header.Del("X-API-Key")
				req.Header.Del("X-Izhuopian-Client")
				req.Header.Del("X-Izhuopian-Command")
				req.Header.Set("User-Agent", browserUserAgent)
			}
			return nil
		},
	}
	if c.HTTPClient != nil && c.HTTPClient.Timeout > 0 {
		dlClient.Timeout = c.HTTPClient.Timeout
	}

	for _, rawCandidate := range candidates {
		resolved, err := resolveDownloadURL(baseParsed, rawCandidate)
		if err != nil {
			lastErr = err
			continue
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, resolved.String(), nil)
		if err != nil {
			lastErr = err
			continue
		}

		if sameOrigin(baseParsed, resolved) {
			c.applyClientHeaders(req, true)
		} else {
			// Never leak API keys or CLI command metadata to third-party CDN hosts.
			req.Header.Set("User-Agent", browserUserAgent)
		}

		resp, err := dlClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("download request failed: %w", err)
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("download returned HTTP %d", resp.StatusCode)
			continue
		}

		targetPath, err := chooseOutputPath(outputPath, resp.Header.Get("Content-Disposition"), resolved)
		if err != nil {
			_ = resp.Body.Close()
			return nil, meta, err
		}

		n, err := streamToFileAtomic(targetPath, resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		return &DownloadResult{
			OutputPath:   targetPath,
			Bytes:        n,
			Quality:      matchedQuality,
			SourceURL:    resolved.String(),
			ExtractedURL: meta.ExtractedURL,
			Cost:         meta.Cost,
		}, meta, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("all download candidates failed")
	}
	return nil, meta, lastErr
}

func resolveDownloadURL(base *url.URL, raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid download URL %q: %w", raw, err)
	}
	if !u.IsAbs() {
		u = base.ResolveReference(u)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported download URL scheme %q", u.Scheme)
	}
	return u, nil
}

func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

func chooseOutputPath(requested, contentDisposition string, u *url.URL) (string, error) {
	fileName := ""
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			fileName = sanitizeFileName(params["filename"])
		}
	}
	if fileName == "" && u != nil {
		base := path.Base(u.Path)
		if base != "" && base != "." && base != "/" {
			fileName = sanitizeFileName(base)
		}
	}
	if fileName == "" {
		fileName = "video.mp4"
	}
	if !strings.Contains(fileName, ".") {
		fileName += ".mp4"
	}

	req := strings.TrimSpace(requested)
	if req == "" {
		return fileName, nil
	}
	info, err := os.Stat(req)
	if err == nil && info.IsDir() {
		return filepath.Join(req, fileName), nil
	}
	if strings.HasSuffix(req, string(os.PathSeparator)) {
		return filepath.Join(req, fileName), nil
	}
	return req, nil
}

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	if name == "." || name == ".." {
		return ""
	}
	return name
}

func streamToFileAtomic(targetPath string, r io.Reader) (int64, error) {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, fmt.Errorf("create output directory %s: %w", dir, err)
	}
	partPath := targetPath + ".part"
	f, err := os.Create(partPath)
	if err != nil {
		return 0, fmt.Errorf("create temp file %s: %w", partPath, err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(partPath)
		}
	}()

	n, err := io.Copy(f, r)
	if err != nil {
		_ = f.Close()
		return 0, fmt.Errorf("write video stream: %w", err)
	}
	if err := f.Close(); err != nil {
		return 0, fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(partPath, targetPath); err != nil {
		return 0, fmt.Errorf("move video to %s: %w", targetPath, err)
	}
	cleanup = false
	return n, nil
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}
