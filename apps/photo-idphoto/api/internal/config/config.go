package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	DB struct {
		DataSource string
	}
	Auth struct {
		AccessSecret    string
		AccessExpire    int64
		SkipSmsMobiles  string `json:",optional"` // 逗号分隔，这些号码可免短信登录（本机 SIM / 指定号）
		AllowSimLogin   bool   `json:",default=true"`
	}
	AppID string `json:",optional,default=photo-idphoto"`
	Dev   struct {
		SmsCode string
		MockPay bool
	}
	// Notify 短信发送通道（platform-core/notification-center 的内网地址）。
	// 验证码的生成/校验仍留在本服务进程内（见 svc 的 SaveSmsCode/VerifySmsCode），
	// 这里只负责"把码送达用户手机"。Dev.SmsCode 非空时不会用到本配置（本地联调）；
	// 生产环境 Dev.SmsCode 为空且本配置为空时，发短信接口返回 503"短信通道未配置"。
	Notify struct {
		BaseURL string `json:",optional"` // 例如 http://127.0.0.1:9006
	}
	Pay struct {
		AdminURL string `json:",optional,default=http://127.0.0.1:9001"`
		Channel  string `json:",optional,default=alipay"`
	}
	// AI 图像处理：模型/动态库缺失时服务优雅降级（抠图类接口返回 503）
	AI struct {
		ModelPath   string `json:",optional,default=./models/u2net_human_seg.onnx"`
		ORTLibPath  string `json:",optional"` // 空时依次尝试 ./lib/libonnxruntime.so(或 .dylib)、系统库
		CascadePath string `json:",optional,default=./assets/facefinder"`
		MaxSide     int    `json:",optional,default=1280"`
	}
	Storage struct {
		UploadDir  string `json:",optional,default=./uploads"`
		PublicBase string `json:",optional,default=/uploads"`
	}
	Version struct {
		Latest     string `json:",optional,default=1.0.0"`
		MinSupport string `json:",optional,default=1.0.0"`
		Url        string `json:",optional"`
	}
}
