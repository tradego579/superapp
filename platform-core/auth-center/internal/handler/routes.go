package handler

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lumen/superapp-auth-center/internal/model"
	"github.com/lumen/superapp-auth-center/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	notificationsdk "github.com/lumen/superapp-shared-go/pkg-notification-sdk"

	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// RegisterRoutes 路由风格照抄
// apps/photo-idphoto/api/internal/handler/routes.go：hand-written closure +
// rest.Route，不是 goctl 生成的 logic/types 分层（这个仓库两个现有 go-zero 服务
// 都是这个写法，auth-center 跟着保持一致，方便对比）。
func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodPost, Path: "/internal/v1/auth/sms/send", Handler: cors(smsSend(svcCtx))},
		{Method: http.MethodPost, Path: "/internal/v1/auth/sms/login", Handler: cors(smsLogin(svcCtx))},
	})
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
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
	status := http.StatusOK
	if code == commontypes.CodeUnauthorized {
		status = http.StatusUnauthorized
	}
	write(w, status, commontypes.Error(code, msg))
}

func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "auth-center"})
	}
}

// requestAppID 解析请求体里的 app_id：调用方带了就按调用方的归属用户/签发 Token，
// 没带则回落 Config.Auth.AppID（兼容还没传 app_id 的老调用方）。
func requestAppID(svcCtx *svc.ServiceContext, reqAppID string) string {
	if appID := strings.TrimSpace(reqAppID); appID != "" {
		return appID
	}
	return strings.TrimSpace(svcCtx.Config.Auth.AppID)
}

// randomSmsCode 生成 6 位数字验证码（crypto/rand），仅在走真实短信通道
// （Dev.SmsCode 为空且配了 Notify.BaseURL）时使用。实现复制自
// apps/photo-idphoto/api/internal/handler/routes.go，有意不 import（跨服务拷贝，
// 避免服务之间直接依赖对方 internal 包）。
func randomSmsCode() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = '0' + b[i]%10
	}
	return string(b), nil
}

func ensureUser(svcCtx *svc.ServiceContext, mobile, appID string) (*model.User, error) {
	var u model.User
	err := svcCtx.DB.Where("mobile = ? AND app_id = ?", mobile, appID).First(&u).Error
	if err == nil {
		return &u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	u = model.User{
		Mobile:   mobile,
		AppID:    appID,
		Nickname: "用户" + mobile[len(mobile)-4:],
		Status:   1,
	}
	if err := svcCtx.DB.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func issueToken(svcCtx *svc.ServiceContext, u *model.User) map[string]interface{} {
	// 按用户的 app_id 归属签发（GenerateForApp），Token 里带 app_id 便于下游服务
	// 校验令牌归属；u.AppID 为空时回落 JWTConfig.AppID，行为与旧的 Generate 一致。
	token, exp, _ := svcCtx.JWT.GenerateForApp(u.ID, u.Mobile, u.AppID)
	return map[string]interface{}{
		"token":    token,
		"expireAt": exp.Format(time.RFC3339),
		"user": map[string]interface{}{
			"id":       u.ID,
			"mobile":   u.Mobile,
			"nickname": u.Nickname,
			"avatar":   u.Avatar,
		},
	}
}

// smsSend / smsLogin：跟 photo-idphoto/api 的 smsSend/smsLogin 行为一致
// （同样的开发态验证码逻辑、同样的响应结构），这里只是把它单独跑成一个服务。
// 没有搬 oneClickLogin / wxLogin——那两个在 photo-idphoto/api 里目前是占位实现
// （一键登录固定测试手机号、微信登录用时间戳伪造手机号，都没有接真正的三方 SDK），
// 不是能直接复用的通用能力，等它们接了真实的三方登录 SDK 之后再考虑要不要收进来。
func smsSend(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
			AppID  string `json:"app_id"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" {
			fail(w, 400, "请输入手机号")
			return
		}
		mobile := strings.TrimSpace(req.Mobile)
		appID := requestAppID(svcCtx, req.AppID)
		// 三段行为完全照抄 apps/photo-idphoto/api 的 smsSend：
		// 1) Dev.SmsCode 非空 → 本地联调，回显 devHint，不真实发短信；
		// 2) 否则配了 Notify.BaseURL → 随机码 + 经 notification-center 送达，
		//    发送成功才把码落进内存（失败不落码，避免用户永远收不到却占用一次性验证码）；
		// 3) 两者都没有 → 503「短信通道未配置」。
		code := strings.TrimSpace(svcCtx.Config.Dev.SmsCode)
		out := map[string]interface{}{"sent": true}
		if code != "" {
			// 仅本地 Dev.SmsCode 非空时回显；生产必须留空且走真实短信通道
			out["devHint"] = "开发环境验证码 " + code
		} else {
			// 真实通道：经 notification-center 送达（见 svc.ServiceContext.Notify）。
			// 验证码的生成/校验仍留在本服务，notification-center 只负责送达。
			if svcCtx.Notify == nil {
				fail(w, 503, "短信通道未配置，请稍后再试")
				return
			}
			var err error
			code, err = randomSmsCode()
			if err != nil {
				fail(w, 500, "验证码生成失败，请稍后再试")
				return
			}
			if _, err := svcCtx.Notify.SendSMS(r.Context(), &notificationsdk.SendSMSRequest{
				AppID:  appID,
				Mobile: mobile,
				Scene:  "verify_code",
				Params: map[string]string{"code": code},
			}); err != nil {
				fail(w, 502, "验证码发送失败，请稍后再试")
				return
			}
		}
		svcCtx.SaveSmsCode(mobile, code)
		ok(w, out)
	}
}

func smsLogin(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
			Code   string `json:"code"`
			AppID  string `json:"app_id"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" || req.Code == "" {
			fail(w, 400, "手机号或验证码不能为空")
			return
		}
		if !svcCtx.VerifySmsCode(req.Mobile, req.Code) {
			fail(w, 400, "验证码错误")
			return
		}
		u, err := ensureUser(svcCtx, req.Mobile, requestAppID(svcCtx, req.AppID))
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, issueToken(svcCtx, u))
	}
}
