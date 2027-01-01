package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/imlewc/izhuopian-cli/internal/version"
)

// APIError represents a non-2xx HTTP response from the backend.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("HTTP %d", e.StatusCode)
}

// IsNotFound reports whether err is a 404 APIError.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// IsAuthError reports whether err is a 401 APIError.
func IsAuthError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusUnauthorized
}

// IsInsufficientBalance reports whether err is a 402 APIError.
func IsInsufficientBalance(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusPaymentRequired
}

// Client is an HTTP client for the i琢片 API.
type Client struct {
	BaseURL    string
	APIKey     string
	Command    string
	HTTPClient *http.Client
	UserAgent  string
}

// New constructs a Client with sane defaults.
func New(baseURL, apiKey string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Client{
		BaseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey:     strings.TrimSpace(apiKey),
		HTTPClient: &http.Client{Timeout: timeout},
		UserAgent:  fmt.Sprintf("izhuopian-cli/%s (%s/%s)", version.Version, runtime.GOOS, runtime.GOARCH),
	}
}

func (c *Client) applyClientHeaders(req *http.Request, withAPIKey bool) {
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	req.Header.Set("X-Izhuopian-Client", "cli")
	if cmd := strings.TrimSpace(c.Command); cmd != "" {
		req.Header.Set("X-Izhuopian-Command", cmd)
	}
	if withAPIKey && c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	c.applyClientHeaders(req, true)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return fmt.Errorf("read response %s %s: %w", method, path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Message:    strings.TrimSpace(string(data)),
		}
		var errPayload struct {
			Code  string `json:"code"`
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &errPayload) == nil {
			if errPayload.Code != "" {
				apiErr.Code = errPayload.Code
			}
			if errPayload.Error != "" {
				apiErr.Message = errPayload.Error
			}
		}
		if apiErr.Code == "" {
			switch resp.StatusCode {
			case http.StatusUnauthorized:
				apiErr.Code = "unauthorized"
			case http.StatusPaymentRequired:
				apiErr.Code = "insufficient_balance"
			case http.StatusNotFound:
				apiErr.Code = "not_found"
			default:
				apiErr.Code = "api_error"
			}
		}
		return apiErr
	}

	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response %s %s: %w", method, path, err)
		}
	}
	return nil
}

