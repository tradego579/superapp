package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	DB struct {
		DataSource string
	}
	Auth struct {
		AccessSecret string
		AccessExpire int64
		// AppID 是"请求没带 app_id 时"的缺省归属（向后兼容老的单 App 调用方）。
		// pkg-auth 已支持按请求传 app_id（GenerateForApp），调用方在 sms/send、
		// sms/login 的请求体里带 app_id 即可让同一个 auth-center 服务多个 App。
		AppID string `json:",optional"`
	}
	Dev struct {
		// 开发态固定验证码，不真实发短信，行为对齐
		// apps/photo-idphoto/api 的 Dev.SmsCode
		SmsCode string `json:",optional"`
	}
	// Notify 短信发送通道（platform-core/notification-center 的内网地址），
	// 行为完全照抄 apps/photo-idphoto/api 的 Notify 配置：验证码的生成/校验仍留在
	// 本服务进程内（见 svc 的 SaveSmsCode/VerifySmsCode），这里只负责把码送达手机。
	// Dev.SmsCode 非空时不会用到本配置（本地联调）；Dev.SmsCode 为空且本配置为空时，
	// 发短信接口返回 503「短信通道未配置」。
	Notify struct {
		BaseURL string `json:",optional"` // 例如 http://127.0.0.1:9006
	}
}
