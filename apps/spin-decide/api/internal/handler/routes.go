package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lumen/superapp-shared-go/pkg-auth"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/lumen/superapp-spin-decide/internal/model"
	"github.com/lumen/superapp-spin-decide/internal/store"
	"github.com/lumen/superapp-spin-decide/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodGet, Path: "/api/v1/meta", Handler: cors(meta(svcCtx))},
		// 手机号+验证码登录：本服务只做转发，验证码校验/签发 Token 都在 auth-center
		{Method: http.MethodPost, Path: "/api/v1/auth/sms/send", Handler: cors(smsSend(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/auth/sms/login", Handler: cors(smsLogin(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/wheels", Handler: cors(listWheels(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/spin/wheels", Handler: cors(saveWheel(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/spin/play", Handler: cors(play(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/records", Handler: cors(listRecords(svcCtx))},
	})
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Guest-Id")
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
	write(w, http.StatusOK, commontypes.Error(code, msg))
}

func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func guestID(r *http.Request) string {
	g := strings.TrimSpace(r.Header.Get("X-Guest-Id"))
	if g == "" {
		g = strings.TrimSpace(r.URL.Query().Get("guestId"))
	}
	if g == "" {
		return "anonymous"
	}
	if utf8.RuneCountInString(g) > 64 {
		return g[:64]
	}
	return g
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "spin-decide"})
	}
}

func meta(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"appId":   svcCtx.Config.AppID,
			"name":    "大转盘小决定",
			"tagline": "用转盘轻松做决定",
			"ref":     "Huawei AppGallery C101957955",
		})
	}
}

func listWheels(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 已登录自建盘按 user_id 过滤；游客维持 guest_id 过滤（内置盘都可见）
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListWheels(guestID(r), optionalUserID(svcCtx, r))})
	}
}

func saveWheel(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID    string   `json:"id"`
			Name  string   `json:"name"`
			Items []string `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, commontypes.CodeBadRequest, "参数错误")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || len(req.Items) < 2 {
			fail(w, commontypes.CodeBadRequest, "至少填写名称和 2 个选项")
			return
		}
		row := model.Wheel{
			ID: req.ID, GuestID: guestID(r), UserID: optionalUserID(svcCtx, r), Name: req.Name,
			Items: store.EncodeItems(req.Items), Builtin: 0, Status: 1, Sort: 20,
		}
		saved, err := svcCtx.Store.SaveWheel(row)
		if err != nil {
			fail(w, commontypes.CodeServerError, "保存失败")
			return
		}
		ok(w, saved)
	}
}

func play(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			WheelID string                 `json:"wheelId"`
			Tool    string                 `json:"tool"`
			Extra   map[string]interface{} `json:"extra"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		// 已登录同时写 user_id；guest_id 照写（游客行为完全不变）
		rec, err := svcCtx.Store.Play(guestID(r), optionalUserID(svcCtx, r), req.WheelID, req.Tool, req.Extra)
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		ok(w, rec)
	}
}

func listRecords(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 已登录按 user_id 过滤；游客维持 guest_id 过滤
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListRecords(guestID(r), optionalUserID(svcCtx, r), 50)})
	}
}

// ---- 登录相关：转发 auth-center + 可选鉴权 ----

var mobileRe = regexp.MustCompile(`^1[3-9]\d{9}$`)

// validMobile 手机号格式校验，规则照抄 apps/photo-idphoto/api 的同名函数。
func validMobile(m string) bool {
	return mobileRe.MatchString(m)
}

// optionalUser 可选鉴权：带了有效 Bearer Token 就解析出登录用户，没有/无效就当游客，
// 绝不拒绝请求——游客模式（X-Guest-Id）必须继续可用，未登录用户无感知。
func optionalUser(svcCtx *svc.ServiceContext, r *http.Request) *auth.UserContext {
	if svcCtx.JWT == nil {
		return nil
	}
	token := auth.ExtractBearer(r.Header.Get("Authorization"))
	if token == "" {
		return nil
	}
	u, err := svcCtx.JWT.Parse(token)
	if err != nil {
		return nil
	}
	return u
}

// optionalUserID 是 optionalUser 的便捷包装：未登录返回 0。
func optionalUserID(svcCtx *svc.ServiceContext, r *http.Request) int64 {
	if u := optionalUser(svcCtx, r); u != nil {
		return u.UserID
	}
	return 0
}

var authCenterHTTP = &http.Client{Timeout: 10 * time.Second}

// callAuthCenter 转发请求到 auth-center 并解出统一响应。body 里统一补上 app_id，
// 让 auth-center 按本 App 归属用户、签发带 app_id 的 Token。
func callAuthCenter(svcCtx *svc.ServiceContext, path string, body map[string]interface{}) (*commontypes.Resp, error) {
	body["app_id"] = svcCtx.Config.AppID
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	base := strings.TrimRight(svcCtx.Config.AuthCenter.BaseURL, "/")
	resp, err := authCenterHTTP.Post(base+path, "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var env commontypes.Resp
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return nil, err
	}
	return &env, nil
}

// proxyAuthCenterResult 把 auth-center 的响应原样透传给客户端
// （devHint 等字段都在 data 里，由 auth-center 决定是否回显）。
func proxyAuthCenterResult(w http.ResponseWriter, env *commontypes.Resp, err error) bool {
	if err != nil {
		fail(w, 502, "登录服务不可用，请稍后再试")
		return false
	}
	if env.Code != commontypes.CodeSuccess {
		msg := env.Msg
		if msg == "" {
			msg = env.Message
		}
		fail(w, env.Code, msg)
		return false
	}
	return true
}

func smsSend(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
		}
		if err := decode(r, &req); err != nil || !validMobile(strings.TrimSpace(req.Mobile)) {
			fail(w, 400, "请输入手机号")
			return
		}
		env, err := callAuthCenter(svcCtx, "/internal/v1/auth/sms/send", map[string]interface{}{
			"mobile": strings.TrimSpace(req.Mobile),
		})
		if !proxyAuthCenterResult(w, env, err) {
			return
		}
		ok(w, env.Data)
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
		env, err := callAuthCenter(svcCtx, "/internal/v1/auth/sms/login", map[string]interface{}{
			"mobile": strings.TrimSpace(req.Mobile),
			"code":   strings.TrimSpace(req.Code),
		})
		if !proxyAuthCenterResult(w, env, err) {
			return
		}
		// 登录成功：如果请求带了 X-Guest-Id 头，把该游客的存量转盘/记录绑定到账号，
		// 游客期产生的数据无缝过渡。绑定失败不影响登录结果（下次登录会再绑）。
		if data, okData := env.Data.(map[string]interface{}); okData {
			if user, okUser := data["user"].(map[string]interface{}); okUser {
				if id, okID := user["id"].(float64); okID && id > 0 {
					if g := strings.TrimSpace(r.Header.Get("X-Guest-Id")); g != "" {
						_ = svcCtx.Store.BindGuest(g, int64(id))
					}
				}
			}
		}
		ok(w, env.Data)
	}
}
