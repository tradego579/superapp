package svc

import (
	"fmt"

	"github.com/lumen/superapp-gibberish-gen/internal/config"
	"github.com/lumen/superapp-gibberish-gen/internal/store"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config config.Config
	Store  store.Store
}

func NewServiceContext(c config.Config) *ServiceContext {
	st := store.Store(store.NewMemory())
	if c.DB.DataSource != "" {
		db, err := gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err != nil {
			panic(fmt.Sprintf("gibberish-gen db: %v", err))
		}
		pg := store.NewPostgres(db, c.AppID)
		if err := pg.AutoMigrate(); err != nil {
			panic(fmt.Sprintf("gibberish-gen migrate: %v", err))
		}
		st = pg
	}
	return &ServiceContext{Config: c, Store: st}
}
