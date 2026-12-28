package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WechatQRInfo describes a temporary PC WeChat Official Account login QR code.
type WechatQRInfo struct {
	Scene    string `json:"scene"`
	ImageURL string `json:"imageUrl"`
	QRURL    string `json:"qrUrl,omitempty"`
	ExpireIn int    `json:"expireIn"`
}

// AuthSessionResponse matches the backend AuthResponse JSON.
type AuthSessionResponse struct {
	Token            string `json:"token"`
	UserID           uint64 `json:"userId"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	Balance          int64  `json:"balance"`
	AvailableBalance int64  `json:"availableBalance"`
}

// WechatQRPollResponse wraps GET /api/auth/wechat/qr/status.
type WechatQRPollResponse struct {
	Status string               `json:"status"`
	Auth   *AuthSessionResponse `json:"auth,omitempty"`
}

// APIKeyRecord matches models.APIKey returned by /api/api-keys.
type APIKeyRecord struct {
	ID        uint64 `json:"id"`
	Key       string `json:"key"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expiresAt"`
}

// CreateWechatQR calls GET /api/auth/wechat/qr.
func (c *Client) CreateWechatQR(ctx context.Context) (*WechatQRInfo, error) {
	var res WechatQRInfo
	if err := c.doJSON(ctx, http.MethodGet, "/api/auth/wechat/qr", nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// PollWechatQR calls GET /api/auth/wechat/qr/status?scene=...
func (c *Client) PollWechatQR(ctx context.Context, scene string) (*WechatQRPollResponse, error) {
	path := "/api/auth/wechat/qr/status?scene=" + url.QueryEscape(strings.TrimSpace(scene))
	var res WechatQRPollResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// LoginWechatCode exchanges a 6-digit WeChat Official Account login code for a JWT session.
func (c *Client) LoginWechatCode(ctx context.Context, code string) (*AuthSessionResponse, error) {
	var res AuthSessionResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/auth/wechat-login-code", map[string]string{
		"code": strings.TrimSpace(code),
	}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// EnsureCLIAPIKey reuses an active non-expired API Key matching keyName, or creates a new one.
func (c *Client) EnsureCLIAPIKey(ctx context.Context, jwtToken, keyName string, forceNew bool) (*APIKeyRecord, bool, error) {
	name := strings.TrimSpace(keyName)
	if name == "" {
		name = "izhuopian-cli"
	}

	if !forceNew {
		var listResp struct {
			APIKeys []APIKeyRecord `json:"apiKeys"`
		}
		if err := c.doBearerJSON(ctx, jwtToken, http.MethodGet, "/api/api-keys", nil, &listResp); err == nil {
			now := time.Now()
			for _, k := range listResp.APIKeys {
				if k.Status == "active" && k.Name == name && strings.TrimSpace(k.Key) != "" {
					if !isKeyExpired(k.ExpiresAt, now) {
						copied := k
						return &copied, true, nil
					}
				}
			}
		}
	}

	var created APIKeyRecord
	if err := c.doBearerJSON(ctx, jwtToken, http.MethodPost, "/api/api-keys", map[string]string{
		"name": name,
	}, &created); err != nil {
		return nil, false, err
	}
	if strings.TrimSpace(created.Key) == "" {
		return nil, false, fmt.Errorf("server created API key with empty value")
	}
	return &created, false, nil
}

func isKeyExpired(expiresAt string, now time.Time) bool {
	s := strings.TrimSpace(expiresAt)
	if s == "" {
		return false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Before(now)
		}
	}
	return false
}

func (c *Client) doBearerJSON(ctx context.Context, jwtToken, method, reqPath string, body any, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+reqPath, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(jwtToken))
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	req.Header.Set("X-Izhuopian-Client", "cli")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, reqPath, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return fmt.Errorf("read response %s %s: %w", method, reqPath, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(data))
		var errPayload struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &errPayload) == nil && errPayload.Error != "" {
			msg = errPayload.Error
		}
		return &APIError{StatusCode: resp.StatusCode, Message: msg}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response %s %s: %w", method, reqPath, err)
		}
	}
	return nil
}
