package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	AppID string `json:",default=health-recorder"`
	DB    struct {
		DataSource string `json:",optional"`
	}
	// Auth 只用于"校验" auth-center 签发的 Token（本服务不签发，登录走 auth-center）。
	// AccessSecret 必须与 auth-center 的 Auth.AccessSecret 是同一个值，否则解析失败。
	Auth struct {
		AccessSecret string `json:",optional"`
	}
	// AuthCenter 登录/发短信转发目标（platform-core/auth-center 的内网地址）。
	// 本服务只做转发 + 游客数据绑定，不自己验验证码。
	AuthCenter struct {
		BaseURL string `json:",optional,default=http://127.0.0.1:9003"`
	}
}
