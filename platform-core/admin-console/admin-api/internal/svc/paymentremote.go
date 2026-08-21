package svc

import (
	"context"
	"fmt"
	"strings"

	"github.com/lumen/superapp-shared-go/pkg-payment"
	paymentsdk "github.com/lumen/superapp-shared-go/pkg-payment-sdk"
)

// remoteProvider 把 pkg-payment 的 Provider 接口桥接到 payment-center 的 HTTP
// 接口上（remote 模式用）。签名/验签/金额换算全部发生在 payment-center 进程里，
// 这里只做字段透传，一个数字都不动。
type remoteProvider struct {
	name string
	c    *paymentsdk.Client
}

func (p *remoteProvider) Name() string { return p.name }

func (p *remoteProvider) CreatePayment(ctx context.Context, req payment.CreatePaymentReq) (payment.CreatePaymentResp, error) {
	r, err := p.c.CreatePayment(ctx, &paymentsdk.CreatePaymentRequest{
		Channel:       p.name,
		OrderNo:       req.OrderNo,
		Amount:        req.Amount,
		Currency:      req.Currency,
		PaymentMethod: req.PaymentMethod,
		Description:   req.Description,
		NotifyURL:     req.NotifyURL,
	})
	if err != nil {
		return payment.CreatePaymentResp{}, err
	}
	return payment.CreatePaymentResp{
		TransactionNo: r.TransactionNo,
		ThirdPartyNo:  r.ThirdPartyNo,
		PayURL:        r.PayURL,
		Status:        r.Status,
	}, nil
}

func (p *remoteProvider) Refund(ctx context.Context, req payment.RefundReq) (payment.RefundResp, error) {
	r, err := p.c.Refund(ctx, &paymentsdk.RefundRequest{
		Channel:       p.name,
		TransactionNo: req.TransactionNo,
		RefundNo:      req.RefundNo,
		Amount:        req.Amount,
		Reason:        req.Reason,
	})
	if err != nil {
		return payment.RefundResp{}, err
	}
	return payment.RefundResp{
		RefundNo:     r.RefundNo,
		ThirdPartyNo: r.ThirdPartyNo,
		Status:       r.Status,
	}, nil
}

func (p *remoteProvider) Query(ctx context.Context, req payment.QueryReq) (payment.QueryResp, error) {
	r, err := p.c.Query(ctx, &paymentsdk.QueryRequest{
		Channel:       p.name,
		TransactionNo: req.TransactionNo,
		ThirdPartyNo:  req.ThirdPartyNo,
	})
	if err != nil {
		return payment.QueryResp{}, err
	}
	return payment.QueryResp{
		TransactionNo: r.TransactionNo,
		ThirdPartyNo:  r.ThirdPartyNo,
		Amount:        r.Amount,
		Status:        r.Status,
		PaidAt:        r.PaidAt,
	}, nil
}

func (p *remoteProvider) ParseNotify(ctx context.Context, body []byte) (payment.NotifyResult, error) {
	r, err := p.c.ParseNotify(ctx, p.name, body)
	if err != nil {
		return payment.NotifyResult{}, err
	}
	return payment.NotifyResult{
		TransactionNo: r.TransactionNo,
		ThirdPartyNo:  r.ThirdPartyNo,
		Amount:        r.Amount,
		Status:        r.Status,
		Success:       r.Success,
	}, nil
}

// newRemotePaymentManager remote 模式的 Manager：本地不注册任何真实渠道，
// 所有 channel 名都解析成 remoteProvider，由 payment-center 侧按 code 从
// pay_channels 表加载渠道配置。渠道是否存在由 payment-center 在调用时报错
// （admin-api 侧 CreateFromInternal 已经先查过 pay_channels 表做了前置校验）。
func newRemotePaymentManager(centerURL string) *payment.Manager {
	client := paymentsdk.NewClient(centerURL)
	pm := payment.NewManager()
	pm.SetResolver(func(name string) (payment.Provider, error) {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("payment provider name is empty")
		}
		return &remoteProvider{name: name, c: client}, nil
	})
	return pm
}
