package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestGetMeAndLegacyFallback(t *testing.T) {
	t.Run("v1 me endpoint", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/me" || r.Header.Get("X-API-Key") != "sk-test" {
				http.Error(w, "unexpected", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":               7,
				"username":         "alice",
				"email":            "alice@example.com",
				"balance":          100,
				"reservedBalance":  10,
				"availableBalance": 90,
			})
		}))
		defer srv.Close()

		c := New(srv.URL, "sk-test", 5*time.Second)
		me, err := c.GetMe(context.Background())
		if err != nil {
			t.Fatalf("GetMe failed: %v", err)
		}
		if !me.Authenticated || me.LegacyBackend || me.AvailableBalance != 90 || me.Username != "alice" {
			t.Fatalf("unexpected me: %+v", me)
		}
	})

	t.Run("legacy fallback when /api/v1/me is 404", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/v1/me":
				http.NotFound(w, r)
			case "/api/v1/tasks":
				_ = json.NewEncoder(w).Encode(map[string]any{"tasks": []any{}, "total": 0})
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		c := New(srv.URL, "sk-test", 5*time.Second)
		me, err := c.GetMe(context.Background())
		if err != nil {
			t.Fatalf("GetMe fallback failed: %v", err)
		}
		if !me.Authenticated || !me.LegacyBackend {
			t.Fatalf("expected legacy authenticated me, got %+v", me)
		}
	})
}

func TestGetTaskDetailNormalizationAndFallbacks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/tasks/task/task_legacy":
			http.NotFound(w, r)
		case "/api/tasks/task/task_legacy":
			http.NotFound(w, r)
		case "/api/v1/analysis/123":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                 123,
				"task_id":            "task_legacy",
				"status":             "completed",
				"title":              "Demo Video",
				"transcription_text": "hello world",
			})
		case "/api/v1/tasks/task/task_v1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                456,
				"taskId":            "task_v1",
				"status":            "completed",
				"summary":           "short summary",
				"transcriptionText": "full text",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := New(srv.URL, "sk-test", 5*time.Second)

	d1, err := c.GetTaskDetail(context.Background(), "task_legacy", 123)
	if err != nil {
		t.Fatalf("legacy fallback failed: %v", err)
	}
	if d1.TaskID != "task_legacy" || d1.BestResult != "hello world" {
		t.Fatalf("unexpected d1: %+v", d1)
	}

	d2, err := c.GetTaskDetail(context.Background(), "task_v1", 0)
	if err != nil {
		t.Fatalf("v1 detail failed: %v", err)
	}
	if d2.TaskID != "task_v1" || d2.BestResult != "short summary" || d2.TranscriptionText != "full text" {
		t.Fatalf("unexpected d2: %+v", d2)
	}
}

func TestDownloadVideoHeaderIsolation(t *testing.T) {
	var cdnSawAPIKey string
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cdnSawAPIKey = r.Header.Get("X-API-Key")
		if r.URL.Path == "/fail.mp4" {
			http.Error(w, "gone", http.StatusGone)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("cdn-video-bytes"))
	}))
	defer cdn.Close()

	var apiSawAPIKey string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/video/download-url":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["url"] == "https://www.bilibili.com/video/BV1test" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"download_url":  "/api/video/download-file?url=bili",
					"extracted_url": body["url"],
					"cost":          1,
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"download_url": cdn.URL + "/fail.mp4",
				"download_urls_by_quality": []map[string]any{
					{"quality": "1080p", "download_urls": []string{cdn.URL + "/fail.mp4", cdn.URL + "/ok.mp4"}},
					{"quality": "720p", "download_urls": []string{cdn.URL + "/720.mp4"}},
				},
				"extracted_url": body["url"],
				"cost":          1,
			})
		case "/api/video/download-file":
			apiSawAPIKey = r.Header.Get("X-API-Key")
			w.Header().Set("Content-Disposition", `attachment; filename="bili_demo.mp4"`)
			_, _ = w.Write([]byte("same-origin-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer api.Close()

	tmp := t.TempDir()
	c := New(api.URL, "sk-secret-key", 5*time.Second)

	// External CDN: retries fallback URL and MUST NOT send X-API-Key.
	outPath := filepath.Join(tmp, "out.mp4")
	res, _, err := c.DownloadVideo(context.Background(), "https://v.douyin.com/abc/", "1080p", outPath, true)
	if err != nil {
		t.Fatalf("CDN DownloadVideo failed: %v", err)
	}
	if cdnSawAPIKey != "" {
		t.Fatalf("SECURITY: X-API-Key leaked to external CDN: %q", cdnSawAPIKey)
	}
	if res.Quality != "1080p" {
		t.Fatalf("quality = %q, want 1080p", res.Quality)
	}
	data, _ := os.ReadFile(outPath)
	if string(data) != "cdn-video-bytes" {
		t.Fatalf("file content = %q", string(data))
	}

	// Same-origin relative URL: MUST attach X-API-Key and use Content-Disposition filename.
	res2, _, err := c.DownloadVideo(context.Background(), "https://www.bilibili.com/video/BV1test", "best", tmp, false)
	if err != nil {
		t.Fatalf("same-origin DownloadVideo failed: %v", err)
	}
	if apiSawAPIKey != "sk-secret-key" {
		t.Fatalf("expected X-API-Key on same-origin download, got %q", apiSawAPIKey)
	}
	if filepath.Base(res2.OutputPath) != "bili_demo.mp4" {
		t.Fatalf("output path = %q, want bili_demo.mp4", res2.OutputPath)
	}
}

func TestClientTelemetryHeaders(t *testing.T) {
	var (
		gotUA      string
		gotClient  string
		gotCommand string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		gotClient = r.Header.Get("X-Izhuopian-Client")
		gotCommand = r.Header.Get("X-Izhuopian-Command")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "username": "u"})
	}))
	defer srv.Close()

	c := New(srv.URL, "sk-test", 5*time.Second)
	c.Command = "spy"
	if _, err := c.GetMe(context.Background()); err != nil {
		t.Fatalf("GetMe failed: %v", err)
	}
	wantOSArch := "(" + runtime.GOOS + "/" + runtime.GOARCH + ")"
	if !strings.Contains(gotUA, "izhuopian-cli/") || !strings.Contains(gotUA, wantOSArch) {
		t.Fatalf("unexpected User-Agent: %q (want substring %q)", gotUA, wantOSArch)
	}
	if gotClient != "cli" {
		t.Fatalf("X-Izhuopian-Client = %q, want cli", gotClient)
	}
	if gotCommand != "spy" {
		t.Fatalf("X-Izhuopian-Command = %q, want spy", gotCommand)
	}

	c2 := New(srv.URL, "sk-test", 5*time.Second)
	if _, err := c2.GetMe(context.Background()); err != nil {
		t.Fatalf("GetMe without command failed: %v", err)
	}
	if gotCommand != "" {
		t.Fatalf("expected empty X-Izhuopian-Command when unset, got %q", gotCommand)
	}
}
