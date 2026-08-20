package config

import "github.com/zeromicro/go-zero/rest"

// Config Notification.DefaultChannel 目前只能填 "mock"（唯一注册了的 Provider，
// 见 internal/svc/servicecontext.go）。Dev.SmsCode 跟 photo-idphoto/api、
// auth-center 的同名字段是一回事：非空时校验码始终放行，方便本地联调不用真的收短信。
type Config struct {
	rest.RestConf
	Notification struct {
		DefaultChannel    string `json:",default=mock"`
		CodeExpireSeconds int    `json:",default=600"`
		Dev               struct {
			SmsCode string `json:",optional"`
		}
	}
}
