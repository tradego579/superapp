package config

import "github.com/zeromicro/go-zero/rest"

// Config 字段名/默认值照抄 admin-api/internal/config/config.go 的 Payment.Baofu 段，
// 保证同一份 etc/*.yaml 配置（密钥路径、商户号等）不用改字段名就能搬过来用。
type Config struct {
	rest.RestConf

	// DB 可选：配了 admin 库 DSN 就从 pay_channels 表动态加载渠道配置（与
	// admin-api 读同一张表，方式照抄 admin-api/internal/svc/servicecontext.go
	// 的 loader/resolver 写法）；留空则退化为只用下面 Payment 段里的静态
	// yaml 渠道（本地开发/兜底）。
	DB struct {
		DataSource string `json:",optional"`
	}

	Payment struct {
		DefaultChannel string
		// TaxRate 目前没在这个服务里用到（结算/对账留在 admin-api），照抄字段是为了
		// 配置文件可以原样从 admin-api 复制过来，不用来回改
		TaxRate float64 `json:",default=0.06,optional"`
		Baofu   struct {
			Enabled                bool
			MemberId               string `json:",optional"`
			TerminalId             string `json:",optional"`
			Version                string `json:",default=4.0.0.0"`
			GatewayURL             string `json:",optional"`
			NotifyURL              string `json:",optional"`
			MerchantPrivateKeyPath string `json:",optional"`
			BaofuPublicKeyPath     string `json:",optional"`
			MerchantPrivateKeyPEM  string `json:",optional"`
			BaofuPublicKeyPEM      string `json:",optional"`
			Sandbox                bool   `json:",default=true"`
		}
		Alipay struct {
			Enabled         bool   `json:",optional"`
			Sandbox         bool   `json:",default=true"`
			AppId           string `json:",optional"`
			Pid             string `json:",optional"`
			PrivateKey      string `json:",optional"`
			AlipayPublicKey string `json:",optional"`
			SignType        string `json:",default=RSA2,optional"`
			Gateway         string `json:",optional"`
			NotifyURL       string `json:",optional"`
			ReturnURL       string `json:",optional"`
			QuitURL         string `json:",optional"`
			ProductCode     string `json:",default=QUICK_WAP_WAY,optional"`
		} `json:",optional"`
	}
}
