package alipay

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment"
)

type ConfigLoader func() (Config, error)

type Provider struct {
	code     string
	fallback Config
	load     ConfigLoader
}

func NewProvider(cfg Config) *Provider {
	cfg.Enabled = true
	return &Provider{code: Name, fallback: cfg}
}

func NewProviderWithLoader(fallback Config, load ConfigLoader) *Provider {
	fallback.Enabled = true
	return &Provider{code: Name, fallback: fallback, load: load}
}

func NewNamedProviderWithLoader(code string, fallback Config, load ConfigLoader) *Provider {
	if strings.TrimSpace(code) == "" {
		code = Name
	}
	fallback.Enabled = true
	return &Provider{code: code, fallback: fallback, load: load}
}

func (p *Provider) Name() string {
	if p.code != "" {
		return p.code
	}
	return Name
}

func (p *Provider) resolved() Config {
	cfg := p.fallback
	if p.load != nil {
		if over, err := p.load(); err == nil {
			cfg = Merge(cfg, over)
		}
	}
	return cfg
}

func (p *Provider) CreatePayment(ctx context.Context, req payment.CreatePaymentReq) (payment.CreatePaymentResp, error) {
	_ = ctx
	cfg := p.resolved()
	if !cfg.Enabled && !cfg.Sandbox {
		return payment.CreatePaymentResp{}, fmt.Errorf("支付宝渠道未启用")
	}
	orderNo := req.OrderNo
	if orderNo == "" {
		orderNo = "ALI" + strings.ReplaceAll(uuid.New().String(), "-", "")[:16]
	}
	subject := req.Description
	if subject == "" {
		subject = "订单 " + orderNo
	}
	if cfg.Sandbox && !cfg.ready() {
		return payment.CreatePaymentResp{
			TransactionNo: orderNo,
			ThirdPartyNo:  "ALI_SANDBOX_" + orderNo,
			PayURL:        cfg.gateway() + "?out_trade_no=" + url.QueryEscape(orderNo),
			Status:        "pending",
		}, nil
	}
	client := NewClient(cfg)
	payURL, err := client.BuildWapPayURL(orderNo, req.Amount, subject, req.NotifyURL, cfg.ReturnURL, cfg.QuitURL)
	if err != nil {
		return payment.CreatePaymentResp{}, err
	}
	return payment.CreatePaymentResp{
		TransactionNo: orderNo,
		PayURL:        payURL,
		Status:        "pending",
	}, nil
}

func (p *Provider) Refund(ctx context.Context, req payment.RefundReq) (payment.RefundResp, error) {
	_ = ctx
	cfg := p.resolved()
	if cfg.Sandbox && !cfg.ready() {
		return payment.RefundResp{
			RefundNo:     req.RefundNo,
			ThirdPartyNo: "ALI_REFUND_" + req.RefundNo,
			Status:       "success",
		}, nil
	}
	client := NewClient(cfg)
	_, err := client.Refund(req.TransactionNo, req.RefundNo, req.Amount, req.Reason)
	if err != nil {
		return payment.RefundResp{}, err
	}
	return payment.RefundResp{
		RefundNo: req.RefundNo,
		Status:   "pending",
	}, nil
}

func (p *Provider) Query(ctx context.Context, req payment.QueryReq) (payment.QueryResp, error) {
	_ = ctx
	cfg := p.resolved()
	if cfg.Sandbox && !cfg.ready() {
		return payment.QueryResp{
			TransactionNo: req.TransactionNo,
			ThirdPartyNo:  req.ThirdPartyNo,
			Status:        "pending",
			PaidAt:        "",
		}, nil
	}
	client := NewClient(cfg)
	env, err := client.Query(req.TransactionNo, req.ThirdPartyNo)
	if err != nil {
		return payment.QueryResp{}, err
	}
	data, _ := env["alipay_trade_query_response"].(map[string]any)
	if data == nil {
		return payment.QueryResp{}, fmt.Errorf("alipay query 无响应体")
	}
	status := "pending"
	tradeStatus, _ := data["trade_status"].(string)
	switch tradeStatus {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		status = "success"
	case "TRADE_CLOSED":
		status = "failed"
	}
	amt := 0.0
	if v, ok := data["total_amount"].(string); ok {
		amt, _ = strconv.ParseFloat(v, 64)
	}
	tradeNo, _ := data["trade_no"].(string)
	paidAt, _ := data["send_pay_date"].(string)
	return payment.QueryResp{
		TransactionNo: req.TransactionNo,
		ThirdPartyNo:  firstNonEmpty(tradeNo, req.ThirdPartyNo),
		Amount:        amt,
		Status:        status,
		PaidAt:        paidAt,
	}, nil
}

func (p *Provider) ParseNotify(ctx context.Context, body []byte) (payment.NotifyResult, error) {
	_ = ctx
	params := parseNotifyBody(body)
	cfg := p.resolved()
	client := NewClient(cfg)
	if err := client.VerifyNotify(params); err != nil {
		return payment.NotifyResult{}, err
	}
	ok := params["trade_status"] == "TRADE_SUCCESS" || params["trade_status"] == "TRADE_FINISHED"
	amt, _ := strconv.ParseFloat(params["total_amount"], 64)
	return payment.NotifyResult{
		TransactionNo: params["out_trade_no"],
		ThirdPartyNo:  params["trade_no"],
		Amount:        amt,
		Status:        map[bool]string{true: "success", false: "failed"}[ok],
		Success:       ok,
	}, nil
}

func parseNotifyBody(body []byte) map[string]string {
	out := map[string]string{}
	raw := strings.TrimSpace(string(body))
	if raw == "" {
		return out
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return out
	}
	for k, vs := range vals {
		if len(vs) > 0 {
			out[k] = vs[0]
		}
	}
	return out
}
