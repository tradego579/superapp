package svc

import (
	"sync"
	"time"

	"github.com/lumen/superapp-notification-center/internal/config"
	"github.com/lumen/superapp-notification-center/pkg/notification"
)

type ServiceContext struct {
	Config  config.Config
	Manager *notification.Manager

	codeMu  sync.Mutex
	codeMap map[string]codeEntry
}

type codeEntry struct {
	Code      string
	ExpiresAt time.Time
}

// NewServiceContext 只注册了 MockProvider——这个服务目前没有任何一家短信供应商
// 的真实密钥，见 README「现状」。真的要接阿里云/腾讯云短信时，在这里
// `mgr.Register(aliyun.NewProvider(c.Notification.Aliyun))` 之类地加一行，
// 不需要改 handler 层的调用代码（handler 只认 Manager.Resolve(channel)）。
func NewServiceContext(c config.Config) *ServiceContext {
	mgr := notification.NewManager()
	mgr.Register(notification.NewMockProvider())

	return &ServiceContext{
		Config:  c,
		Manager: mgr,
		codeMap: make(map[string]codeEntry),
	}
}

// SaveCode / VerifyCode：把 photo-idphoto/api 和 auth-center 里各自一份的内存态
// 验证码逻辑收拢到这一个地方（10 分钟过期、一次性、开发态固定验证码直接放行）。
// 生产环境要多实例部署时，这里应该换成 Redis——继续用进程内 map 会导致各实例
// 状态不共享，用户在实例 A 发码、请求路由到实例 B 校验就会失败。
func (s *ServiceContext) SaveCode(mobile, code string) {
	s.codeMu.Lock()
	defer s.codeMu.Unlock()
	expireSec := s.Config.Notification.CodeExpireSeconds
	if expireSec <= 0 {
		expireSec = 600
	}
	s.codeMap[mobile] = codeEntry{Code: code, ExpiresAt: time.Now().Add(time.Duration(expireSec) * time.Second)}
}

func (s *ServiceContext) VerifyCode(mobile, code string) bool {
	if s.Config.Notification.Dev.SmsCode != "" && code == s.Config.Notification.Dev.SmsCode {
		return true
	}
	s.codeMu.Lock()
	defer s.codeMu.Unlock()
	e, ok := s.codeMap[mobile]
	if !ok || time.Now().After(e.ExpiresAt) {
		return false
	}
	ok = e.Code == code
	if ok {
		delete(s.codeMap, mobile)
	}
	return ok
}
