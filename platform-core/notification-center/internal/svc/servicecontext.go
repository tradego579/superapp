package svc

import (
	"log"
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

// NewServiceContext 注册两类 Provider：
//   - mock：永远注册，只打日志，供本地联调/开发态使用
//   - aliyun：仅在 Notification.Aliyun 四件套配齐时注册（见 AliyunConfig.Configured）
//
// 注意：DefaultChannel 配成 aliyun 但密钥没配齐时，启动只打 WARN 不 panic——
// 让服务能起来排查配置，发送时 handler 会按"通道未配置"返回 503/400，
// 不会静默走 mock 造成"显示发送成功但用户收不到短信"。
func NewServiceContext(c config.Config) *ServiceContext {
	mgr := notification.NewManager()
	mgr.Register(notification.NewMockProvider())

	aliyunCfg := notification.AliyunConfig{
		AccessKeyId:     c.Notification.Aliyun.AccessKeyId,
		AccessKeySecret: c.Notification.Aliyun.AccessKeySecret,
		SignName:        c.Notification.Aliyun.SignName,
		TemplateCode:    c.Notification.Aliyun.TemplateCode,
		Endpoint:        c.Notification.Aliyun.Endpoint,
	}
	if aliyunCfg.Configured() {
		if p, err := notification.NewAliyunProvider(aliyunCfg); err != nil {
			log.Printf("[notification-center] WARN 阿里云短信 Provider 初始化失败: %v", err)
		} else {
			mgr.Register(p)
			log.Printf("[notification-center] 已注册阿里云短信 Provider（SignName=%s）", aliyunCfg.SignName)
		}
	}
	if _, ok := mgr.Resolve(c.Notification.DefaultChannel); !ok {
		log.Printf("[notification-center] WARN DefaultChannel=%q 没有可用的 Provider（已注册: %v），发送会失败",
			c.Notification.DefaultChannel, mgr.Names())
	}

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
