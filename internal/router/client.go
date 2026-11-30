package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"time"
)

// ErrNotImplemented indicates the router integration has not been implemented for a target firmware yet.
var ErrNotImplemented = errors.New(
	"router.Client.FetchFirmwareInfo()는 실제 공유기 환경에 맞춰 구현이 필요합니다. docs/IMPLEMENTATION.md의 3.1절을 참고하세요.",
)

var productEnvRe = regexp.MustCompile(`PRODUCT\s*:\s*["']([^"']+)["']`)

// FirmwareInfo holds the router model and firmware versions retrieved from the local ipTIME router.
type FirmwareInfo struct {
	Model          string
	CurrentVersion string
	LatestVersion  string
}

// Fetcher defines the contract for querying firmware information from a router.
type Fetcher interface {
	FetchFirmwareInfo(ctx context.Context) (FirmwareInfo, error)
}

// Client communicates with an ipTIME router's modern web UI (/cgi/service.cgi).
type Client struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
}

// NewClient constructs a router Client with an isolated cookie jar.
func NewClient(baseURL, username, password string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Jar:     jar,
		},
	}
}

// BaseURL returns the normalized base URL of the router.
func (c *Client) BaseURL() string {
	return c.baseURL
}

type rpcRequest struct {
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type firmwareInfoResult struct {
	Version string `json:"version"`
}

// FetchFirmwareInfo logs into the router admin UI and retrieves the model, current version, and latest version.
func (c *Client) FetchFirmwareInfo(ctx context.Context) (FirmwareInfo, error) {
	model, err := c.fetchProductModel(ctx)
	if err != nil {
		return FirmwareInfo{}, err
	}

	loginParams := map[string]string{
		"id": c.username,
		"pw": c.password,
	}
	var loginResult string
	if err := c.callRPC(ctx, "session/login", loginParams, &loginResult); err != nil {
		return FirmwareInfo{}, fmt.Errorf("로그인 실패: %w", err)
	}
	if loginResult != "done" {
		return FirmwareInfo{}, fmt.Errorf("로그인 실패: 예상치 못한 응답(%q)", loginResult)
	}
	defer func() {
		logoutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = c.callRPC(logoutCtx, "session/logout", nil, nil)
	}()

	var fwInfo firmwareInfoResult
	if err := c.callRPC(ctx, "firmware/info", nil, &fwInfo); err != nil {
		return FirmwareInfo{}, fmt.Errorf("현재 펌웨어 조회 실패: %w", err)
	}

	var latestRaw string
	if err := c.callRPC(ctx, "firmware/version/latest", nil, &latestRaw); err != nil {
		return FirmwareInfo{}, fmt.Errorf("최신 펌웨어 조회 실패: %w", err)
	}

	return FirmwareInfo{
		Model:          model,
		CurrentVersion: normalizeIPTimeVersion(fwInfo.Version),
		LatestVersion:  normalizeIPTimeVersion(latestRaw),
	}, nil
}

func (c *Client) fetchProductModel(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/", nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("공유기 접속 실패: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("공유기 루트 응답 오류: HTTP %d", resp.StatusCode)
	}

	matches := productEnvRe.FindSubmatch(body)
	if len(matches) < 2 {
		return "", errors.New("공유기 모델명(PRODUCT)을 찾을 수 없습니다")
	}
	return strings.ToUpper(strings.TrimSpace(string(matches[1]))), nil
}

func (c *Client) callRPC(ctx context.Context, method string, params any, out any) error {
	payload, err := json.Marshal(rpcRequest{
		Method: method,
		Params: params,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/cgi/service.cgi", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Referer", c.baseURL+"/ui/")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("RPC %s HTTP %d", method, resp.StatusCode)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return fmt.Errorf("RPC %s 응답 파싱 실패: %w", method, err)
	}
	if rpcResp.Error != nil {
		return fmt.Errorf("RPC %s 오류 (%d): %s", method, rpcResp.Error.Code, rpcResp.Error.Message)
	}
	if out != nil && len(rpcResp.Result) > 0 {
		if err := json.Unmarshal(rpcResp.Result, out); err != nil {
			return fmt.Errorf("RPC %s 결과 디코딩 실패: %w", method, err)
		}
	}
	return nil
}

// normalizeIPTimeVersion converts compact ipTIME RPC versions like "16.012" or "16.004"
// into standard dotted notation ("16.01.2", "16.00.4") used on the official website.
func normalizeIPTimeVersion(v string) string {
	v = strings.TrimSpace(v)
	parts := strings.Split(v, ".")
	if len(parts) == 2 && len(parts[1]) == 3 && isDigits(parts[0]) && isDigits(parts[1]) {
		return parts[0] + "." + parts[1][:2] + "." + parts[1][2:]
	}
	return v
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
