package config

import (
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	DB struct {
		DataSource string
	}

	// PhotoDB C 端业务库（规格/套餐/订单等），与系统库分离
	PhotoDB struct {
		DataSource string `json:",optional"`
	}

	Redis struct {
		Host string
		Type string
		Pass string
	}

	Auth struct {
		AccessSecret         string
		AccessExpire         int64
		AllowDefaultPassword bool   `json:",optional"`
		BootstrapPassword    string `json:",optional"`
	}

	Storage struct {
		Provider       string
		LocalPath      string
		MinioEndpoint  string
		MinioAccessKey string
		MinioSecretKey string
		MinioBucket    string
		MinioUseSSL    bool
		OSSAccessKey   string
		OSSSecretKey   string
		OSSEndpoint    string
		OSSBucket      string
	}

	Payment struct {
		DefaultChannel string
		// CenterURL 支付边界开关：非空（如 http://127.0.0.1:9004）时创建支付/
		// 查询/回调验签解析改走 HTTP 调 payment-center（remote 模式）；留空 =
		// 进程内 local 模式（默认，保持现状）。生产回滚只需把这项清空。
		// 两种模式用的是同一份支付库代码（shared-libs/go/pkg-payment）。
		CenterURL string `json:",optional"`
		// TaxRate 结算增值税率（小数口径，如 0.06 = 6%），默认 0.06
		TaxRate float64 `json:",default=0.06"`
		Baofu   struct {
			Enabled                bool
			MemberId               string
			TerminalId             string
			Version                string `json:",default=4.0.0.0"`
			GatewayURL             string
			NotifyURL              string
			MerchantPrivateKeyPath string
			BaofuPublicKeyPath     string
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

	// Media 投放渠道回传密钥（推啊 / 百度等）
	Media struct {
		AoAdvertKey    string `json:",optional"`
		BaiduOcpcToken string `json:",optional"`
	} `json:",optional"`
}
