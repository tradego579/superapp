package svc

import (
	"fmt"
	"sync"
	"time"

	"github.com/lumen/superapp-auth-center/internal/config"
	"github.com/lumen/superapp-auth-center/internal/model"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	notificationsdk "github.com/lumen/superapp-shared-go/pkg-notification-sdk"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
	JWT    *auth.JWTConfig
	// Notify 短信发送客户端（调 notification-center）。Config.Notify.BaseURL
	// 为空时为 nil，smsSend 会按「短信通道未配置」返回 503。
	Notify *notificationsdk.Client

	smsMu  sync.Mutex
	smsMap map[string]smsEntry
}

type smsEntry struct {
	Code      string
	ExpiresAt time.Time
}

// NewServiceContext 写法照抄 apps/photo-idphoto/api/internal/svc/servicecontext.go：
// 同一套 gorm.Open + AutoMigrate + 内存态验证码 map 的模式，方便以后对比/合并。
func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(fmt.Sprintf("auth-center db: %v", err))
	}
	if err := model.AutoMigrate(db); err != nil {
		panic(fmt.Sprintf("auth-center migrate: %v", err))
	}

	expire := time.Duration(c.Auth.AccessExpire) * time.Second
	if expire <= 0 {
		expire = 7 * 24 * time.Hour
	}

	var notify *notificationsdk.Client
	if base := c.Notify.BaseURL; base != "" {
		notify = notificationsdk.NewClient(base)
	}

	return &ServiceContext{
		Config: c,
		DB:     db,
		JWT: &auth.JWTConfig{
			SecretKey: c.Auth.AccessSecret,
			Issuer:    "auth-center",
			Expire:    expire,
			AppID:     c.Auth.AppID,
		},
		Notify: notify,
		smsMap: make(map[string]smsEntry),
	}
}

// SaveSmsCode / VerifySmsCode：跟 photo-idphoto/api 的实现一样，10 分钟过期、
// 一次性（验证成功后删除）、开发态固定验证码直接放行。生产要换成真的短信网关 +
// Redis（不建议继续用进程内 map：多实例部署时各实例状态不共享）。
func (s *ServiceContext) SaveSmsCode(mobile, code string) {
	s.smsMu.Lock()
	defer s.smsMu.Unlock()
	s.smsMap[mobile] = smsEntry{Code: code, ExpiresAt: time.Now().Add(10 * time.Minute)}
}

func (s *ServiceContext) VerifySmsCode(mobile, code string) bool {
	if s.Config.Dev.SmsCode != "" && code == s.Config.Dev.SmsCode {
		return true
	}
	s.smsMu.Lock()
	defer s.smsMu.Unlock()
	e, ok := s.smsMap[mobile]
	if !ok || time.Now().After(e.ExpiresAt) {
		return false
	}
	ok = e.Code == code
	if ok {
		delete(s.smsMap, mobile)
	}
	return ok
}
