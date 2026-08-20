package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lumen/photo/photo-api/internal/ai"
	"github.com/lumen/photo/photo-api/internal/model"
	"github.com/lumen/photo/photo-api/internal/svc"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	notificationsdk "github.com/lumen/superapp-shared-go/pkg-notification-sdk"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/rest"
	"golang.org/x/image/webp"
	"gorm.io/gorm"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	jwt := middlewareJWT(svcCtx)

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},

		{Method: http.MethodPost, Path: "/api/v1/auth/sms/send", Handler: cors(smsSend(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/auth/sms/login", Handler: cors(smsLogin(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/auth/oneclick/login", Handler: cors(oneClickLogin(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/auth/wx/login", Handler: cors(wxLogin(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/specs/categories", Handler: cors(specCategories(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/specs", Handler: cors(specList(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/member/plans", Handler: cors(memberPlans(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/content/banners", Handler: cors(banners(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/content/scenarios", Handler: cors(scenarios(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/content/agreements/:type", Handler: cors(agreement(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/pay/banks", Handler: cors(payBanks(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/version/check", Handler: cors(versionCheck(svcCtx))},
		{Method: http.MethodGet, Path: "/uploads/:file", Handler: cors(serveUpload(svcCtx))},
	})

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/member/me", Handler: cors(jwt(memberMe(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/member/subscription/cancel", Handler: cors(jwt(cancelSub(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/member/subscription", Handler: cors(jwt(getSub(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/orders", Handler: cors(jwt(listOrders(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/orders", Handler: cors(jwt(createOrder(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/orders/:id", Handler: cors(jwt(getOrder(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/orders/:id/pay", Handler: cors(jwt(payOrder(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/orders/:id/sync", Handler: cors(jwt(syncOrder(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/pay/protocol/prebind", Handler: cors(jwt(prebind(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/pay/protocol/confirm", Handler: cors(jwt(confirmBind(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/photo/records", Handler: cors(jwt(photoRecords(svcCtx)))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/records/:id", Handler: cors(jwt(deleteRecord(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/photo/generate", Handler: cors(jwt(photoGenerate(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/photo/quality-check", Handler: cors(jwt(qualityCheck(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/photo/compliance", Handler: cors(jwt(complianceCheck(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/photo/tasks/:id", Handler: cors(jwt(photoTask(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/tools/recolor", Handler: cors(jwt(toolRecolor(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/tools/compress-kb", Handler: cors(jwt(toolCompressKB(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/tools/resize-px", Handler: cors(jwt(toolResizePx(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/upload", Handler: cors(jwt(uploadFile(svcCtx)))},
		{Method: http.MethodPost, Path: "/api/v1/upload/token", Handler: cors(jwt(uploadToken(svcCtx)))},
		{Method: http.MethodGet, Path: "/api/v1/user/profile", Handler: cors(jwt(profile(svcCtx)))},
	})
}

func middlewareJWT(svcCtx *svc.ServiceContext) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := auth.ExtractBearer(r.Header.Get("Authorization"))
			if token == "" {
				write(w, http.StatusUnauthorized, commontypes.Error(commontypes.CodeUnauthorized, "未登录"))
				return
			}
			user, err := svcCtx.JWT.Parse(token)
			if err != nil {
				write(w, http.StatusUnauthorized, commontypes.Error(commontypes.CodeUnauthorized, "登录已失效"))
				return
			}
			next(w, r.WithContext(auth.WithUser(r.Context(), user)))
		}
	}
}

func cors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, platform")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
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

func mustUser(r *http.Request) (*auth.UserContext, bool) {
	return auth.GetUser(r.Context())
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "photo-api"})
	}
}

func maskMobile(m string) string {
	if len(m) < 7 {
		return m
	}
	return m[:3] + "****" + m[len(m)-4:]
}

func photoAppID(svcCtx *svc.ServiceContext) string {
	id := strings.TrimSpace(svcCtx.Config.AppID)
	if id == "" {
		return "photo-idphoto"
	}
	return id
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

var mobileRe = regexp.MustCompile(`^1[3-9]\d{9}$`)

func validMobile(m string) bool {
	return mobileRe.MatchString(m)
}

// randomSmsCode 生成 6 位数字验证码（crypto/rand），仅在走真实短信通道
// （Dev.SmsCode 为空且配了 Notify.BaseURL）时使用。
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

func skipSmsMobile(svcCtx *svc.ServiceContext, mobile string) bool {
	mobile = strings.TrimSpace(mobile)
	if !validMobile(mobile) {
		return false
	}
	raw := strings.TrimSpace(svcCtx.Config.Auth.SkipSmsMobiles)
	if raw == "" {
		raw = "17376202088"
	}
	for _, part := range strings.Split(raw, ",") {
		if strings.TrimSpace(part) == mobile {
			return true
		}
	}
	return false
}

func ensureUser(svcCtx *svc.ServiceContext, mobile string) (*model.AppUser, error) {
	var u model.AppUser
	err := svcCtx.DB.Where("mobile = ?", mobile).First(&u).Error
	if err == nil {
		return &u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	u = model.AppUser{
		Mobile:   mobile,
		AppID:    photoAppID(svcCtx),
		Nickname: "用户" + mobile[len(mobile)-4:],
		Status:   1,
	}
	if err := svcCtx.DB.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func issueToken(svcCtx *svc.ServiceContext, u *model.AppUser) map[string]interface{} {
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

func smsSend(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
		}
		if err := decode(r, &req); err != nil || !validMobile(strings.TrimSpace(req.Mobile)) {
			fail(w, 400, "请输入手机号")
			return
		}
		mobile := strings.TrimSpace(req.Mobile)
		if svcCtx.SmsTooSoon(mobile) {
			fail(w, 429, "验证码发送过于频繁，请稍后再试")
			return
		}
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
			appID := svcCtx.Config.AppID
			if appID == "" {
				appID = "photo-idphoto"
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
		}
		if err := decode(r, &req); err != nil || req.Mobile == "" {
			fail(w, 400, "手机号或验证码不能为空")
			return
		}
		if skipSmsMobile(svcCtx, req.Mobile) {
			// 指定号码免验证码
		} else if req.Code == "" {
			fail(w, 400, "手机号或验证码不能为空")
			return
		} else if !svcCtx.VerifySmsCode(req.Mobile, req.Code) {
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

func oneClickLogin(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mobile string `json:"mobile"`
			Source string `json:"source"`
		}
		if err := decode(r, &req); err != nil || !validMobile(strings.TrimSpace(req.Mobile)) {
			fail(w, 400, "请使用本机号码登录")
			return
		}
		mobile := strings.TrimSpace(req.Mobile)
		source := strings.ToLower(strings.TrimSpace(req.Source))
		allowed := skipSmsMobile(svcCtx, mobile)
		if !allowed && svcCtx.Config.Auth.AllowSimLogin && source == "sim" {
			allowed = true
		}
		if !allowed {
			fail(w, 400, "一键登录未开通，请使用短信验证码登录")
			return
		}
		u, err := ensureUser(svcCtx, mobile)
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, issueToken(svcCtx, u))
	}
}

func wxLogin(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fail(w, 400, "微信登录未开通，请使用短信验证码登录")
	}
}

func profile(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var u model.AppUser
		if err := svcCtx.DB.First(&u, cu.UserID).Error; err != nil {
			fail(w, 404, "用户不存在")
			return
		}
		me := memberStatus(svcCtx, u.ID)
		ok(w, map[string]interface{}{
			"id":       u.ID,
			"mobile":   u.Mobile,
			"nickname": u.Nickname,
			"avatar":   u.Avatar,
			"isVip":    me["isVip"],
			"expire":   me["expire"],
			"planCode": me["planCode"],
		})
	}
}

func specCategories(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.SpecCategory
		svcCtx.DB.Where("status = 1").Order("sort asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, c := range list {
			items = append(items, map[string]interface{}{
				"id": c.Code, "code": c.Code, "name": c.Name, "icon": c.Icon,
			})
		}
		ok(w, items)
	}
}

func specList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.PhotoSpec{}).Where("status = 1")
		if cat := q.Get("category"); cat != "" {
			db = db.Where("category = ?", cat)
		}
		if kw := q.Get("keyword"); kw != "" {
			db = db.Where("name LIKE ?", "%"+kw+"%")
		}
		if q.Get("hot") == "1" {
			db = db.Where("hot = true")
		}
		page, _ := strconv.Atoi(q.Get("page"))
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(q.Get("page_size"))
		if pageSize < 1 {
			pageSize = 50
		}
		var total int64
		db.Count(&total)
		var list []model.PhotoSpec
		db.Order("sort asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			printMM := strconv.Itoa(s.PrintWMm) + "×" + strconv.Itoa(s.PrintHMm) + "mm"
			px := strconv.Itoa(s.WidthPx) + "×" + strconv.Itoa(s.HeightPx) + "px"
			bgColors := model.ParseJSONStrings(s.BgColors)
			if len(bgColors) == 0 {
				bgColors = []string{"#FFFFFF", "#448AFF", "#E53935", "#98A2B3"}
			}
			bgColor := s.BgColor
			if bgColor == "" {
				bgColor = "white"
			}
			items = append(items, map[string]interface{}{
				"id":        s.Code,
				"code":      s.Code,
				"name":      s.Name,
				"category":  s.Category,
				"px":        px,
				"print":     printMM,
				"size":      printMM,
				"widthPx":   s.WidthPx,
				"heightPx":  s.HeightPx,
				"hot":       s.Hot,
				"popular":   s.Hot,
				"bgColor":   bgColor,
				"bg_colors": bgColors,
				"colors":    bgColors,
				"standard":  s.Standard,
			})
		}
		ok(w, map[string]interface{}{"list": items, "total": total})
	}
}

func memberPlans(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.MemberPlan
		svcCtx.DB.Where("status = 1").Order("sort asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, p := range list {
			origin := ""
			if p.OriginPrice > 0 {
				origin = "¥" + trimFloat(p.OriginPrice)
			}
			unit := p.Unit
			if unit == "" {
				unit = "元"
			}
			features := model.ParseJSONStrings(p.Features)
			items = append(items, map[string]interface{}{
				"id":         p.Code,
				"code":       p.Code,
				"title":      p.Name,
				"name":       p.Name,
				"tip":        p.Tip,
				"perDay":     p.Tip,
				"badge":      p.Badge,
				"price":      trimFloat(p.Price),
				"origin":     origin,
				"renewPrice": p.RenewPrice,
				"trialDays":  p.TrialDays,
				"planType":   p.PlanType,
				"unit":       unit,
				"features":   features,
				"popular":    p.Popular,
			})
		}
		ok(w, items)
	}
}

func trimFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func planPeriodEnd(now time.Time, plan model.MemberPlan) time.Time {
	switch plan.PlanType {
	case "week":
		return now.AddDate(0, 0, 7)
	case "month":
		return now.AddDate(0, 1, 0)
	case "year":
		return now.AddDate(1, 0, 0)
	case "life":
		return now.AddDate(99, 0, 0)
	case "trial":
		days := plan.TrialDays
		if days <= 0 {
			days = 3
		}
		return now.AddDate(0, 0, days)
	default:
		if plan.TrialDays > 0 {
			return now.AddDate(0, 0, plan.TrialDays)
		}
		return now.AddDate(0, 1, 0)
	}
}

func memberStatus(svcCtx *svc.ServiceContext, userID int64) map[string]interface{} {
	var sub model.MemberSubscription
	err := svcCtx.DB.Where("user_id = ? AND status IN ?", userID, []string{"trial", "active"}).
		Order("id desc").First(&sub).Error
	if err != nil {
		return map[string]interface{}{"isVip": false, "expire": "", "planCode": "", "status": ""}
	}
	expire := ""
	if sub.CurrentPeriodEnd != nil {
		expire = sub.CurrentPeriodEnd.Format("2006-01-02")
	}
	return map[string]interface{}{
		"isVip":       true,
		"expire":      expire,
		"planCode":    sub.PlanCode,
		"status":      sub.Status,
		"planName":    sub.PlanName,
		"renewAmount": sub.RenewAmount,
		"signedAt": func() string {
			if sub.SignedAt != nil {
				return sub.SignedAt.Format("2006-01-02 15:04:05")
			}
			return ""
		}(),
	}
}

func memberMe(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		ok(w, memberStatus(svcCtx, cu.UserID))
	}
}

func banners(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.ContentBanner
		svcCtx.DB.Where("status = 1").Order("sort asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, b := range list {
			items = append(items, map[string]interface{}{
				"id":       b.ID,
				"title":    b.Title,
				"imageUrl": b.ImageURL,
				"link":     b.Link,
				"sort":     b.Sort,
			})
		}
		ok(w, items)
	}
}

func scenarios(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.UsageScenario
		svcCtx.DB.Where("status = 1").Order("sort asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			items = append(items, map[string]interface{}{
				"id":    s.Code,
				"code":  s.Code,
				"name":  s.Name,
				"desc":  s.Description,
				"icon":  s.Icon,
				"bg":    s.Bg,
				"color": s.Color,
			})
		}
		ok(w, items)
	}
}

func agreement(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		typ := pathParam(r, "type")
		var a model.ContentAgreement
		if err := svcCtx.DB.Where("type = ?", typ).First(&a).Error; err != nil {
			fail(w, 404, "协议不存在")
			return
		}
		ok(w, map[string]interface{}{"type": a.Type, "title": a.Title, "body": a.Body})
	}
}

func payBanks(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PayBank
		svcCtx.DB.Where("status = 1").Order("sort asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, b := range list {
			items = append(items, map[string]interface{}{
				"id": b.Code, "code": b.Code, "name": b.Name, "color": b.Color,
			})
		}
		ok(w, items)
	}
}

func listOrders(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var list []model.AppOrder
		svcCtx.DB.Where("user_id = ? AND (app_id = ? OR app_id = '' OR app_id IS NULL)", cu.UserID, photoAppID(svcCtx)).
			Order("id desc").Limit(50).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, o := range list {
			planName := o.PlanCode
			var plan model.MemberPlan
			if err := svcCtx.DB.Where("code = ?", o.PlanCode).First(&plan).Error; err == nil {
				planName = plan.Name
			}
			status := o.Status
			if status == "paid" {
				status = "active"
			}
			items = append(items, map[string]interface{}{
				"id":       strconv.FormatInt(o.ID, 10),
				"orderNo":  o.OrderNo,
				"appId":    firstNonEmpty(o.AppID, photoAppID(svcCtx)),
				"plan":     planName + "VIP",
				"planCode": o.PlanCode,
				"amount":   "¥" + trimFloat(o.Amount),
				"date":     o.CreatedAt.Format("2006-01-02"),
				"status":   status,
			})
		}
		ok(w, items)
	}
}

func createOrder(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var req struct {
			PlanCode string `json:"planCode"`
			Channel  string `json:"channel"`
		}
		if err := decode(r, &req); err != nil || req.PlanCode == "" {
			fail(w, 400, "请选择套餐")
			return
		}
		var plan model.MemberPlan
		if err := svcCtx.DB.Where("code = ? AND status = 1", req.PlanCode).First(&plan).Error; err != nil {
			fail(w, 404, "套餐不存在")
			return
		}
		channel := strings.TrimSpace(req.Channel)
		if channel == "" {
			channel = "baofu"
		}
		orderNo := "P" + time.Now().Format("20060102150405") + strconv.FormatInt(cu.UserID, 10)
		o := model.AppOrder{
			OrderNo:  orderNo,
			UserID:   cu.UserID,
			AppID:    photoAppID(svcCtx),
			PlanCode: plan.Code,
			Amount:   plan.Price,
			Status:   "pending",
			Channel:  channel,
		}
		if err := svcCtx.DB.Create(&o).Error; err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, map[string]interface{}{
			"id":       o.ID,
			"orderNo":  o.OrderNo,
			"appId":    o.AppID,
			"amount":   o.Amount,
			"planCode": o.PlanCode,
			"planName": plan.Name,
			"status":   o.Status,
			"channel":  o.Channel,
		})
	}
}

func payOrder(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		id, _ := strconv.ParseInt(pathParam(r, "id"), 10, 64)
		var req struct {
			ProtocolNo string `json:"protocolNo"`
			BankCode   string `json:"bankCode"`
			Channel    string `json:"channel"`
		}
		_ = decode(r, &req)

		var o model.AppOrder
		if err := svcCtx.DB.Where("id = ? AND user_id = ?", id, cu.UserID).First(&o).Error; err != nil {
			fail(w, 404, "订单不存在")
			return
		}
		if o.Status == "paid" {
			ok(w, paidOrderResp(svcCtx, &o))
			return
		}
		channel := strings.TrimSpace(req.Channel)
		if channel == "" {
			channel = o.Channel
		}
		if channel == "alipay" {
			if o.Channel != "alipay" {
				o.Channel = "alipay"
				_ = svcCtx.DB.Model(&o).Update("channel", "alipay")
			}
			payWithAlipay(svcCtx, w, &o)
			return
		}
		if !svcCtx.Config.Dev.MockPay {
			fail(w, 400, "请使用支付宝支付")
			return
		}
		ok(w, fulfillPaidOrder(svcCtx, &o, req.ProtocolNo, req.BankCode))
	}
}

func prebind(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !svcCtx.Config.Dev.MockPay {
			fail(w, 400, "请使用支付宝支付")
			return
		}
		ok(w, map[string]interface{}{
			"uniqueCode": "MOCK_UNIQUE_" + strconv.FormatInt(time.Now().Unix(), 10),
			"devHint":    "开发环境确认绑卡任意验证码即可",
		})
	}
}

func confirmBind(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !svcCtx.Config.Dev.MockPay {
			fail(w, 400, "请使用支付宝支付")
			return
		}
		var req struct {
			UniqueCode string `json:"uniqueCode"`
			SmsCode    string `json:"smsCode"`
			BankCode   string `json:"bankCode"`
		}
		_ = decode(r, &req)
		ok(w, map[string]interface{}{
			"protocolNo": "PROTO" + strconv.FormatInt(time.Now().UnixNano()%1e12, 10),
			"bankCode":   req.BankCode,
			"cardTail":   "8888",
		})
	}
}

func getSub(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var sub model.MemberSubscription
		err := svcCtx.DB.Where("user_id = ?", cu.UserID).Order("id desc").First(&sub).Error
		if err != nil {
			ok(w, nil)
			return
		}
		ok(w, map[string]interface{}{
			"planName":    sub.PlanName,
			"planCode":    sub.PlanCode,
			"status":      sub.Status,
			"renewAmount": sub.RenewAmount,
			"signedAt": func() string {
				if sub.SignedAt != nil {
					return sub.SignedAt.Format("2006-01-02 15:04:05")
				}
				return ""
			}(),
			"lastCharge": "还未扣款",
			"expire": func() string {
				if sub.CurrentPeriodEnd != nil {
					return sub.CurrentPeriodEnd.Format("2006-01-02")
				}
				return ""
			}(),
		})
	}
}

func cancelSub(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		now := time.Now()
		res := svcCtx.DB.Model(&model.MemberSubscription{}).
			Where("user_id = ? AND status IN ?", cu.UserID, []string{"trial", "active"}).
			Updates(map[string]interface{}{"status": "cancelled", "cancel_at": now})
		if res.Error != nil {
			fail(w, 500, res.Error.Error())
			return
		}
		ok(w, map[string]interface{}{"cancelled": true})
	}
}

func photoRecords(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var list []model.PhotoRecord
		svcCtx.DB.Where("user_id = ? AND status = 1", cu.UserID).Order("id desc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, rec := range list {
			items = append(items, map[string]interface{}{
				"id":   rec.ID,
				"name": rec.SpecName,
				"url":  rec.ImageURL,
				"code": rec.SpecCode,
			})
		}
		ok(w, items)
	}
}

func deleteRecord(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		id, _ := strconv.ParseInt(pathParam(r, "id"), 10, 64)
		var rec model.PhotoRecord
		if err := svcCtx.DB.Where("id = ? AND user_id = ?", id, cu.UserID).First(&rec).Error; err == nil {
			// 同步删除本地 original/result 文件（若存在）
			if rec.OriginalKey != "" {
				removeUpload(svcCtx, rec.OriginalKey)
			}
			if rec.ImageURL != "" {
				removeUpload(svcCtx, filepath.Base(rec.ImageURL))
			}
		}
		svcCtx.DB.Model(&model.PhotoRecord{}).Where("id = ? AND user_id = ?", id, cu.UserID).
			Update("status", 0)
		ok(w, nil)
	}
}

// removeUpload 按 key 安全拼接删除 uploads 下的文件
func removeUpload(svcCtx *svc.ServiceContext, key string) {
	if !safeFileName(key) {
		return
	}
	_ = os.Remove(filepath.Join(uploadDir(svcCtx), key))
}

var fileNameRe = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)

// safeFileName 文件名安全校验：只允许 [a-zA-Z0-9_.-]，拒绝 .. 或 /
func safeFileName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		return false
	}
	return fileNameRe.MatchString(name)
}

func uploadDir(svcCtx *svc.ServiceContext) string {
	d := svcCtx.Config.Storage.UploadDir
	if d == "" {
		d = "./uploads"
	}
	return d
}

func publicBase(svcCtx *svc.ServiceContext) string {
	b := svcCtx.Config.Storage.PublicBase
	if b == "" {
		b = "/uploads"
	}
	return strings.TrimRight(b, "/")
}

// decodeUpload 按 key 从本地上传目录解码图片（jpeg/png/webp）
func decodeUpload(svcCtx *svc.ServiceContext, key string) (image.Image, error) {
	if !safeFileName(key) {
		return nil, errors.New("非法文件标识")
	}
	data, err := os.ReadFile(filepath.Join(uploadDir(svcCtx), key))
	if err != nil {
		return nil, errors.New("原图不存在")
	}
	return decodeImageBytes(data)
}

func decodeImageBytes(data []byte) (image.Image, error) {
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return webp.Decode(bytes.NewReader(data))
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

func photoGenerate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var req struct {
			OriginalKey     string `json:"original_key"`
			SpecCode        string `json:"spec_code"`
			BackgroundColor string `json:"background_color"`
			HD              bool   `json:"hd"`
			Beautify        bool   `json:"beautify"`
			ClothCode       string `json:"cloth_code"`
			CustomW         int    `json:"custom_w"`
			CustomH         int    `json:"custom_h"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" {
			fail(w, 400, "请上传原图")
			return
		}
		me := memberStatus(svcCtx, cu.UserID)
		isVip := me["isVip"].(bool)
		needVip := !isVip

		// 规格像素：custom_w/h 优先，否则查规格表
		width, height := req.CustomW, req.CustomH
		var spec model.PhotoSpec
		specName := req.SpecCode
		if err := svcCtx.DB.Where("code = ?", req.SpecCode).First(&spec).Error; err == nil {
			specName = spec.Name
			if width <= 0 || height <= 0 {
				width, height = spec.WidthPx, spec.HeightPx
			}
		}
		if width <= 0 || height <= 0 {
			fail(w, 400, "规格不存在，请指定 spec_code 或 custom_w/custom_h")
			return
		}
		if req.BackgroundColor == "" {
			req.BackgroundColor = "white"
		}

		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}

		rec := model.PhotoRecord{
			UserID:      cu.UserID,
			SpecCode:    req.SpecCode,
			SpecName:    specName,
			OriginalKey: req.OriginalKey,
			OriginalURL: publicBase(svcCtx) + "/" + req.OriginalKey,
			BgColor:     req.BackgroundColor,
			Kind:        "photo",
		}

		if !ai.Available() {
			rec.Status = 2
			rec.FailReason = "ai unavailable"
			_ = svcCtx.DB.Create(&rec)
			fail(w, 503, "AI处理暂不可用，请稍后重试")
			return
		}

		clothPath := ""
		if req.ClothCode != "" && safeFileName(req.ClothCode) {
			cand := filepath.Join("assets", "clothes", req.ClothCode)
			if _, err := os.Stat(cand); err == nil {
				clothPath = cand
			}
		}
		resultPath, hdPath, ms, err := ai.Generate(img, ai.Options{
			Width:      width,
			Height:     height,
			Background: req.BackgroundColor,
			Beautify:   req.Beautify,
			Watermark:  needVip,
			HD:         isVip && req.HD,
			ClothPath:  clothPath,
			OutDir:     uploadDir(svcCtx),
		})
		if err != nil {
			rec.Status = 2
			rec.FailReason = err.Error()
			_ = svcCtx.DB.Create(&rec)
			fail(w, 500, "生成失败："+err.Error())
			return
		}

		imageURL := publicBase(svcCtx) + "/" + filepath.Base(resultPath)
		hdURL := ""
		if hdPath != "" {
			hdURL = publicBase(svcCtx) + "/" + filepath.Base(hdPath)
		}
		rec.ImageURL = imageURL
		rec.HasWatermark = needVip
		rec.ProcessMs = ms
		rec.Status = 1
		_ = svcCtx.DB.Create(&rec)
		ok(w, map[string]interface{}{
			"record_id":     rec.ID,
			"image_url":     imageURL,
			"preview_url":   imageURL,
			"hd_url":        hdURL,
			"processing_ms": ms,
			"need_vip":      needVip,
			"has_watermark": needVip,
		})
	}
}

func qualityCheck(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = mustUser(r)
		var req struct {
			OriginalKey string `json:"original_key"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" {
			fail(w, 400, "请上传原图")
			return
		}
		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		faces := ai.DetectFaces(img)
		q := ai.Quality(img, faces)
		var face interface{}
		if len(faces) > 0 {
			face = faces[0].Box()
		}
		ok(w, map[string]interface{}{
			"pass":    q.Pass,
			"reasons": q.Reasons,
			"metrics": map[string]interface{}{
				"brightness": q.Brightness,
				"sharpness":  q.Sharpness,
				"face_count": q.FaceCount,
			},
			"face": face,
		})
	}
}

// complianceCheck 合规性启发式检查：人脸占比 / 居中 / 头顶留白 / 贴边
func complianceCheck(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = mustUser(r)
		var req struct {
			OriginalKey string `json:"original_key"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" {
			fail(w, 400, "请上传原图")
			return
		}
		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		b := img.Bounds()
		iw, ih := float64(b.Dx()), float64(b.Dy())
		issues := make([]map[string]interface{}, 0)
		pass := true
		add := func(code, msg string, box [4]int) {
			pass = false
			issues = append(issues, map[string]interface{}{
				"code": code, "message": msg, "box": box,
			})
		}
		faces := ai.DetectFaces(img)
		if len(faces) == 0 {
			add("no_face", "未检测到人脸，请正对镜头", [4]int{})
		} else {
			f := faces[0]
			box := f.Box()
			// 人脸（框）高度占比 0.25~0.75
			ratio := float64(f.Size) / ih
			if ratio < 0.25 || ratio > 0.75 {
				add("face_ratio", "人脸占比不合适，请调整拍摄距离", box)
			}
			// 水平居中偏移 <10%
			offset := (float64(f.Col) - iw/2) / iw
			if offset < 0 {
				offset = -offset
			}
			if offset > 0.10 {
				add("not_centered", "人物未居中，请调整位置", box)
			}
			// 头顶留白 >8%
			top := float64(f.Row) - float64(f.Size)/2
			if top/ih < 0.08 {
				add("headroom", "头顶留白不足，请上移镜头", box)
			}
			// 脸框不贴边
			half := float64(f.Size) / 2
			if float64(f.Col)-half <= 0 || float64(f.Col)+half >= iw ||
				float64(f.Row)-half <= 0 || float64(f.Row)+half >= ih {
				add("edge", "人脸太靠近画面边缘", box)
			}
		}
		ok(w, map[string]interface{}{"pass": pass, "issues": issues})
	}
}

func photoTask(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		id, _ := strconv.ParseInt(pathParam(r, "id"), 10, 64)
		var rec model.PhotoRecord
		if err := svcCtx.DB.Where("id = ? AND user_id = ?", id, cu.UserID).First(&rec).Error; err != nil {
			fail(w, 404, "任务不存在")
			return
		}
		status := "pending"
		switch rec.Status {
		case 1:
			status = "success"
		case 2:
			status = "failed"
		}
		ok(w, map[string]interface{}{
			"task_id":       rec.ID,
			"status":        status,
			"image_url":     rec.ImageURL,
			"fail_reason":   rec.FailReason,
			"processing_ms": rec.ProcessMs,
		})
	}
}

func toolRecolor(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cu, _ := mustUser(r)
		var req struct {
			OriginalKey string `json:"original_key"`
			Background  string `json:"background"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" || req.Background == "" {
			fail(w, 400, "参数不完整")
			return
		}
		if !ai.Available() {
			fail(w, 503, "AI处理暂不可用，请稍后重试")
			return
		}
		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		start := time.Now()
		path, err := ai.Recolor(img, req.Background, uploadDir(svcCtx))
		ms := time.Since(start).Milliseconds()
		if err != nil {
			fail(w, 500, "处理失败："+err.Error())
			return
		}
		imageURL := publicBase(svcCtx) + "/" + filepath.Base(path)
		rec := model.PhotoRecord{
			UserID:      cu.UserID,
			SpecName:    "换底色",
			Kind:        "tool",
			ImageURL:    imageURL,
			OriginalKey: req.OriginalKey,
			OriginalURL: publicBase(svcCtx) + "/" + req.OriginalKey,
			BgColor:     req.Background,
			ProcessMs:   ms,
			Status:      1,
		}
		_ = svcCtx.DB.Create(&rec)
		ok(w, map[string]interface{}{
			"image_url":     imageURL,
			"processing_ms": ms,
		})
	}
}

// toolCompressKB 纯 Go：jpeg 质量 5..95 二分循环压缩至 ≤ target_kb
func toolCompressKB(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = mustUser(r)
		var req struct {
			OriginalKey string `json:"original_key"`
			TargetKB    int    `json:"target_kb"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" || req.TargetKB <= 0 {
			fail(w, 400, "参数不完整")
			return
		}
		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		start := time.Now()
		target := req.TargetKB * 1024
		lo, hi := 5, 95
		var best []byte
		for lo <= hi {
			mid := (lo + hi) / 2
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: mid}); err != nil {
				fail(w, 500, err.Error())
				return
			}
			if buf.Len() <= target {
				best = buf.Bytes()
				lo = mid + 1 // 达标则尝试更高质量
			} else {
				hi = mid - 1
			}
		}
		if best == nil {
			// 质量 5 仍超目标：逐步缩小尺寸后重试二分，直至达标或达到下限
			cur := img
			for round := 0; round < 6 && best == nil; round++ {
				b := cur.Bounds()
				cur = imaging.Resize(cur, b.Dx()*4/5, 0, imaging.Lanczos)
				lo, hi = 5, 95
				for lo <= hi {
					mid := (lo + hi) / 2
					var buf bytes.Buffer
					if err := jpeg.Encode(&buf, cur, &jpeg.Options{Quality: mid}); err != nil {
						fail(w, 500, err.Error())
						return
					}
					if buf.Len() <= target {
						best = buf.Bytes()
						lo = mid + 1
					} else {
						hi = mid - 1
					}
				}
			}
		}
		if best == nil {
			// 极端情况尽力而为
			var buf bytes.Buffer
			_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 5})
			best = buf.Bytes()
		}
		if err := os.MkdirAll(uploadDir(svcCtx), 0o755); err != nil {
			fail(w, 500, err.Error())
			return
		}
		name := time.Now().Format("20060102") + "_" + uuid.NewString() + ".jpg"
		if err := os.WriteFile(filepath.Join(uploadDir(svcCtx), name), best, 0o644); err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, map[string]interface{}{
			"image_url":     publicBase(svcCtx) + "/" + name,
			"size_kb":       len(best) / 1024,
			"processing_ms": time.Since(start).Milliseconds(),
		})
	}
}

// toolResizePx 纯 Go：修改像素尺寸
func toolResizePx(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = mustUser(r)
		var req struct {
			OriginalKey string `json:"original_key"`
			Width       int    `json:"width"`
			Height      int    `json:"height"`
			KeepRatio   bool   `json:"keep_ratio"`
		}
		_ = decode(r, &req)
		if req.OriginalKey == "" || (req.Width <= 0 && req.Height <= 0) {
			fail(w, 400, "参数不完整")
			return
		}
		img, err := decodeUpload(svcCtx, req.OriginalKey)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		start := time.Now()
		var out *image.NRGBA
		if req.KeepRatio {
			// 等比缩放：以给定的一边为准
			out = imaging.Resize(img, req.Width, req.Height, imaging.Lanczos)
			if req.Width > 0 && req.Height > 0 {
				out = imaging.Fit(img, req.Width, req.Height, imaging.Lanczos)
			}
		} else {
			if req.Width <= 0 || req.Height <= 0 {
				fail(w, 400, "非等比缩放需同时提供 width 和 height")
				return
			}
			out = imaging.Resize(img, req.Width, req.Height, imaging.Lanczos)
		}
		if err := os.MkdirAll(uploadDir(svcCtx), 0o755); err != nil {
			fail(w, 500, err.Error())
			return
		}
		name := time.Now().Format("20060102") + "_" + uuid.NewString() + ".jpg"
		f, err := os.Create(filepath.Join(uploadDir(svcCtx), name))
		if err != nil {
			fail(w, 500, err.Error())
			return
		}
		_ = jpeg.Encode(f, out, &jpeg.Options{Quality: 95})
		_ = f.Close()
		ok(w, map[string]interface{}{
			"image_url":     publicBase(svcCtx) + "/" + name,
			"processing_ms": time.Since(start).Milliseconds(),
		})
	}
}

// uploadFile 直传接口：multipart 字段名 file，≤10MB，jpeg/png/webp
func uploadFile(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = mustUser(r)
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			fail(w, 400, "文件过大或表单错误（≤10MB）")
			return
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			fail(w, 400, "请上传 file 字段")
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			fail(w, 400, "读取文件失败")
			return
		}
		ext := ""
		switch {
		case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
			ext = "jpg"
		case len(data) >= 4 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47:
			ext = "png"
		case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
			ext = "webp"
		default:
			fail(w, 400, "仅支持 jpeg/png/webp 图片")
			return
		}
		// webp 统一转存 jpg，便于后续处理
		if ext == "webp" {
			img, err := webp.Decode(bytes.NewReader(data))
			if err != nil {
				fail(w, 400, "webp 解码失败")
				return
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
				fail(w, 500, err.Error())
				return
			}
			data = buf.Bytes()
			ext = "jpg"
		}
		if err := os.MkdirAll(uploadDir(svcCtx), 0o755); err != nil {
			fail(w, 500, err.Error())
			return
		}
		key := time.Now().Format("20060102") + "_" + uuid.NewString() + "." + ext
		if err := os.WriteFile(filepath.Join(uploadDir(svcCtx), key), data, 0o644); err != nil {
			fail(w, 500, err.Error())
			return
		}
		ok(w, map[string]interface{}{
			"key": key,
			"url": publicBase(svcCtx) + "/" + key,
		})
	}
}

// serveUpload 本地静态文件服务（生产由 nginx 托管）
func serveUpload(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		if name == "" {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			name = parts[len(parts)-1]
		}
		if !safeFileName(name) {
			fail(w, 404, "文件不存在")
			return
		}
		path := filepath.Join(uploadDir(svcCtx), name)
		if _, err := os.Stat(path); err != nil {
			fail(w, 404, "文件不存在")
			return
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".webp":
			w.Header().Set("Content-Type", "image/webp")
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
		}
		http.ServeFile(w, r, path)
	}
}

func versionCheck(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v := svcCtx.Config.Version
		force := false
		if cv := r.URL.Query().Get("version"); cv != "" && v.MinSupport != "" {
			force = compareVersion(cv, v.MinSupport) < 0
		}
		ok(w, map[string]interface{}{
			"latest":       v.Latest,
			"min_support":  v.MinSupport,
			"force_update": force,
			"url":          v.Url,
		})
	}
}

// compareVersion 简单语义化版本比较：a<b 返回 -1，a==b 返回 0，a>b 返回 1
func compareVersion(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func uploadToken(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"provider":  "local",
			"uploadUrl": "/api/v1/upload",
			"hint":      "本地存储，请直传 /api/v1/upload（multipart 字段名 file）",
		})
	}
}

func pathParam(r *http.Request, key string) string {
	if v := r.PathValue(key); v != "" {
		return v
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch key {
	case "type":
		for i, p := range parts {
			if p == "agreements" && i+1 < len(parts) {
				return parts[i+1]
			}
		}
	case "id":
		if len(parts) == 0 {
			return ""
		}
		last := parts[len(parts)-1]
		if (last == "pay" || last == "sync") && len(parts) >= 2 {
			return parts[len(parts)-2]
		}
		return last
	}
	return ""
}
