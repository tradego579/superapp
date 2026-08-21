package svc

import (
	"fmt"

	"github.com/lumen/superapp-payment-center/internal/config"
	"github.com/lumen/superapp-payment-center/internal/model"
	"github.com/lumen/superapp-shared-go/pkg-payment"
	"github.com/lumen/superapp-shared-go/pkg-payment/alipay"
	"github.com/lumen/superapp-shared-go/pkg-payment/baofu"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config         config.Config
	DB             *gorm.DB // 可选：配了 DB.DataSource 才连，用于读 pay_channels 渠道配置
	PaymentManager *payment.Manager
}

// NewServiceContext 组装 Provider 的写法照抄
// admin-api/internal/svc/servicecontext.go（同样先注册 MockProvider 兜底，
// Baofu 配置 Enabled 或 Sandbox 才注册宝付 Provider，支付宝走 fallback+loader），
// 只是从"admin-api 启动时顺带初始化"变成"这个服务自己的启动逻辑"。
// 差别只有一处：admin-api 一定连着 admin 库，这里 DB 是可选的——没配 DB.DataSource
// 时退化成静态 yaml 注册一个 alipay Provider（本地开发/兜底用），不配 DB 也能起服务。
func NewServiceContext(c config.Config) *ServiceContext {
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

	// 支付宝静态兜底配置：DB 里没有对应渠道、或 loader 查询失败时用它，
	// 语义跟 admin-api 的 alipayFallback 完全一致。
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

	var db *gorm.DB
	if c.DB.DataSource != "" {
		var err error
		db, err = gorm.Open(postgres.Open(c.DB.DataSource), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err != nil {
			panic(fmt.Sprintf("failed to connect database: %v", err))
		}
	}

	if db == nil {
		// 无 DB：只注册静态 yaml 这一个 alipay 渠道，渠道配置全靠 etc/*.yaml。
		pm.Register(alipay.NewProvider(alipayFallback))
	} else {
		// 有 DB：与 admin-api 相同的 loader/resolver 方式，从 pay_channels 表
		// 按 code 解析渠道配置（一个渠道类型可挂多个命名实例，如 langzhijie）。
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
		// resolver 兜底：pay_channels 表里新加的渠道不用重启服务就能被 Get 到。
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
	}

	return &ServiceContext{
		Config:         c,
		DB:             db,
		PaymentManager: pm,
	}
}
