package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Name() string {
	return "mock"
}

func (m *MockProvider) CreatePayment(ctx context.Context, req CreatePaymentReq) (CreatePaymentResp, error) {
	return CreatePaymentResp{
		TransactionNo: req.OrderNo,
		ThirdPartyNo:  "MOCK_" + uuid.New().String()[:16],
		PayURL:        "https://example.com/pay/" + req.OrderNo,
		Status:        "pending",
	}, nil
}

func (m *MockProvider) Refund(ctx context.Context, req RefundReq) (RefundResp, error) {
	return RefundResp{
		RefundNo:     req.RefundNo,
		ThirdPartyNo: "MOCK_REFUND_" + uuid.New().String()[:16],
		Status:       "success",
	}, nil
}

func (m *MockProvider) Query(ctx context.Context, req QueryReq) (QueryResp, error) {
	return QueryResp{
		TransactionNo: req.TransactionNo,
		ThirdPartyNo:  req.ThirdPartyNo,
		Status:        "success",
		PaidAt:        time.Now().Format(time.RFC3339),
	}, nil
}

func (m *MockProvider) ParseNotify(ctx context.Context, body []byte) (NotifyResult, error) {
	return NotifyResult{}, fmt.Errorf("not implemented")
}
