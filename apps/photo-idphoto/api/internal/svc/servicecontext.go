package svc

import (
	"fmt"
	"sync"
	"time"

	"github.com/lumen/photo/photo-api/internal/config"
	"github.com/lumen/photo/photo-api/internal/model"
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
	// 为空时为 nil，smsSend 会按"短信通道未配置"返回 503。
	Notify *notificationsdk.Client
	smsMu  sync.Mutex
	smsMap map[string]smsEntry
}

type smsEntry struct {
	Code      string
	ExpiresAt time.Time
	SentAt    time.Time
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(fmt.Sprintf("photo-api db: %v", err))
	}
	if err := model.AutoMigrate(db); err != nil {
		panic(fmt.Sprintf("photo-api migrate: %v", err))
	}
	if err := model.Seed(db); err != nil {
		panic(fmt.Sprintf("photo-api seed: %v", err))
	}
	appID := c.AppID
	if appID == "" {
		appID = "photo-idphoto"
	}
	_ = db.Model(&model.AppUser{}).Where("app_id IS NULL OR app_id = ''").Update("app_id", appID)
	_ = db.Model(&model.AppOrder{}).Where("app_id IS NULL OR app_id = ''").Update("app_id", appID)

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
			Issuer:    "photo-api",
			Expire:    expire,
		},
		Notify: notify,
		smsMap: make(map[string]smsEntry),
	}
}

func (s *ServiceContext) SmsTooSoon(mobile string) bool {
	s.smsMu.Lock()
	defer s.smsMu.Unlock()
	e, ok := s.smsMap[mobile]
	return ok && !e.SentAt.IsZero() && time.Since(e.SentAt) < 60*time.Second
}

func (s *ServiceContext) SaveSmsCode(mobile, code string) {
	s.smsMu.Lock()
	defer s.smsMu.Unlock()
	s.smsMap[mobile] = smsEntry{Code: code, ExpiresAt: time.Now().Add(10 * time.Minute), SentAt: time.Now()}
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
