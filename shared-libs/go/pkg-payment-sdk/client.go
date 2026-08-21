// Package paymentsdk 是 platform-core/payment-center 的 Go 客户端。
//
// 调用方：admin-api 在 Payment.CenterURL 配置非空时（remote 模式）通过这份 SDK
// 把创建支付/查询/回调验签解析转发给 payment-center；未配置时走进程内 local
// 模式（见 admin-api/internal/svc/servicecontext.go）。
//
// **字段命名注意**：payment-center 的响应 data 直接序列化 pkg-payment 的
// Resp struct，而那些 struct 没有写 JSON tag，所以线上字段是 PascalCase
// （如 TransactionNo、PayURL），不是 snake_case——见
// shared-libs/contracts/payment-center.openapi.yaml 的标注。下面所有 Result
// struct 的 json tag 按服务端实际行为写 PascalCase，请求体才是 snake_case，
// 不要"顺手统一"，改了会解不出真实响应。
package paymentsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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
	return c.doRaw(ctx, path, "application/json", b, out)
}

// doRaw 发原始请求体（回调透传用：支付宝/宝付的异步通知是表单编码，原样转发给
// payment-center 验签解析，不能 JSON 化）。响应包络跟 do() 一样。
func (c *Client) doRaw(ctx context.Context, path, contentType string, body []byte, out interface{}) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("payment-center: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", contentType)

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

// CreatePaymentResult 对齐 pkg-payment 的 CreatePaymentResp；tag 是 PascalCase，
// 因为服务端 Resp struct 没写 JSON tag（见包注释）。
type CreatePaymentResult struct {
	TransactionNo string `json:"TransactionNo"`
	ThirdPartyNo  string `json:"ThirdPartyNo"`
	PayURL        string `json:"PayURL"`
	Status        string `json:"Status"`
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

// RefundResult 对齐 pkg-payment 的 RefundResp（PascalCase，同上）。
type RefundResult struct {
	RefundNo     string `json:"RefundNo"`
	ThirdPartyNo string `json:"ThirdPartyNo"`
	Status       string `json:"Status"`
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

// QueryResult 对齐 pkg-payment 的 QueryResp（PascalCase，同上）。
type QueryResult struct {
	TransactionNo string  `json:"TransactionNo"`
	ThirdPartyNo  string  `json:"ThirdPartyNo"`
	Amount        float64 `json:"Amount"`
	Status        string  `json:"Status"`
	PaidAt        string  `json:"PaidAt"`
}

func (c *Client) Query(ctx context.Context, req *QueryRequest) (*QueryResult, error) {
	var out QueryResult
	if err := c.do(ctx, "/internal/v1/pay/query", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NotifyResult 对齐 pkg-payment 的 NotifyResult（PascalCase，同上）。
type NotifyResult struct {
	TransactionNo string  `json:"TransactionNo"`
	ThirdPartyNo  string  `json:"ThirdPartyNo"`
	Amount        float64 `json:"Amount"`
	Status        string  `json:"Status"`
	Success       bool    `json:"Success"`
}

// ParseNotify 把网关异步回调的原始 body 透传给 payment-center 做解析 + 验签。
// body 必须是原样读出来的字节（支付宝/宝付都是表单编码），这个方法内部不做
// 任何修改；签名验签在 payment-center 侧的 pkg-payment 里做，逻辑与本地
// Provider.ParseNotify 是同一份代码。
func (c *Client) ParseNotify(ctx context.Context, channel string, body []byte) (*NotifyResult, error) {
	var out NotifyResult
	if err := c.doRaw(ctx, "/internal/v1/pay/notify/"+url.PathEscape(channel),
		"application/x-www-form-urlencoded", body, &out); err != nil {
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

// PreBindCardResult 对齐 pkg-payment 的 PreBindCardResp（PascalCase，同上）。
type PreBindCardResult struct {
	UniqueCode string            `json:"UniqueCode"`
	MsgID      string            `json:"MsgID"`
	Raw        map[string]string `json:"Raw"`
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

// ConfirmBindCardResult 对齐 pkg-payment 的 ConfirmBindCardResp（PascalCase，同上）。
type ConfirmBindCardResult struct {
	ProtocolNo string            `json:"ProtocolNo"`
	BankCode   string            `json:"BankCode"`
	BankName   string            `json:"BankName"`
	CardTail   string            `json:"CardTail"`
	MsgID      string            `json:"MsgID"`
	Raw        map[string]string `json:"Raw"`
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

// ProtocolPayResult 对齐 pkg-payment 的 ProtocolPayResp（PascalCase，同上）。
type ProtocolPayResult struct {
	OrderNo      string            `json:"OrderNo"`
	ThirdPartyNo string            `json:"ThirdPartyNo"`
	Status       string            `json:"Status"`
	AmountYuan   float64           `json:"AmountYuan"`
	Raw          map[string]string `json:"Raw"`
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

// UnbindCardResult 对齐 pkg-payment 的 UnbindCardResp（PascalCase，同上）。
type UnbindCardResult struct {
	Success bool              `json:"Success"`
	Raw     map[string]string `json:"Raw"`
}

func (c *Client) UnbindCard(ctx context.Context, req *UnbindCardRequest) (*UnbindCardResult, error) {
	var out UnbindCardResult
	if err := c.do(ctx, "/internal/v1/pay/protocol/unbind", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
