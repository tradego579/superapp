package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lumen/superapp-auth-center/internal/model"
	"github.com/lumen/superapp-auth-center/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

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

func ensureUser(svcCtx *svc.ServiceContext, mobile string) (*model.User, error) {
	var u model.User
	err := svcCtx.DB.Where("mobile = ?", mobile).First(&u).Error
	if err == nil {
		return &u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	u = model.User{
		Mobile:   mobile,
		Nickname: "用户" + mobile[len(mobile)-4:],
		Status:   1,
	}
	if err := svcCtx.DB.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func issueToken(svcCtx *svc.ServiceContext, u *model.User) map[string]interface{} {
	token, exp, _ := svcCtx.JWT.Generate(u.ID, u.Mobile)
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
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" {
			fail(w, 400, "请输入手机号")
			return
		}
		code := strings.TrimSpace(svcCtx.Config.Dev.SmsCode)
		if code == "" {
			fail(w, 503, "短信通道未配置，请稍后再试")
			return
		}
		svcCtx.SaveSmsCode(req.Mobile, code)
		ok(w, map[string]interface{}{"sent": true, "devHint": "开发环境验证码 " + code})
	}
}

func smsLogin(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
			Code   string `json:"code"`
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" || req.Code == "" {
			fail(w, 400, "手机号或验证码不能为空")
			return
		}
		if !svcCtx.VerifySmsCode(req.Mobile, req.Code) {
			fail(w, 400, "验证码错误")
			return
		}
		u, err := ensureUser(svcCtx, req.Mobile)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, issueToken(svcCtx, u))
	}
}
