package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	AppID string `json:",default=incense-wish"`
	DB    struct {
		DataSource string `json:",optional"`
	}
}
