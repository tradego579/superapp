package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/lumen/superapp-notification-center/internal/svc"
	"github.com/lumen/superapp-notification-center/pkg/notification"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterRoutes 三个接口：
//   - /sms/code/send、/sms/code/verify：验证码场景专用，内存态存取（见
//     ServiceContext.SaveCode/VerifyCode），跟 photo-idphoto/api 的
//     /api/v1/auth/sms/send 行为对齐（同样返回 devHint）
//   - /sms/send：非验证码场景的通用短信（比如订单通知），直接过 Provider，
//     不落内存态、不做校验，调用方自己保证幂等
//
// 这个服务目前没有真实短信网关（只有 MockProvider，见 README「现状」），
// 所以 /sms/send 现在实际效果等于打一行日志，不会真的发短信。
func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: healthHandler()},
		{Method: http.MethodPost, Path: "/internal/v1/notify/sms/code/send", Handler: smsCodeSend(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/notify/sms/code/verify", Handler: smsCodeVerify(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/notify/sms/send", Handler: smsSend(svcCtx)},
	})
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "notification-center"})
	}
}

func smsCodeSend(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID  string `json:"app_id"`
			Mobile string `json:"mobile"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" {
			fail(w, 400, "请输入手机号")
			return
		}
		code := strings.TrimSpace(svcCtx.Config.Notification.Dev.SmsCode)
		if code == "" {
			fail(w, 503, "短信通道未配置，请稍后再试")
			return
		}
		svcCtx.SaveCode(req.Mobile, code)

		channel := svcCtx.Config.Notification.DefaultChannel
		if provider, exists := svcCtx.Manager.Resolve(channel); exists {
			_, _ = provider.SendSMS(r.Context(), notification.SMSRequest{
				AppID:  req.AppID,
				Mobile: req.Mobile,
				Scene:  "verify_code",
				Params: map[string]string{"code": code},
			})
		}
		ok(w, map[string]interface{}{"sent": true, "devHint": "开发环境验证码 " + code})
	}
}

func smsCodeVerify(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID  string `json:"app_id"`
			Mobile string `json:"mobile"`
			Code   string `json:"code"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" || req.Code == "" {
			fail(w, 400, "手机号或验证码不能为空")
			return
		}
		if !svcCtx.VerifyCode(req.Mobile, req.Code) {
			fail(w, 400, "验证码错误或已过期")
			return
		}
		ok(w, map[string]interface{}{"verified": true})
	}
}

func smsSend(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID   string            `json:"app_id"`
			Mobile  string            `json:"mobile"`
			Scene   string            `json:"scene"`
			Params  map[string]string `json:"params"`
			Channel string            `json:"channel"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" || req.Scene == "" {
			fail(w, 400, "mobile 和 scene 不能为空")
			return
		}
		channel := req.Channel
		if channel == "" {
			channel = svcCtx.Config.Notification.DefaultChannel
		}
		provider, exists := svcCtx.Manager.Resolve(channel)
		if !exists {
			fail(w, 400, "未知的短信 channel: "+channel)
			return
		}
		result, err := provider.SendSMS(r.Context(), notification.SMSRequest{
			AppID:  req.AppID,
			Mobile: req.Mobile,
			Scene:  req.Scene,
			Params: req.Params,
		})
		if err != nil {
			fail(w, 500, "发送失败: "+err.Error())
			return
		}
		ok(w, map[string]interface{}{"sent": true, "provider": result.Provider, "message_id": result.MessageID})
	}
}

func write(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data interface{}) {
	write(w, http.StatusOK, commontypes.Success(data))
}

func fail(w http.ResponseWriter, code int, msg string) {
	write(w, http.StatusOK, commontypes.Error(code, msg))
}

func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
