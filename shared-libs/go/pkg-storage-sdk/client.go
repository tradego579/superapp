// Package storagesdk 是 platform-core/storage-center 的 Go 客户端。
//
// 跟 pkg-ai-sdk/pkg-payment-sdk 一样的情况：目前没有服务在用。
// apps/photo-idphoto/api 现在还是本地磁盘存 uploads/ 目录，没有切过来用
// 对象存储，见 storage-center 的 README。
//
// 没有在有 Go 工具链的环境里编译过，用之前先本地 go build。另外这个服务用了
// 新依赖 github.com/minio/minio-go/v7，go.mod 里锁的版本号是估的（写这份代码
// 时没有网络访问不到 Go module proxy 确认最新版本号），本地跑 `go mod tidy`
// 会自动纠正成实际可用的版本。
package storagesdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

type Option func(*Client)

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// NewClient baseURL 例如 "http://127.0.0.1:9005"。目前没有鉴权，部署建议只挂内网。
func NewClient(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type envelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type APIError struct {
	Code int
	Msg  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("storage-center: code=%d msg=%s", e.Code, e.Msg)
}

func (c *Client) do(ctx context.Context, path string, reqBody, out interface{}) error {
	b, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("storage-center: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("storage-center: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("storage-center: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("storage-center: read response: %w", err)
	}

	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("storage-center: decode response (http=%d): %w", resp.StatusCode, err)
	}
	if env.Code != 0 {
		return &APIError{Code: env.Code, Msg: env.Msg}
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("storage-center: decode data: %w", err)
		}
	}
	return nil
}

type PresignUploadRequest struct {
	AppID       string `json:"app_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
}

type PresignUploadResult struct {
	ObjectKey   string `json:"object_key"`
	UploadURL   string `json:"upload_url"`
	Method      string `json:"method"`
	ExpireAt    string `json:"expire_at"`
	ContentType string `json:"content_type,omitempty"`
	PublicURL   string `json:"public_url,omitempty"`
}

// PresignUpload 签发一个直传 URL；调用方（浏览器/客户端）用 PUT 方法把文件体
// 直接发到 UploadURL，不经过业务服务器中转。
func (c *Client) PresignUpload(ctx context.Context, req *PresignUploadRequest) (*PresignUploadResult, error) {
	var out PresignUploadResult
	if err := c.do(ctx, "/internal/v1/storage/presign-upload", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type PresignDownloadRequest struct {
	AppID     string `json:"app_id"`
	ObjectKey string `json:"object_key"`
}

type PresignDownloadResult struct {
	DownloadURL string `json:"download_url"`
	Public      bool   `json:"public"`
	ExpireAt    string `json:"expire_at,omitempty"`
}

func (c *Client) PresignDownload(ctx context.Context, req *PresignDownloadRequest) (*PresignDownloadResult, error) {
	var out PresignDownloadResult
	if err := c.do(ctx, "/internal/v1/storage/presign-download", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type DeleteRequest struct {
	AppID     string `json:"app_id"`
	ObjectKey string `json:"object_key"`
}

func (c *Client) Delete(ctx context.Context, req *DeleteRequest) error {
	var out struct {
		Deleted bool `json:"deleted"`
	}
	return c.do(ctx, "/internal/v1/storage/delete", req, &out)
}
