package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ChatMessage represents a persisted video or article Q&A message.
type ChatMessage struct {
	ID        int64  `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at,omitempty"`
}

// ConversationsResponse wraps GET /api/v1/tasks/:id/conversations.
type ConversationsResponse struct {
	TaskID   string        `json:"task_id"`
	Messages []ChatMessage `json:"messages"`
}

// ChatStreamResult summarizes a completed SSE chat turn.
type ChatStreamResult struct {
	Answer    string `json:"answer"`
	MessageID int64  `json:"message_id,omitempty"`
}

// GetTaskConversations calls GET /api/v1/tasks/:id/conversations.
func (c *Client) GetTaskConversations(ctx context.Context, taskIDOrID string) (*ConversationsResponse, error) {
	p := "/api/v1/tasks/" + url.PathEscape(strings.TrimSpace(taskIDOrID)) + "/conversations"
	var res ConversationsResponse
	if err := c.doJSON(ctx, http.MethodGet, p, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// AskTaskStream calls POST /api/v1/tasks/:id/chat and streams SSE tokens.
func (c *Client) AskTaskStream(ctx context.Context, taskIDOrID, message string, onToken func(string)) (*ChatStreamResult, error) {
	p := "/api/v1/tasks/" + url.PathEscape(strings.TrimSpace(taskIDOrID)) + "/chat"
	return c.postSSEChat(ctx, p, map[string]any{"message": message}, onToken)
}

// TopicArticleCreateRequest is the body for POST /api/v1/tools/douyin-topic-articles.
type TopicArticleCreateRequest struct {
	Topic          string `json:"topic"`
	Count          int    `json:"count,omitempty"`
	SortType       string `json:"sort_type,omitempty"`
	PublishTime    string `json:"publish_time,omitempty"`
	FilterDuration string `json:"filter_duration,omitempty"`
	ContentType    string `json:"content_type,omitempty"`
}

// TopicArticleJob describes a Douyin topic article generation job.
type TopicArticleJob struct {
	ID              uint64 `json:"id"`
	Topic           string `json:"topic"`
	Status          string `json:"status"`
	ProgressPercent int    `json:"progressPercent"`
	ProgressMessage string `json:"progressMessage"`
	Stage           string `json:"stage"`
	ArticleMD       string `json:"articleMd"`
	MaterialsMD     string `json:"materialsMd"`
	ErrorMessage    string `json:"errorMessage"`
	Cost            uint64 `json:"cost"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

// TopicArticleListResponse wraps GET /api/v1/tools/douyin-topic-articles.
type TopicArticleListResponse struct {
	Jobs     []TopicArticleJob `json:"jobs"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
}

// CreateTopicArticle calls POST /api/v1/tools/douyin-topic-articles.
func (c *Client) CreateTopicArticle(ctx context.Context, req TopicArticleCreateRequest) (*TopicArticleJob, error) {
	var res TopicArticleJob
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/tools/douyin-topic-articles", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetTopicArticle calls GET /api/v1/tools/douyin-topic-articles/:id.
func (c *Client) GetTopicArticle(ctx context.Context, id uint64) (*TopicArticleJob, error) {
	var res TopicArticleJob
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tools/douyin-topic-articles/%d", id), nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ListTopicArticles calls GET /api/v1/tools/douyin-topic-articles.
func (c *Client) ListTopicArticles(ctx context.Context, page, pageSize int) (*TopicArticleListResponse, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("pageSize", strconv.Itoa(pageSize))
	}
	p := "/api/v1/tools/douyin-topic-articles"
	if encoded := q.Encode(); encoded != "" {
		p += "?" + encoded
	}
	var res TopicArticleListResponse
	if err := c.doJSON(ctx, http.MethodGet, p, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// SearchWechatArticles calls POST /api/v1/tools/wechat-mp/articles/search.
func (c *Client) SearchWechatArticles(ctx context.Context, keyword string, offset int, sortType string) (map[string]any, error) {
	payload := map[string]any{
		"keyword":   strings.TrimSpace(keyword),
		"offset":    offset,
		"sort_type": sortType,
	}
	var res map[string]any
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/tools/wechat-mp/articles/search", payload, &res); err != nil {
		return nil, err
	}
	return res, nil
}

// WechatAnalysisResponse represents a WeChat article analysis job.
type WechatAnalysisResponse map[string]any

// CreateWechatAnalysis calls POST /api/v1/tools/wechat-mp/analyses.
func (c *Client) CreateWechatAnalysis(ctx context.Context, urls []string, templateID *uint64, prompt string) (WechatAnalysisResponse, error) {
	payload := map[string]any{
		"urls": urls,
	}
	if templateID != nil && *templateID > 0 {
		payload["promptTemplateId"] = *templateID
	}
	if strings.TrimSpace(prompt) != "" {
		payload["customPrompt"] = strings.TrimSpace(prompt)
	}
	var res WechatAnalysisResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/tools/wechat-mp/analyses", payload, &res); err != nil {
		return nil, err
	}
	return res, nil
}

// GetWechatAnalysis calls GET /api/v1/tools/wechat-mp/analyses/:id.
func (c *Client) GetWechatAnalysis(ctx context.Context, id uint64) (WechatAnalysisResponse, error) {
	var res WechatAnalysisResponse
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tools/wechat-mp/analyses/%d", id), nil, &res); err != nil {
		return nil, err
	}
	return res, nil
}

// ListWechatAnalyses calls GET /api/v1/tools/wechat-mp/analyses.
func (c *Client) ListWechatAnalyses(ctx context.Context, page, pageSize int) (map[string]any, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		q.Set("pageSize", strconv.Itoa(pageSize))
	}
	p := "/api/v1/tools/wechat-mp/analyses"
	if encoded := q.Encode(); encoded != "" {
		p += "?" + encoded
	}
	var res map[string]any
	if err := c.doJSON(ctx, http.MethodGet, p, nil, &res); err != nil {
		return nil, err
	}
	return res, nil
}

// AskWechatAnalysisStream calls POST /api/v1/tools/wechat-mp/analyses/:id/messages/stream.
func (c *Client) AskWechatAnalysisStream(ctx context.Context, id uint64, content string, onToken func(string)) (*ChatStreamResult, error) {
	p := fmt.Sprintf("/api/v1/tools/wechat-mp/analyses/%d/messages/stream", id)
	return c.postSSEChat(ctx, p, map[string]any{"content": content}, onToken)
}

func (c *Client) postSSEChat(ctx context.Context, reqPath string, payload map[string]any, onToken func(string)) (*ChatStreamResult, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+reqPath, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	req.Header.Set("X-Izhuopian-Client", "cli")
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request POST %s: %w", reqPath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
		msg := strings.TrimSpace(string(raw))
		var errPayload struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &errPayload) == nil && errPayload.Error != "" {
			msg = errPayload.Error
		}
		return nil, &APIError{StatusCode: resp.StatusCode, Message: msg}
	}

	var answer strings.Builder
	result := &ChatStreamResult{}
	eventName := ""

	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			eventName = ""
			continue
		}
		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		rawData := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if rawData == "" || rawData == "[DONE]" {
			continue
		}
		var evt struct {
			Type      string `json:"type"`
			Content   string `json:"content"`
			Delta     string `json:"delta"`
			Text      string `json:"text"`
			Error     string `json:"error"`
			MessageID int64  `json:"message_id"`
		}
		if err := json.Unmarshal([]byte(rawData), &evt); err != nil {
			continue
		}
		if eventName == "error" || evt.Type == "error" {
			errMsg := evt.Error
			if errMsg == "" {
				errMsg = "stream error"
			}
			return nil, fmt.Errorf("%s", errMsg)
		}
		if eventName == "done" || evt.Type == "done" {
			if evt.MessageID > 0 {
				result.MessageID = evt.MessageID
			}
			continue
		}
		chunk := evt.Content
		if chunk == "" {
			chunk = evt.Delta
		}
		if chunk == "" {
			chunk = evt.Text
		}
		if chunk != "" {
			answer.WriteString(chunk)
			if onToken != nil {
				onToken(chunk)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read stream: %w", err)
	}
	result.Answer = answer.String()
	return result, nil
}
