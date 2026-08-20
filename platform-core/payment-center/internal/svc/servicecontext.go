package svc

import (
	"fmt"

	"github.com/lumen/superapp-payment-center/internal/config"
	"github.com/lumen/superapp-payment-center/pkg/payment"
	"github.com/lumen/superapp-payment-center/pkg/payment/alipay"
	"github.com/lumen/superapp-payment-center/pkg/payment/baofu"
)

type ServiceContext struct {
	Config         config.Config
	PaymentManager *payment.Manager
}

// NewServiceContext 组装 Provider 的写法跟
// admin-api/internal/svc/servicecontext.go 里原来那段一模一样（同样先注册
// MockProvider 兜底，Baofu 配置 Enabled 或 Sandbox 才注册宝付 Provider），
// 只是从"admin-api 启动时顺带初始化"变成"这个服务自己的启动逻辑"。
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

	pm.Register(alipay.NewProvider(alipay.Config{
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
	}))

	return &ServiceContext{
		Config:         c,
		PaymentManager: pm,
	}
}
