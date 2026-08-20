package payment

import (
	"context"
	"fmt"
)

type CreatePaymentReq struct {
	OrderNo       string
	Amount        float64
	Currency      string
	PaymentMethod string
	Description   string
	NotifyURL     string
}

type CreatePaymentResp struct {
	TransactionNo string
	ThirdPartyNo  string
	PayURL        string
	Status        string
}

type RefundReq struct {
	TransactionNo string
	RefundNo      string
	Amount        float64
	Reason        string
}

type RefundResp struct {
	RefundNo     string
	ThirdPartyNo string
	Status       string
}

type QueryReq struct {
	TransactionNo string
	ThirdPartyNo  string
}

type QueryResp struct {
	TransactionNo string
	ThirdPartyNo  string
	Amount        float64
	Status        string
	PaidAt        string
}

type NotifyResult struct {
	TransactionNo string
	ThirdPartyNo  string
	Amount        float64
	Status        string
	Success       bool
}

type Provider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreatePaymentReq) (CreatePaymentResp, error)
	Refund(ctx context.Context, req RefundReq) (RefundResp, error)
	Query(ctx context.Context, req QueryReq) (QueryResp, error)
	ParseNotify(ctx context.Context, body []byte) (NotifyResult, error)
}

type Manager struct {
	providers map[string]Provider
}

func NewManager() *Manager {
	return &Manager{providers: make(map[string]Provider)}
}

func (m *Manager) Register(p Provider) {
	m.providers[p.Name()] = p
}

func (m *Manager) Get(name string) (Provider, error) {
	p, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("payment provider %s not found", name)
	}
	return p, nil
}
