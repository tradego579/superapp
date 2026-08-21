package svc

import (
	"fmt"

	"github.com/lumen/superapp-health-recorder/internal/config"
	"github.com/lumen/superapp-health-recorder/internal/store"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config config.Config
	Store  store.Store
	// JWT 只用于解析 auth-center 签发的 Token（本服务不签发）。SecretKey 必须与
	// auth-center 的 Auth.AccessSecret 一致。AccessSecret 为空时 JWT 为 nil，
	// optionalUser 一律按游客处理——游客模式不依赖任何配置就能跑。
	JWT *auth.JWTConfig
}

func NewServiceContext(c config.Config) *ServiceContext {
	st := store.Store(store.NewMemory())
	if c.DB.DataSource != "" {
		db, err := gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err != nil {
			panic(fmt.Sprintf("health-recorder db: %v", err))
		}
		pg := store.NewPostgres(db, c.AppID)
		if err := pg.AutoMigrate(); err != nil {
			panic(fmt.Sprintf("health-recorder migrate: %v", err))
		}
		st = pg
	}
	var jwtCfg *auth.JWTConfig
	if c.Auth.AccessSecret != "" {
		jwtCfg = &auth.JWTConfig{
			SecretKey: c.Auth.AccessSecret,
			Issuer:    "auth-center",
		}
	}
	return &ServiceContext{Config: c, Store: st, JWT: jwtCfg}
}
