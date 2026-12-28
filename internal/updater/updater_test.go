package updater

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func buildTestTarGz(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	hdr := &tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(payload)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSelfUpdateVerifyChecksumAndReplace(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho updated\n")
	archive := buildTestTarGz(t, "izhuopian", newBin)
	sum := sha256.Sum256(archive)
	goodHash := hex.EncodeToString(sum[:])

	platformKey := runtime.GOOS + "_" + runtime.GOARCH
	var serveBadHash bool
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/manifest.json":
			hash := goodHash
			if serveBadHash {
				hash = "0000000000000000000000000000000000000000000000000000000000000000"
			}
			_ = json.NewEncoder(w).Encode(Manifest{
				LatestVersion: "9.9.9",
				Assets: map[string]Asset{
					platformKey: {
						URL:    srv.URL + "/asset.tar.gz",
						SHA256: hash,
						Format: "tar.gz",
					},
				},
			})
		case "/asset.tar.gz":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	binPath := filepath.Join(tmp, "izhuopian")
	if err := os.WriteFile(binPath, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Bad checksum MUST fail and leave existing binary untouched.
	serveBadHash = true
	if _, err := SelfUpdate(context.Background(), Options{Mirror: srv.URL, ExecPath: binPath, SkipSync: true}); err == nil {
		t.Fatalf("expected checksum mismatch error")
	}
	if got, _ := os.ReadFile(binPath); string(got) != "old" {
		t.Fatalf("binary modified on bad checksum: %q", string(got))
	}

	// Valid checksum replaces atomically.
	serveBadHash = false
	res, err := SelfUpdate(context.Background(), Options{Mirror: srv.URL, ExecPath: binPath, SkipSync: true})
	if err != nil {
		t.Fatalf("SelfUpdate failed: %v", err)
	}
	if !res.Updated || res.LatestVersion != "9.9.9" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got, _ := os.ReadFile(binPath); !bytes.Equal(got, newBin) {
		t.Fatalf("binary content mismatch: got %q", string(got))
	}
}

func TestGithubAssetFallbackURL(t *testing.T) {
	got := githubAssetFallbackURL("v0.2.0", "https://top9.cc/cli/izhuopian_0.2.0_darwin_arm64.tar.gz")
	want := "https://github.com/imlewc/izhuopian-cli/releases/download/v0.2.0/izhuopian_0.2.0_darwin_arm64.tar.gz"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
