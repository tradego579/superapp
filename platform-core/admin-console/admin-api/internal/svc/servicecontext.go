package svc

import (
	"fmt"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/config"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	"github.com/lumen/superapp-shared-go/pkg-payment"
	"github.com/lumen/superapp-shared-go/pkg-payment/alipay"
	"github.com/lumen/superapp-shared-go/pkg-payment/baofu"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config         config.Config
	DB             *gorm.DB
	PhotoDB        *gorm.DB // C 端业务库 photo
	Redis          *redis.Client
	JWTConfig      auth.JWTConfig
	PaymentManager *payment.Manager
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	photoDSN := c.PhotoDB.DataSource
	if photoDSN == "" {
		photoDSN = c.DB.DataSource // 兼容未配置时同库（不推荐）
	}
	photoDB, err := gorm.Open(postgres.Open(photoDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect photo database: %v", err))
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
		DB:       0,
	})

	if err := model.AutoMigrate(db); err != nil {
		panic(fmt.Sprintf("failed to migrate database: %v", err))
	}
	if err := model.AutoMigratePhoto(photoDB); err != nil {
		panic(fmt.Sprintf("failed to migrate photo database: %v", err))
	}
	_ = photoDB.Model(&model.PhotoAppUser{}).Where("app_id IS NULL OR app_id = ''").Update("app_id", "photo-idphoto")
	_ = photoDB.Model(&model.PhotoAppOrder{}).Where("app_id IS NULL OR app_id = ''").Update("app_id", "photo-idphoto")

	if err := model.InitData(db); err != nil {
		panic(fmt.Sprintf("failed to init data: %v", err))
	}
	if err := model.EnsureAdminPassword(db, c.Auth.BootstrapPassword, c.Auth.AllowDefaultPassword); err != nil {
		panic(fmt.Sprintf("admin password: %v", err))
	}
	if err := model.EnsureApps(db); err != nil {
		panic(fmt.Sprintf("failed to ensure apps: %v", err))
	}
	if err := model.EnsureRoleApps(db); err != nil {
		panic(fmt.Sprintf("failed to ensure role apps: %v", err))
	}
	if err := model.EnsurePayChannels(db); err != nil {
		panic(fmt.Sprintf("failed to ensure pay channels: %v", err))
	}

	// 支付边界开关：配了 Payment.CenterURL 走 remote（HTTP 调 payment-center，
	// 渠道配置由 payment-center 从同一张 pay_channels 表加载）；没配走 local
	//（进程内 provider，跟改动前的行为一模一样，是默认/回滚路径）。
	var pm *payment.Manager
	if c.Payment.CenterURL != "" {
		pm = newRemotePaymentManager(c.Payment.CenterURL)
	} else {
		pm = newLocalPaymentManager(c, db)
	}
	return &ServiceContext{
		Config:         c,
		DB:             db,
		PhotoDB:        photoDB,
		Redis:          redisClient,
		PaymentManager: pm,
		JWTConfig: auth.JWTConfig{
			SecretKey: c.Auth.AccessSecret,
			Issuer:    "jishijipu-admin",
			Expire:    time.Duration(c.Auth.AccessExpire) * time.Second,
		},
	}
}

// newLocalPaymentManager local 模式的 Provider 组装。这段逻辑就是支付边界收敛前
// NewServiceContext 里原样的那段（MockProvider 兜底、宝付按配置注册、支付宝
// fallback+loader+resolver 从 pay_channels 表解析命名渠道），一行没改，只是
// 抽成函数好跟 remote 模式二选一。
func newLocalPaymentManager(c config.Config, db *gorm.DB) *payment.Manager {
	pm := payment.NewManager()
	pm.Register(payment.NewMockProvider())
	if c.Payment.Baofu.Enabled || c.Payment.Baofu.Sandbox {
		bf, err := baofu.NewProvider(baofu.Config{
			Enabled:                c.Payment.Baofu.Enabled,
			MemberID:               c.Payment.Baofu.MemberId,
			TerminalID:             c.Payment.Baofu.TerminalId,
			Version:                c.Payment.Baofu.Version,
			GatewayURL:             c.Payment.Baofu.GatewayURL,
			NotifyURL:              c.Payment.Baofu.NotifyURL,
			MerchantPrivateKeyPath: c.Payment.Baofu.MerchantPrivateKeyPath,
			BaofuPublicKeyPath:     c.Payment.Baofu.BaofuPublicKeyPath,
			MerchantPrivateKeyPEM:  c.Payment.Baofu.MerchantPrivateKeyPEM,
			BaofuPublicKeyPEM:      c.Payment.Baofu.BaofuPublicKeyPEM,
			Sandbox:                c.Payment.Baofu.Sandbox,
		})
		if err != nil {
			panic(fmt.Sprintf("baofu provider: %v", err))
		}
		pm.Register(bf)
	}
	alipayFallback := alipay.Config{
		Enabled:         true,
		Sandbox:         c.Payment.Alipay.Sandbox,
		AppID:           c.Payment.Alipay.AppId,
		PID:             c.Payment.Alipay.Pid,
		PrivateKey:      c.Payment.Alipay.PrivateKey,
		AlipayPublicKey: c.Payment.Alipay.AlipayPublicKey,
		SignType:        c.Payment.Alipay.SignType,
		Gateway:         c.Payment.Alipay.Gateway,
		NotifyURL:       c.Payment.Alipay.NotifyURL,
		ReturnURL:       c.Payment.Alipay.ReturnURL,
		QuitURL:         c.Payment.Alipay.QuitURL,
		ProductCode:     c.Payment.Alipay.ProductCode,
	}
	loadAlipayChannel := func(code string) alipay.ConfigLoader {
		return func() (alipay.Config, error) {
			var ch model.PayChannel
			if err := db.Where("code = ?", code).First(&ch).Error; err != nil {
				return alipay.Config{}, err
			}
			cfg := alipay.ParseChannelConfig(ch.Config)
			cfg.Enabled = ch.Status == 1
			return cfg, nil
		}
	}
	pm.Register(alipay.NewNamedProviderWithLoader(alipay.Name, alipayFallback, loadAlipayChannel(alipay.Name)))
	var alipayChannels []model.PayChannel
	if err := db.Where("channel_type = ? AND code <> ?", "alipay", alipay.Name).Find(&alipayChannels).Error; err == nil {
		for _, ch := range alipayChannels {
			pm.Register(alipay.NewNamedProviderWithLoader(ch.Code, alipayFallback, loadAlipayChannel(ch.Code)))
		}
	}
	pm.SetResolver(func(name string) (payment.Provider, error) {
		var ch model.PayChannel
		if err := db.Where("code = ? AND status = 1", name).First(&ch).Error; err != nil {
			return nil, err
		}
		if ch.ChannelType != "alipay" && ch.Code != alipay.Name {
			return nil, fmt.Errorf("payment provider %s not found", name)
		}
		return alipay.NewNamedProviderWithLoader(ch.Code, alipayFallback, loadAlipayChannel(ch.Code)), nil
	})
	return pm
}
