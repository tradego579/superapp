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
		// AppID 这一版 auth-center 只服务单个 App（见 README「现状与范围」），
		// 签发的 Token 会带上这个 app_id。想服务多个 App 的话，v1 的做法是
		// 分别起多个 auth-center 实例（不同端口/不同配置文件），每个绑定一个 AppID；
		// 真正的"一个服务多租户"需要扩展 pkg-auth 支持按请求传 app_id，这个 v1 没做
		// （改 pkg-auth 会影响 photo-api / admin-api 两个现有服务的签名，
		// 需要在有 Go 工具链的环境里跑一遍两边的 go build 才能改，这次没做）。
		AppID string `json:",optional"`
	}
	Dev struct {
		// 开发态固定验证码，不真实发短信，行为对齐
		// apps/photo-idphoto/api 的 Dev.SmsCode
		SmsCode string `json:",optional"`
	}
}