// GetMe checks API Key validity and retrieves account balance when supported by the backend.
func (c *Client) GetMe(ctx context.Context) (*MeInfo, error) {
	var raw struct {
		ID                    uint64 `json:"id"`
		Username              string `json:"username"`
		Email                 string `json:"email"`
		Balance               int64  `json:"balance"`
		ReservedBalance       int64  `json:"reservedBalance"`
		AvailableBalance      int64  `json:"availableBalance"`
		DefaultTaskVisibility string `json:"defaultTaskVisibility"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/api/v1/me", nil, &raw)
	if err == nil {
		avail := raw.AvailableBalance
		if avail == 0 && raw.Balance > raw.ReservedBalance {
			avail = raw.Balance - raw.ReservedBalance
		}
		return &MeInfo{
			Authenticated:         true,
			ID:                    raw.ID,
			Username:              raw.Username,
			Email:                 raw.Email,
			Balance:               raw.Balance,
			ReservedBalance:       raw.ReservedBalance,
			AvailableBalance:      avail,
			DefaultTaskVisibility: raw.DefaultTaskVisibility,
		}, nil
	}
	if !IsNotFound(err) {
		return nil, err
	}

	// Backward compatibility for backends without GET /api/v1/me yet.
	if _, fallbackErr := c.ListTasks(ctx, 1, 1, ""); fallbackErr != nil {
		return nil, fallbackErr
	}
	return &MeInfo{
		Authenticated: true,
		LegacyBackend: true,
		Note:          "API Key verified via /api/v1/tasks (server does not expose /api/v1/me yet).",
	}, nil
}

// SubmitOptions configures a video analysis request.
type SubmitOptions struct {
	Mode           string
	ForceReanalyze bool
}

// SubmitAnalysis calls POST /api/v1/analysis.
func (c *Client) SubmitAnalysis(ctx context.Context, videoURL string, forceReanalyze bool) (*SubmitAnalysisResponse, error) {
	return c.SubmitAnalysisWithOptions(ctx, videoURL, SubmitOptions{ForceReanalyze: forceReanalyze})
}

// SubmitAnalysisWithOptions calls POST /api/v1/analysis with optional mode.
func (c *Client) SubmitAnalysisWithOptions(ctx context.Context, videoURL string, opts SubmitOptions) (*SubmitAnalysisResponse, error) {
	payload := map[string]any{
		"url":             videoURL,
		"force_reanalyze": opts.ForceReanalyze,
	}
	if strings.TrimSpace(opts.Mode) != "" {
		payload["mode"] = strings.TrimSpace(opts.Mode)
	}
	var res SubmitAnalysisResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/analysis", payload, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// BatchSubmitItem represents one item returned from POST /api/v1/analysis/batch.
type BatchSubmitItem struct {
	Input        string         `json:"input"`
	ExtractedURL string         `json:"extracted_url,omitempty"`
	Reused       bool           `json:"reused,omitempty"`
	Skipped      bool           `json:"skipped,omitempty"`
	Error        string         `json:"error,omitempty"`
	Analysis     AnalysisDetail `json:"analysis,omitempty"`
}

// BatchSubmitResponse wraps POST /api/v1/analysis/batch.
type BatchSubmitResponse struct {
	Total       int               `json:"total"`
	Submitted   int               `json:"submitted"`
	Reused      int               `json:"reused"`
	Failed      int               `json:"failed"`
	Items       []BatchSubmitItem `json:"items"`
	Mode        string            `json:"mode,omitempty"`
	RawMessages json.RawMessage   `json:"-"`
}

// BatchSubmitAnalyses calls POST /api/v1/analysis/batch (max 20 URLs per call).
func (c *Client) BatchSubmitAnalyses(ctx context.Context, urls []string, mode string, force bool) (*BatchSubmitResponse, error) {
	payload := map[string]any{
		"urls":            urls,
		"force_reanalyze": force,
	}
	if strings.TrimSpace(mode) != "" {
		payload["mode"] = strings.TrimSpace(mode)
	}
	var res BatchSubmitResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/analysis/batch", payload, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// BatchQueryResponse wraps POST /api/v1/analysis/batch/query.
type BatchQueryResponse struct {
	Items []AnalysisDetail `json:"items"`
}

// BatchQueryAnalyses calls POST /api/v1/analysis/batch/query (max 50 items per call).
func (c *Client) BatchQueryAnalyses(ctx context.Context, analysisIDs []uint64, taskIDs []string) (*BatchQueryResponse, error) {
	payload := map[string]any{}
	if len(analysisIDs) > 0 {
		payload["analysis_ids"] = analysisIDs
	}
	if len(taskIDs) > 0 {
		payload["task_ids"] = taskIDs
	}
	var res BatchQueryResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/analysis/batch/query", payload, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetTaskDetail retrieves an analysis task by task_id and/or numeric analysis ID.
// Handles backward-compatibility with pre-PR backends that lack /api/v1/tasks/:id.
func (c *Client) GetTaskDetail(ctx context.Context, taskID string, analysisID uint64) (*AnalysisDetail, error) {
	tid := strings.TrimSpace(taskID)
	var detail AnalysisDetail

	if tid != "" {
		escaped := url.PathEscape(tid)
		err := c.doJSON(ctx, http.MethodGet, "/api/v1/tasks/task/"+escaped, nil, &detail)
		if err == nil {
			return &detail, nil
		}
		if !IsNotFound(err) {
			return nil, err
		}

		err = c.doJSON(ctx, http.MethodGet, "/api/tasks/task/"+escaped, nil, &detail)
		if err == nil {
			return &detail, nil
		}
		if !IsNotFound(err) {
			return nil, err
		}

		if analysisID > 0 {
			err = c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/analysis/%d", analysisID), nil, &detail)
			if err == nil {
				return &detail, nil
			}
		}
		return nil, err
	}

	if analysisID > 0 {
		err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%d", analysisID), nil, &detail)
		if err == nil {
			return &detail, nil
		}
		if !IsNotFound(err) {
			return nil, err
		}
		if err2 := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/analysis/%d", analysisID), nil, &detail); err2 != nil {
			return nil, err2
		}
		return &detail, nil
	}

	return nil, errors.New("task_id or analysis_id is required")
}

// ListTasks calls GET /api/v1/tasks.
func (c *Client) ListTasks(ctx context.Context, page, pageSize int, status string) (*TaskListResponse, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("pageSize", strconv.Itoa(pageSize))
	}
	if strings.TrimSpace(status) != "" {
		q.Set("status", strings.TrimSpace(status))
	}
	path := "/api/v1/tasks"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	var res TaskListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetVideoDownloadURL calls POST /api/v1/video/download-url.
func (c *Client) GetVideoDownloadURL(ctx context.Context, videoURL string) (*VideoDownloadURLResponse, error) {
	var res VideoDownloadURLResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/video/download-url", map[string]string{"url": videoURL}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetDouyinUserPosts calls POST /api/v1/douyin/user-post-videos.
func (c *Client) GetDouyinUserPosts(ctx context.Context, req DouyinUserPostsRequest) (*DouyinUserPostsResponse, error) {
	var res DouyinUserPostsResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/douyin/user-post-videos", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
