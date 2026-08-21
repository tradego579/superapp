package notification

import (
	"context"
	"log"
)

// MockProvider 不接真实网关，只打日志。这个服务目前没有任何一家短信供应商的
// 真实密钥（见 README「现状」），先把"发送"这个动作的调用链跑通——服务本身、
// HTTP 路由、验证码存取、SDK 的用法都可以先靠这个 Provider 验证；接真实网关时
// 只需要新增一个 Provider 实现并在 servicecontext.go 里注册，不用改调用方代码。
// 这是照抄支付库 shared-libs/go/pkg-payment/mock.go 同一个思路。
type MockProvider struct{}

func NewMockProvider() *MockProvider { return &MockProvider{} }

func (m *MockProvider) Name() string { return "mock" }

func (m *MockProvider) SendSMS(ctx context.Context, req SMSRequest) (*SMSResult, error) {
	log.Printf("[notification-center mock] SMS app_id=%s mobile=%s scene=%s params=%v（未真实发送，仅打印）",
		req.AppID, req.Mobile, req.Scene, req.Params)
	return &SMSResult{Provider: "mock", MessageID: "mock-" + req.Mobile}, nil
}
