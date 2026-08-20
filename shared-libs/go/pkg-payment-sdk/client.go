// Package paymentsdk 是 platform-core/payment-center 的 Go 客户端。
//
// 跟 pkg-ai-sdk 一样的情况：目前没有服务在用这个 SDK。admin-api 现在还是直接
// 在进程内用 pkg/payment（Manager + baofu.Provider），并没有切过来调
// payment-center 这个新服务。要不要切、什么时候切，见
// platform-core/payment-center/README.md「现状与范围」。
//
// 这份代码没有在有 Go 工具链的环境里跑过 go build（写这份代码的沙盒环境没装
// Go、外网也拉不到依赖），用之前请在本地跑一遍 go build + go vet，
// 并且**必须**先用 Sandbox 模式跑一遍 go test（见 payment-center 的
// pkg/payment/baofu/provider_test.go），confirm 签名/协议支付流程没问题，
// 再考虑接真实渠道。
package paymentsdk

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

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.http.Timeout = d }
}

// NewClient baseURL 例如 "http://127.0.0.1:9004"。这个服务目前没有 Token 鉴权
// （跟 ai-engine 的 X-Internal-Token 不一样），部署时建议只监听内网/加网关层鉴权，
// 别直接暴露公网——payment-center 后面挂的是能发起银行卡代扣的渠道。
func NewClient(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 30 * time.Second},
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
	return fmt.Sprintf("payment-center: code=%d msg=%s", e.Code, e.Msg)
}

func (c *Client) do(ctx context.Context, path string, reqBody, out interface{}) error {
	b, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("payment-center: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("payment-center: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("payment-center: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("payment-center: read response: %w", err)
	}

	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("payment-center: decode response (http=%d): %w", resp.StatusCode, err)
	}
	if env.Code != 0 {
		return &APIError{Code: env.Code, Msg: env.Msg}
	}
	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("payment-center: decode data: %w", err)
		}
	}
	return nil
}

// ---------- 普通支付 ----------

type CreatePaymentRequest struct {
	Channel       string  `json:"channel,omitempty"` // 不传默认 "baofu"
	OrderNo       string  `json:"order_no"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency,omitempty"`
	PaymentMethod string  `json:"payment_method,omitempty"`
	Description   string  `json:"description,omitempty"`
	NotifyURL     string  `json:"notify_url,omitempty"`
}

type CreatePaymentResult struct {
	TransactionNo string `json:"transaction_no"`
	ThirdPartyNo  string `json:"third_party_no"`
	PayURL        string `json:"pay_url"`
	Status        string `json:"status"`
}

func (c *Client) CreatePayment(ctx context.Context, req *CreatePaymentRequest) (*CreatePaymentResult, error) {
	var out CreatePaymentResult
	if err := c.do(ctx, "/internal/v1/pay/create", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type RefundRequest struct {
	Channel       string  `json:"channel,omitempty"`
	TransactionNo string  `json:"transaction_no"`
	RefundNo      string  `json:"refund_no"`
	Amount        float64 `json:"amount"`
	Reason        string  `json:"reason,omitempty"`
}

type RefundResult struct {
	RefundNo     string `json:"refund_no"`
	ThirdPartyNo string `json:"third_party_no"`
	Status       string `json:"status"`
}

func (c *Client) Refund(ctx context.Context, req *RefundRequest) (*RefundResult, error) {
	var out RefundResult
	if err := c.do(ctx, "/internal/v1/pay/refund", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type QueryRequest struct {
	Channel       string `json:"channel,omitempty"`
	TransactionNo string `json:"transaction_no,omitempty"`
	ThirdPartyNo  string `json:"third_party_no,omitempty"`
}

type QueryResult struct {
	TransactionNo string  `json:"transaction_no"`
	ThirdPartyNo  string  `json:"third_party_no"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	PaidAt        string  `json:"paid_at"`
}

func (c *Client) Query(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	var out QueryResult
	if err := c.do(ctx, "/internal/v1/pay/query", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- 协议支付（银行卡按月代扣） ----------

type PreBindCardRequest struct {
	Channel   string `json:"channel,omitempty"`
	MsgID     string `json:"msg_id,omitempty"`
	BankCode  string `json:"bank_code"`
	AccNo     string `json:"acc_no"`
	IDCard    string `json:"id_card"`
	IDHolder  string `json:"id_holder"`
	Mobile    string `json:"mobile"`
	CardType  string `json:"card_type,omitempty"`
	NotifyURL string `json:"notify_url,omitempty"`
	ClientIP  string `json:"client_ip,omitempty"`
}

type PreBindCardResult struct {
	UniqueCode string            `json:"unique_code"`
	MsgID      string            `json:"msg_id"`
	Raw        map[string]string `json:"raw"`
}

// PreBindCard 预绑卡（发短信）。注意 IDCard/Mobile/AccNo 是身份证号/银行预留手机号/
// 银行卡号，走公网调这个接口之前先确认传输链路是 HTTPS + 内网/VPN，不要裸传。
func (c *Client) PreBindCard(ctx context.Context, req *PreBindCardRequest) (*PreBindCardResult, error) {
	var out PreBindCardResult
	if err := c.do(ctx, "/internal/v1/pay/protocol/prebind", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ConfirmBindCardRequest struct {
	Channel    string `json:"channel,omitempty"`
	MsgID      string `json:"msg_id,omitempty"`
	UniqueCode string `json:"unique_code"`
	SMSCode    string `json:"sms_code"`
}

type ConfirmBindCardResult struct {
	ProtocolNo string            `json:"protocol_no"`
	BankCode   string            `json:"bank_code"`
	MsgID      string            `json:"msg_id"`
	Raw        map[string]string `json:"raw"`
}

func (c *Client) ConfirmBindCard(ctx context.Context, req *ConfirmBindCardRequest) (*ConfirmBindCardResult, error) {
	var out ConfirmBindCardResult
	if err := c.do(ctx, "/internal/v1/pay/protocol/confirm", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ProtocolPayRequest struct {
	Channel    string  `json:"channel,omitempty"`
	OrderNo    string  `json:"order_no,omitempty"`
	ProtocolNo string  `json:"protocol_no"`
	AmountYuan float64 `json:"amount_yuan"`
	NotifyURL  string  `json:"notify_url,omitempty"`
	GoodsName  string  `json:"goods_name,omitempty"`
}

type ProtocolPayResult struct {
	OrderNo      string            `json:"order_no"`
	ThirdPartyNo string            `json:"third_party_no"`
	Status       string            `json:"status"`
	AmountYuan   float64           `json:"amount_yuan"`
	Raw          map[string]string `json:"raw"`
}

// ProtocolPay 用已签约的协议号直接代扣（首次/续费共用这一个接口）。
func (c *Client) ProtocolPay(ctx context.Context, req *ProtocolPayRequest) (*ProtocolPayResult, error) {
	var out ProtocolPayResult
	if err := c.do(ctx, "/internal/v1/pay/protocol/pay", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type UnbindCardRequest struct {
	Channel    string `json:"channel,omitempty"`
	MsgID      string `json:"msg_id,omitempty"`
	ProtocolNo string `json:"protocol_no"`
}

type UnbindCardResult struct {
	Success bool              `json:"success"`
	Raw     map[string]string `json:"raw"`
}

func (c *Client) UnbindCard(ctx context.Context, req *UnbindCardRequest) (*UnbindCardResult, error) {
	var out UnbindCardResult
	if err := c.do(ctx, "/internal/v1/pay/protocol/unbind", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
