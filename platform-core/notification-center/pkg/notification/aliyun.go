package notification

import (
	"context"
	"encoding/json"
	"fmt"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

// AliyunConfig 阿里云短信（dysmsapi）配置。四个必填字段都非空才算"已配置"，
// 见 Configured()；servicecontext.go 只会在已配置时注册这个 Provider。
//
// 密钥不要写进代码仓库：本地 etc/notification-center.yaml 留空，
// 生产配置由 scripts/deploy.sh 从 infra/deploy.env 的 ALIYUN_SMS_* 渲染。
type AliyunConfig struct {
	AccessKeyId     string
	AccessKeySecret string
	SignName        string
	TemplateCode    string // verify_code 场景使用的模板编号（如 SMS_123456789）
	Endpoint        string // 空时默认 dysmsapi.aliyuncs.com
}

// Configured 四个必填字段都非空才返回 true。故意不用"部分配置就启用"：
// 配了一半的 Provider 注册进去只会在发送时才报错，不如启动时就当作没配。
func (c AliyunConfig) Configured() bool {
	return c.AccessKeyId != "" && c.AccessKeySecret != "" && c.SignName != "" && c.TemplateCode != ""
}

// AliyunProvider 阿里云短信 Provider。签名/请求构造全部交给官方 V2 SDK
// （alibabacloud-go/dysmsapi-20170525，按产品拆包的轻量版，不是体积巨大的
// aliyun/alibaba-cloud-sdk-go 单体包），不手写 HMAC 签名——手写签名出错时
// 没有真实凭证很难发现问题，这正是 v1 只有 MockProvider 的原因。
type AliyunProvider struct {
	cfg    AliyunConfig
	client *dysmsapi.Client
}

func NewAliyunProvider(cfg AliyunConfig) (*AliyunProvider, error) {
	if cfg.Endpoint == "" {
		cfg.Endpoint = "dysmsapi.aliyuncs.com"
	}
	client, err := dysmsapi.NewClient(&openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKeyId),
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
		Endpoint:        tea.String(cfg.Endpoint),
	})
	if err != nil {
		return nil, fmt.Errorf("aliyun sms: 初始化客户端失败: %w", err)
	}
	return &AliyunProvider{cfg: cfg, client: client}, nil
}

func (p *AliyunProvider) Name() string { return "aliyun" }

func (p *AliyunProvider) SendSMS(ctx context.Context, req SMSRequest) (*SMSResult, error) {
	// v1 只配了 verify_code 一个场景的模板；其它场景（订单通知等）真要接时
	// 把 TemplateCode 升级成 scene → 模板的映射配置即可，接口不用变。
	if req.Scene != "verify_code" {
		return nil, fmt.Errorf("aliyun sms: 场景 %q 没有配置模板（当前只支持 verify_code）", req.Scene)
	}
	param, err := json.Marshal(req.Params)
	if err != nil {
		return nil, fmt.Errorf("aliyun sms: 模板参数序列化失败: %w", err)
	}

	resp, err := p.client.SendSms(&dysmsapi.SendSmsRequest{
		PhoneNumbers:  tea.String(req.Mobile),
		SignName:      tea.String(p.cfg.SignName),
		TemplateCode:  tea.String(p.cfg.TemplateCode),
		TemplateParam: tea.String(string(param)),
	})
	if err != nil {
		return nil, fmt.Errorf("aliyun sms: 请求失败: %w", err)
	}
	// 阿里云短信的业务错误（签名未审核、模板不存在、触发流控等）HTTP 也是 200，
	// 必须看响应体里的 Code，只有 "OK" 才是真的受理成功。
	body := resp.Body
	if body == nil {
		return nil, fmt.Errorf("aliyun sms: 响应体为空")
	}
	if tea.StringValue(body.Code) != "OK" {
		return nil, fmt.Errorf("aliyun sms: 发送被拒 code=%s message=%s",
			tea.StringValue(body.Code), tea.StringValue(body.Message))
	}
	return &SMSResult{Provider: "aliyun", MessageID: tea.StringValue(body.BizId)}, nil
}
