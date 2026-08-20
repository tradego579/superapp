package config

import "github.com/zeromicro/go-zero/rest"

// Config Notification.DefaultChannel 可填 "mock"（只打日志，不真实发送）或
// "aliyun"（阿里云短信，需要下面 Aliyun 四件套配齐才会注册，见
// internal/svc/servicecontext.go）。Dev.SmsCode 跟 photo-idphoto/api、
// auth-center 的同名字段是一回事：非空时校验码始终放行，方便本地联调不用真的收短信。
type Config struct {
	rest.RestConf
	Notification struct {
		DefaultChannel    string `json:",default=mock"`
		CodeExpireSeconds int    `json:",default=600"`
		Aliyun            struct {
			AccessKeyId     string `json:",optional"`
			AccessKeySecret string `json:",optional"`
			SignName        string `json:",optional"`
			TemplateCode    string `json:",optional"` // verify_code 场景模板编号
			Endpoint        string `json:",optional,default=dysmsapi.aliyuncs.com"`
		}
		Dev struct {
			SmsCode string `json:",optional"`
		}
	}
}
