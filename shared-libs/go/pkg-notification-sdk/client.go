// Package notificationsdk 是 platform-core/notification-center 的 Go 客户端。
//
// 跟 pkg-ai-sdk/pkg-payment-sdk/pkg-storage-sdk 一样的情况：目前没有服务在用，
// photo-idphoto/api 和 auth-center 仍然各自维护一份内存态验证码逻辑，没有切过来
// 调用 notification-center，见 notification-center 的 README「跟
// photo-idphoto/api、auth-center 的关系」一节。
//
// 没有在有 Go 工具链的环境里编译过，用之前先本地 go build。
package notificationsdk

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

// NewClient baseURL 例如 "http://127.0.0.1:9006"。目前没有鉴权，部署建议只挂内网。
func NewClient(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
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
	return fmt.Sprintf("notification-center: code=%d msg=%s", e.Code, e.Msg)
}

func (c *Client) do(ctx context.Context, path string, reqBody, out interface{}) error {
	b, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("notification-center: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("notification-center: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("notification-center: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("notification-center: read response: %w", err)
	}

	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("notification-center: decode response (http=%d): %w", resp.StatusCode, err)
	}
	if env.Code != 0 {
		return &APIError{Code: env.Code, Msg: env.Msg}
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("notification-center: decode data: %w", err)
		}
	}
	return nil
}

type SendCodeRequest struct {
	AppID  string `json:"app_id"`
	Mobile string `json:"mobile"`
}

type SendCodeResult struct {
	Sent    bool   `json:"sent"`
	DevHint string `json:"devHint,omitempty"`
}

// SendCode 发送验证码短信（验证码场景专用，服务端会存内存态用于后续 VerifyCode）。
func (c *Client) SendCode(ctx context.Context, req *SendCodeRequest) (*SendCodeResult, error) {
	var out SendCodeResult
	if err := c.do(ctx, "/internal/v1/notify/sms/code/send", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type VerifyCodeRequest struct {
	AppID  string `json:"app_id"`
	Mobile string `json:"mobile"`
	Code   string `json:"code"`
}

// VerifyCode 校验验证码是否正确。校验失败（含错误/过期）返回 *APIError，
// 判断方式：errors.As(err, &apiErr)。
func (c *Client) VerifyCode(ctx context.Context, req *VerifyCodeRequest) error {
	var out struct {
		Verified bool `json:"verified"`
	}
	return c.do(ctx, "/internal/v1/notify/sms/code/verify", req, &out)
}

type SendSMSRequest struct {
	AppID   string            `json:"app_id"`
	Mobile  string            `json:"mobile"`
	Scene   string            `json:"scene"`
	Params  map[string]string `json:"params,omitempty"`
	Channel string            `json:"channel,omitempty"`
}

type SendSMSResult struct {
	Sent      bool   `json:"sent"`
	Provider  string `json:"provider"`
	MessageID string `json:"message_id"`
}

// SendSMS 非验证码场景的通用短信（比如订单通知）。目前服务端只注册了
// MockProvider，实际效果是打一行日志，不会真的发短信，见服务端 README「现状」。
func (c *Client) SendSMS(ctx context.Context, req *SendSMSRequest) (*SendSMSResult, error) {
	var out SendSMSResult
	if err := c.do(ctx, "/internal/v1/notify/sms/send", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
