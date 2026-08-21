package notification

import "context"

// SMSRequest 发短信请求。Scene 用来选场景（比如 "verify_code"/"order_notify"），
// Params 是模板变量，具体怎么映射到供应商的 TemplateCode/参数由各 Provider 自己决定。
//
// 验证码收发不强制走这个通用接口——见 servicecontext.go 里的
// SaveCode/VerifyCode，进程内存验证码，不需要真的接好短信网关也能让登录流程跑通
// （这是从 photo-idphoto/api、auth-center 里各自一份的同款逻辑收拢过来的）。
type SMSRequest struct {
	AppID  string
	Mobile string
	Scene  string
	Params map[string]string
}

type SMSResult struct {
	Provider  string
	MessageID string
}

// Provider 短信/推送供应商的统一接口。目前只有 SendSMS 一个方法——
// ROADMAP 里提到的微信模板消息、APP 推送这次没有实现，也没有在接口里占位方法，
// 免得定义了没人实现的方法给人"已经支持"的错觉。见本包 README「现状」一节。
type Provider interface {
	Name() string
	SendSMS(ctx context.Context, req SMSRequest) (*SMSResult, error)
}

// Manager 跟支付库 shared-libs/go/pkg-payment/provider.go 是同一个模式：
// 注册一批 Provider，调用方按 channel 名字取用。
type Manager struct {
	providers map[string]Provider
}

func NewManager() *Manager {
	return &Manager{providers: make(map[string]Provider)}
}

func (m *Manager) Register(p Provider) {
	m.providers[p.Name()] = p
}

func (m *Manager) Resolve(name string) (Provider, bool) {
	p, ok := m.providers[name]
	return p, ok
}

func (m *Manager) Names() []string {
	names := make([]string, 0, len(m.providers))
	for name := range m.providers {
		names = append(names, name)
	}
	return names
}
