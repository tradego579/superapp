package alipay

import (
	"encoding/json"
	"strings"
)

const (
	Name            = "alipay"
	ProductWapPay   = "QUICK_WAP_WAY"
	GatewayProd     = "https://openapi.alipay.com/gateway.do"
	GatewaySandbox  = "https://openapi-sandbox.dl.alipaydev.com/gateway.do"
	DefaultNotify   = "https://www.dogxfast.com/api/v1/pay/notify/alipay"
	DefaultReturn   = "https://www.dogxfast.com/a/photo/pay/return"
	DefaultQuit     = "https://www.dogxfast.com/a/photo/"
)

type Config struct {
	Enabled        bool
	Sandbox        bool
	AppID          string
	PID            string
	PrivateKey     string
	AlipayPublicKey string
	SignType       string
	Gateway        string
	NotifyURL      string
	ReturnURL      string
	QuitURL        string
	ProductCode    string
}

func (c Config) gateway() string {
	if strings.TrimSpace(c.Gateway) != "" {
		return c.Gateway
	}
	if c.Sandbox {
		return GatewaySandbox
	}
	return GatewayProd
}

func (c Config) signType() string {
	if strings.TrimSpace(c.SignType) != "" {
		return c.SignType
	}
	return "RSA2"
}

func (c Config) productCode() string {
	if strings.TrimSpace(c.ProductCode) != "" {
		return c.ProductCode
	}
	return ProductWapPay
}

func (c Config) ready() bool {
	return strings.TrimSpace(c.AppID) != "" && strings.TrimSpace(c.PrivateKey) != ""
}

func ParseChannelConfig(raw string) Config {
	cfg := Config{
		Sandbox:     true,
		SignType:    "RSA2",
		ProductCode: ProductWapPay,
		NotifyURL:   DefaultNotify,
		ReturnURL:   DefaultReturn,
		QuitURL:     DefaultQuit,
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return cfg
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return cfg
	}
	str := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				if s, ok := v.(string); ok {
					return strings.TrimSpace(s)
				}
			}
		}
		return ""
	}
	boolVal := func(keys ...string) (bool, bool) {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				switch t := v.(type) {
				case bool:
					return t, true
				case string:
					if t == "true" || t == "1" {
						return true, true
					}
					if t == "false" || t == "0" {
						return false, true
					}
				}
			}
		}
		return false, false
	}
	cfg.AppID = str("appId", "app_id", "APPID")
	cfg.PID = str("pid", "sellerId", "seller_id")
	cfg.PrivateKey = str("privateKey", "private_key")
	cfg.AlipayPublicKey = str("alipayPublicKey", "alipay_public_key")
	if v := str("signType", "sign_type"); v != "" {
		cfg.SignType = v
	}
	if v := str("gateway", "gatewayURL", "GatewayURL"); v != "" {
		cfg.Gateway = v
	}
	if v := str("notifyURL", "notify_url"); v != "" {
		cfg.NotifyURL = v
	}
	if v := str("returnURL", "return_url"); v != "" {
		cfg.ReturnURL = v
	}
	if v := str("quitURL", "quit_url"); v != "" {
		cfg.QuitURL = v
	}
	if v := str("productCode", "product_code"); v != "" {
		cfg.ProductCode = v
	}
	if v, ok := boolVal("sandbox", "Sandbox"); ok {
		cfg.Sandbox = v
	}
	if v, ok := boolVal("enabled", "Enabled"); ok {
		cfg.Enabled = v
	} else {
		cfg.Enabled = true
	}
	return cfg
}

func Merge(base, over Config) Config {
	out := base
	if over.AppID != "" {
		out.AppID = over.AppID
	}
	if over.PID != "" {
		out.PID = over.PID
	}
	if over.PrivateKey != "" {
		out.PrivateKey = over.PrivateKey
	}
	if over.AlipayPublicKey != "" {
		out.AlipayPublicKey = over.AlipayPublicKey
	}
	if over.SignType != "" {
		out.SignType = over.SignType
	}
	if over.Gateway != "" {
		out.Gateway = over.Gateway
	}
	if over.NotifyURL != "" {
		out.NotifyURL = over.NotifyURL
	}
	if over.ReturnURL != "" {
		out.ReturnURL = over.ReturnURL
	}
	if over.QuitURL != "" {
		out.QuitURL = over.QuitURL
	}
	if over.ProductCode != "" {
		out.ProductCode = over.ProductCode
	}
	out.Sandbox = over.Sandbox
	out.Enabled = over.Enabled
	return out
}
