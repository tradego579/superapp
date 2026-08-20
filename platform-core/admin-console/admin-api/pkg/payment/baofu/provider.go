package baofu

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment"
)

// Provider 实现支付 + 协议订阅（银行卡按月代扣）
type Provider struct {
	client *Client
}

func NewProvider(cfg Config) (*Provider, error) {
	c, err := NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Provider{client: c}, nil
}

func (p *Provider) Name() string { return "baofu" }

func (p *Provider) CreatePayment(ctx context.Context, req payment.CreatePaymentReq) (payment.CreatePaymentResp, error) {
	// 单次支付走协议号直付时，PaymentMethod 传 protocol_no=xxx
	protocolNo := strings.TrimPrefix(req.PaymentMethod, "protocol_no=")
	if protocolNo == "" || protocolNo == req.PaymentMethod {
		return payment.CreatePaymentResp{}, fmt.Errorf("baofu CreatePayment 需要 PaymentMethod=protocol_no=<协议号>，或调用 ProtocolPay")
	}
	resp, err := p.ProtocolPay(ctx, payment.ProtocolPayReq{
		OrderNo:    req.OrderNo,
		ProtocolNo: protocolNo,
		AmountYuan: req.Amount,
		NotifyURL:  req.NotifyURL,
		GoodsName:  req.Description,
	})
	if err != nil {
		return payment.CreatePaymentResp{}, err
	}
	return payment.CreatePaymentResp{
		TransactionNo: req.OrderNo,
		ThirdPartyNo:  resp.ThirdPartyNo,
		Status:        resp.Status,
	}, nil
}

func (p *Provider) Refund(ctx context.Context, req payment.RefundReq) (payment.RefundResp, error) {
	// 退款接口以宝付退款产品为准，此处预留
	return payment.RefundResp{
		RefundNo:     req.RefundNo,
		ThirdPartyNo: "BAOFU_REFUND_PENDING",
		Status:       "pending",
	}, nil
}

func (p *Provider) Query(ctx context.Context, req payment.QueryReq) (payment.QueryResp, error) {
	raw, err := p.client.PostForm("07", map[string]string{
		"msg_id":  uuid.New().String(),
		"trans_id": firstNonEmpty(req.TransactionNo, req.ThirdPartyNo),
	})
	if err != nil {
		return payment.QueryResp{}, err
	}
	status := "pending"
	if raw["resp_code"] == "S" || raw["order_stat"] == "S" {
		status = "success"
	}
	return payment.QueryResp{
		TransactionNo: req.TransactionNo,
		ThirdPartyNo:  firstNonEmpty(raw["order_id"], req.ThirdPartyNo),
		Status:        status,
		PaidAt:        raw["succ_time"],
	}, nil
}

func (p *Provider) ParseNotify(ctx context.Context, body []byte) (payment.NotifyResult, error) {
	params := parseKV(string(body))
	sig := params["signature"]
	if err := p.client.VerifyRSA(params, sig); err != nil {
		return payment.NotifyResult{}, fmt.Errorf("baofu notify verify: %w", err)
	}
	ok := params["resp_code"] == "S" && (params["biz_resp_code"] == "0000" || params["biz_resp_code"] == "")
	amt := 0.0
	if v := params["succ_amt"]; v != "" {
		var fen int64
		fmt.Sscanf(v, "%d", &fen)
		amt = float64(fen) / 100
	}
	return payment.NotifyResult{
		TransactionNo: params["trans_id"],
		ThirdPartyNo:  params["order_id"],
		Amount:        amt,
		Status:        map[bool]string{true: "success", false: "failed"}[ok],
		Success:       ok,
	}, nil
}

func (p *Provider) PreBindCard(ctx context.Context, req payment.PreBindCardReq) (payment.PreBindCardResp, error) {
	msgID := req.MsgID
	if msgID == "" {
		msgID = uuid.New().String()
	}
	// acc_info 正式环境需按宝付数字信封加密；沙箱明文占位
	accInfo := strings.Join([]string{req.AccNo, req.IDCard, req.IDHolder, req.Mobile}, "|")
	raw, err := p.client.PostForm("01", map[string]string{
		"msg_id":     msgID,
		"acc_info":   accInfo,
		"bank_code":  req.BankCode,
		"card_type":  defaultStr(req.CardType, "101"),
		"return_url": firstNonEmpty(req.NotifyURL, p.client.cfg.NotifyURL),
		"client_ip":  req.ClientIP,
	})
	if err != nil {
		return payment.PreBindCardResp{}, err
	}
	if raw["resp_code"] != "S" && raw["biz_resp_code"] != "0000" {
		return payment.PreBindCardResp{}, fmt.Errorf("prebind failed: %s %s", raw["biz_resp_code"], raw["biz_resp_msg"])
	}
	return payment.PreBindCardResp{
		UniqueCode: raw["unique_code"],
		MsgID:      msgID,
		Raw:        raw,
	}, nil
}

func (p *Provider) ConfirmBindCard(ctx context.Context, req payment.ConfirmBindCardReq) (payment.ConfirmBindCardResp, error) {
	msgID := req.MsgID
	if msgID == "" {
		msgID = uuid.New().String()
	}
	// 正式环境 unique_code 常为「预绑卡返回码|短信验证码」加密；沙箱直接拼接
	unique := req.UniqueCode
	if req.SMSCode != "" && !strings.Contains(unique, "|") {
		unique = unique + "|" + req.SMSCode
	}
	raw, err := p.client.PostForm("02", map[string]string{
		"msg_id":      msgID,
		"unique_code": unique,
	})
	if err != nil {
		return payment.ConfirmBindCardResp{}, err
	}
	if raw["protocol_no"] == "" && raw["resp_code"] != "S" {
		return payment.ConfirmBindCardResp{}, fmt.Errorf("confirm bind failed: %s %s", raw["biz_resp_code"], raw["biz_resp_msg"])
	}
	return payment.ConfirmBindCardResp{
		ProtocolNo: raw["protocol_no"],
		BankCode:   raw["bank_code"],
		MsgID:      msgID,
		Raw:        raw,
	}, nil
}

func (p *Provider) ProtocolPay(ctx context.Context, req payment.ProtocolPayReq) (payment.ProtocolPayResp, error) {
	if req.OrderNo == "" {
		req.OrderNo = "PO" + uuid.New().String()[:16]
	}
	raw, err := p.client.PostForm("08", map[string]string{
		"msg_id":      uuid.New().String(),
		"trans_id":    req.OrderNo,
		"protocol_no": req.ProtocolNo,
		"txn_amt":     YuanToFen(req.AmountYuan),
		"return_url":  firstNonEmpty(req.NotifyURL, p.client.cfg.NotifyURL),
		"req_reserved": req.GoodsName,
	})
	if err != nil {
		return payment.ProtocolPayResp{}, err
	}
	status := "pending"
	if raw["resp_code"] == "S" && (raw["biz_resp_code"] == "0000" || raw["biz_resp_code"] == "") {
		status = "success"
	} else if raw["resp_code"] == "F" {
		status = "failed"
	}
	return payment.ProtocolPayResp{
		OrderNo:      req.OrderNo,
		ThirdPartyNo: firstNonEmpty(raw["order_id"], raw["trans_id"]),
		Status:       status,
		AmountYuan:   req.AmountYuan,
		Raw:          raw,
	}, nil
}

func (p *Provider) UnbindCard(ctx context.Context, req payment.UnbindCardReq) (payment.UnbindCardResp, error) {
	msgID := req.MsgID
	if msgID == "" {
		msgID = uuid.New().String()
	}
	raw, err := p.client.PostForm("04", map[string]string{
		"msg_id":      msgID,
		"protocol_no": req.ProtocolNo,
	})
	if err != nil {
		return payment.UnbindCardResp{}, err
	}
	ok := raw["resp_code"] == "S" || raw["biz_resp_code"] == "0000"
	return payment.UnbindCardResp{Success: ok, Raw: raw}, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func defaultStr(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

// 编译期确认实现接口
var (
	_ payment.Provider             = (*Provider)(nil)
	_ payment.SubscriptionProvider = (*Provider)(nil)
)
