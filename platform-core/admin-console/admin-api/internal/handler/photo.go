package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

func registerPhotoRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/photo/dashboard", Handler: wrap("photo:user:list", photoDashboard(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/categories", Handler: wrap("photo:spec:list", photoCategoryList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/categories", Handler: wrap("photo:spec:write", photoCategorySave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/categories/:id", Handler: wrap("photo:spec:write", photoCategorySave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/categories/:id", Handler: wrap("photo:spec:write", photoCategoryDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/specs", Handler: wrap("photo:spec:list", photoSpecList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/specs", Handler: wrap("photo:spec:write", photoSpecSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/specs/:id", Handler: wrap("photo:spec:write", photoSpecSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/specs/:id", Handler: wrap("photo:spec:write", photoSpecDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/plans", Handler: wrap("photo:plan:write", photoPlanList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/plans", Handler: wrap("photo:plan:write", photoPlanSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/plans/:id", Handler: wrap("photo:plan:write", photoPlanSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/plans/:id", Handler: wrap("photo:plan:write", photoPlanDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/users", Handler: wrap("photo:user:list", photoUserList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/users/:id/status", Handler: wrap("photo:user:list", photoUserStatus(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/orders", Handler: wrap("photo:order:list", photoOrderList(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/photo/subscriptions", Handler: wrap("photo:sub:list", photoSubList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/subscriptions/:id/cancel", Handler: wrap("photo:sub:list", photoSubCancel(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/tasks", Handler: wrap("photo:task:list", photoTaskList(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/banners", Handler: wrap("photo:content:write", photoBannerList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/banners", Handler: wrap("photo:content:write", photoBannerSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/banners/:id", Handler: wrap("photo:content:write", photoBannerSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/banners/:id", Handler: wrap("photo:content:write", photoBannerDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/agreements", Handler: wrap("photo:content:write", photoAgreementList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/agreements", Handler: wrap("photo:content:write", photoAgreementSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/agreements/:id", Handler: wrap("photo:content:write", photoAgreementSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/agreements/:id", Handler: wrap("photo:content:write", photoAgreementDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/cloths", Handler: wrap("photo:cloth:write", photoClothList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/cloths", Handler: wrap("photo:cloth:write", photoClothSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/cloths/:id", Handler: wrap("photo:cloth:write", photoClothSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/cloths/:id", Handler: wrap("photo:cloth:write", photoClothDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/reviews", Handler: wrap("photo:content:write", photoReviewList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/reviews", Handler: wrap("photo:content:write", photoReviewSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/reviews/:id", Handler: wrap("photo:content:write", photoReviewSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/reviews/:id", Handler: wrap("photo:content:write", photoReviewDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/photo/inbox", Handler: wrap("photo:content:write", photoInboxList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/photo/inbox", Handler: wrap("photo:content:write", photoInboxSave(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/photo/inbox/:id", Handler: wrap("photo:content:write", photoInboxSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/photo/inbox/:id", Handler: wrap("photo:content:write", photoInboxDelete(svcCtx))},
	})
}

func pdb(svcCtx *svc.ServiceContext) *gorm.DB {
	if svcCtx.PhotoDB != nil {
		return svcCtx.PhotoDB
	}
	return svcCtx.DB
}

func photoPathID(r *http.Request) int64 {
	idStr := r.PathValue("id")
	if idStr == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) > 0 {
			idStr = parts[len(parts)-1]
			if (idStr == "status" || idStr == "cancel") && len(parts) >= 2 {
				idStr = parts[len(parts)-2]
			}
		}
	}
	id, _ := strconv.ParseInt(idStr, 10, 64)
	return id
}

func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func maskMobile(m string) string {
	if len(m) < 7 {
		return m
	}
	return m[:3] + "****" + m[len(m)-4:]
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func fmtTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func fmtDatePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// ---------- dashboard ----------

func photoDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db := pdb(svcCtx)
		var userN, vipN, orderPaidN, taskN, taskFailN int64
		var revenue float64
		today := time.Now().Format("2006-01-02")

		db.Model(&model.PhotoAppUser{}).Count(&userN)
		db.Model(&model.PhotoMemberSubscription{}).Where("status IN ?", []string{"trial", "active"}).
			Distinct("user_id").Count(&vipN)
		db.Model(&model.PhotoAppOrder{}).Where("status = ?", "paid").
			Where("paid_at::date = ? OR (paid_at IS NULL AND created_at::date = ?)", today, today).Count(&orderPaidN)
		db.Model(&model.PhotoAppOrder{}).Select("COALESCE(SUM(amount),0)").
			Where("status = ?", "paid").
			Where("paid_at::date = ? OR (paid_at IS NULL AND created_at::date = ?)", today, today).Scan(&revenue)
		db.Model(&model.PhotoRecordRow{}).Where("created_at::date = ?", today).Count(&taskN)
		db.Model(&model.PhotoRecordRow{}).Where("status = 0").Count(&taskFailN)

		writeResponse(w, map[string]interface{}{
			"userCount":    userN,
			"vipCount":     vipN,
			"todayOrders":  orderPaidN,
			"todayRevenue": revenue,
			"todayTasks":   taskN,
			"failedTasks":  taskFailN,
		}, nil)
	}
}

// ---------- categories ----------

func photoCategoryList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoSpecCategory
		pdb(svcCtx).Order("sort asc, id asc").Find(&list)
		writeResponse(w, list, nil)
	}
}

func photoCategorySave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			Code   string `json:"code"`
			Icon   string `json:"icon"`
			Sort   int    `json:"sort"`
			Status int    `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		if req.Name == "" || req.Code == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "请填写名称和编码"))
			return
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			if err := db.Model(&model.PhotoSpecCategory{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"name": req.Name, "code": req.Code, "icon": req.Icon, "sort": req.Sort, "status": req.Status,
			}).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		row := model.PhotoSpecCategory{Name: req.Name, Code: req.Code, Icon: req.Icon, Sort: req.Sort, Status: req.Status}
		if err := db.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, map[string]interface{}{"id": row.ID}, nil)
	}
}

func photoCategoryDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		if err := pdb(svcCtx).Delete(&model.PhotoSpecCategory{}, id).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

// ---------- specs ----------

func photoSpecList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := pdb(svcCtx).Model(&model.PhotoSpecRow{})
		if catID := q.Get("categoryId"); catID != "" {
			var cat model.PhotoSpecCategory
			if err := pdb(svcCtx).First(&cat, catID).Error; err == nil {
				db = db.Where("category = ?", cat.Code)
			}
		}
		if code := q.Get("category"); code != "" {
			db = db.Where("category = ?", code)
		}
		if kw := q.Get("keyword"); kw != "" {
			db = db.Where("name ILIKE ? OR code ILIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.PhotoSpecRow
		db.Order("sort asc, id asc").Find(&list)

		var cats []model.PhotoSpecCategory
		pdb(svcCtx).Find(&cats)
		catByCode := map[string]model.PhotoSpecCategory{}
		for _, c := range cats {
			catByCode[c.Code] = c
		}

		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			catID := int64(0)
			if c, ok := catByCode[s.Category]; ok {
				catID = c.ID
			}
			isHot := 0
			if s.Hot {
				isHot = 1
			}
			bg := s.BgColor
			if bg == "" {
				bg = "white"
			}
			items = append(items, map[string]interface{}{
				"id": s.ID, "name": s.Name, "code": s.Code,
				"categoryId": catID, "category": s.Category,
				"pixelW": s.WidthPx, "pixelH": s.HeightPx,
				"printW": s.PrintWMm, "printH": s.PrintHMm,
				"defaultBg": bg, "dpi": 300, "isHot": isHot,
				"sort": s.Sort, "status": s.Status, "standard": s.Standard,
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoSpecSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Code       string `json:"code"`
			CategoryID int64  `json:"categoryId"`
			Category   string `json:"category"`
			PixelW     int    `json:"pixelW"`
			PixelH     int    `json:"pixelH"`
			PrintW     int    `json:"printW"`
			PrintH     int    `json:"printH"`
			DefaultBg  string `json:"defaultBg"`
			IsHot      int    `json:"isHot"`
			Sort       int    `json:"sort"`
			Status     int    `json:"status"`
			Standard   string `json:"standard"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		if req.Name == "" || req.Code == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "请填写名称和编码"))
			return
		}
		catCode := req.Category
		if req.CategoryID > 0 {
			var cat model.PhotoSpecCategory
			if err := pdb(svcCtx).First(&cat, req.CategoryID).Error; err == nil {
				catCode = cat.Code
			}
		}
		if catCode == "" {
			catCode = "common"
		}
		if req.DefaultBg == "" {
			req.DefaultBg = "white"
		}
		if req.Standard == "" {
			req.Standard = "国标"
		}
		row := model.PhotoSpecRow{
			Code: req.Code, Name: req.Name, Category: catCode,
			WidthPx: req.PixelW, HeightPx: req.PixelH,
			PrintWMm: req.PrintW, PrintHMm: req.PrintH,
			BgColor: req.DefaultBg, Hot: req.IsHot == 1,
			Sort: req.Sort, Status: req.Status, Standard: req.Standard,
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			row.ID = req.ID
			if err := db.Model(&model.PhotoSpecRow{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"code": row.Code, "name": row.Name, "category": row.Category,
				"width_px": row.WidthPx, "height_px": row.HeightPx,
				"print_w_mm": row.PrintWMm, "print_h_mm": row.PrintHMm,
				"bg_color": row.BgColor, "hot": row.Hot,
				"sort": row.Sort, "status": row.Status, "standard": row.Standard,
			}).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		if err := db.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, map[string]interface{}{"id": row.ID}, nil)
	}
}

func photoSpecDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pdb(svcCtx).Delete(&model.PhotoSpecRow{}, photoPathID(r)).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

// ---------- plans ----------

func mapPlanTypeOut(t string) string {
	if t == "life" {
		return "lifetime"
	}
	return t
}
func mapPlanTypeIn(t string) string {
	if t == "lifetime" {
		return "life"
	}
	return t
}

func photoPlanList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoMemberPlan
		pdb(svcCtx).Order("sort asc, id asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, p := range list {
			items = append(items, map[string]interface{}{
				"id": p.ID, "code": p.Code, "name": p.Name, "type": mapPlanTypeOut(p.PlanType),
				"price": p.Price, "originPrice": p.OriginPrice, "trialDays": p.TrialDays,
				"renewPrice": p.RenewPrice, "badge": p.Badge, "tip": p.Tip, "unit": p.Unit,
				"popular": p.Popular, "sort": p.Sort, "status": p.Status,
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoPlanSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID          int64   `json:"id"`
			Code        string  `json:"code"`
			Name        string  `json:"name"`
			Type        string  `json:"type"`
			Price       float64 `json:"price"`
			OriginPrice float64 `json:"originPrice"`
			TrialDays   int     `json:"trialDays"`
			RenewPrice  float64 `json:"renewPrice"`
			Badge       string  `json:"badge"`
			Tip         string  `json:"tip"`
			Unit        string  `json:"unit"`
			Popular     bool    `json:"popular"`
			Sort        int     `json:"sort"`
			Status      int     `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		if req.Name == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "请填写名称"))
			return
		}
		planType := mapPlanTypeIn(req.Type)
		if req.Code == "" {
			req.Code = planType
		}
		if req.Unit == "" {
			switch planType {
			case "week":
				req.Unit = "/周"
			case "month":
				req.Unit = "/月"
			case "year":
				req.Unit = "/年"
			default:
				req.Unit = "元"
			}
		}
		db := pdb(svcCtx)
		vals := map[string]interface{}{
			"code": req.Code, "name": req.Name, "plan_type": planType,
			"price": req.Price, "origin_price": req.OriginPrice, "renew_price": req.RenewPrice,
			"trial_days": req.TrialDays, "badge": req.Badge, "tip": req.Tip, "unit": req.Unit,
			"popular": req.Popular || req.Badge == "最受欢迎", "sort": req.Sort, "status": req.Status,
		}
		if req.ID > 0 {
			if err := db.Model(&model.PhotoMemberPlan{}).Where("id = ?", req.ID).Updates(vals).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		row := model.PhotoMemberPlan{
			Code: req.Code, Name: req.Name, PlanType: planType, Tip: req.Tip, Badge: req.Badge,
			Price: req.Price, OriginPrice: req.OriginPrice, RenewPrice: req.RenewPrice,
			TrialDays: req.TrialDays, Unit: req.Unit, Popular: req.Popular, Sort: req.Sort, Status: req.Status,
		}
		if err := db.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, map[string]interface{}{"id": row.ID}, nil)
	}
}

func photoPlanDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pdb(svcCtx).Delete(&model.PhotoMemberPlan{}, photoPathID(r)).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

// ---------- users ----------

func photoUserList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := pdb(svcCtx).Model(&model.PhotoAppUser{})
		if appID := requestAppID(r); appID != "" {
			if appID == "photo-idphoto" {
				db = db.Where("app_id = ? OR app_id = '' OR app_id IS NULL", appID)
			} else {
				db = db.Where("app_id = ?", appID)
			}
		}
		if kw := q.Get("keyword"); kw != "" {
			db = db.Where("CAST(id AS TEXT) LIKE ? OR nickname ILIKE ? OR mobile LIKE ?", "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.PhotoAppUser
		db.Order("id desc").Limit(200).Find(&list)

		items := make([]map[string]interface{}, 0, len(list))
		for _, u := range list {
			vipStatus := "none"
			vipExpire := ""
			var sub model.PhotoMemberSubscription
			if err := pdb(svcCtx).Where("user_id = ?", u.ID).Order("id desc").First(&sub).Error; err == nil {
				vipStatus = sub.Status
				if vipStatus == "" {
					vipStatus = "none"
				}
				vipExpire = fmtDatePtr(sub.CurrentPeriodEnd)
			}
			if vs := q.Get("vipStatus"); vs != "" && vipStatus != vs {
				continue
			}
			var photoCount int64
			pdb(svcCtx).Model(&model.PhotoRecordRow{}).Where("user_id = ? AND status = 1", u.ID).Count(&photoCount)
			items = append(items, map[string]interface{}{
				"id": u.ID, "nickname": u.Nickname, "phone": maskMobile(u.Mobile),
				"mobile": u.Mobile, "vipStatus": vipStatus, "vipExpire": vipExpire,
				"photoCount": photoCount, "status": u.Status, "createdAt": fmtTime(u.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoUserStatus(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Status int `json:"status"`
		}
		_ = decodeJSON(r, &req)
		id := photoPathID(r)
		if err := pdb(svcCtx).Model(&model.PhotoAppUser{}).Where("id = ?", id).Update("status", req.Status).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

// ---------- orders / subs / tasks ----------

func photoOrderList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := pdb(svcCtx).Model(&model.PhotoAppOrder{})
		if appID := requestAppID(r); appID != "" {
			if appID == "photo-idphoto" {
				db = db.Where("app_id = ? OR app_id = '' OR app_id IS NULL", appID)
			} else {
				db = db.Where("app_id = ?", appID)
			}
		}
		if no := q.Get("orderNo"); no != "" {
			db = db.Where("order_no LIKE ?", "%"+no+"%")
		}
		if st := q.Get("status"); st != "" {
			db = db.Where("status = ?", st)
		}
		var list []model.PhotoAppOrder
		db.Order("id desc").Limit(200).Find(&list)
		planNames := map[string]string{}
		var plans []model.PhotoMemberPlan
		pdb(svcCtx).Find(&plans)
		for _, p := range plans {
			planNames[p.Code] = p.Name
		}
		items := make([]map[string]interface{}, 0, len(list))
		for _, o := range list {
			name := planNames[o.PlanCode]
			if name == "" {
				name = o.PlanCode
			}
			items = append(items, map[string]interface{}{
				"id": o.ID, "orderNo": o.OrderNo, "appId": o.AppID, "userId": o.UserID,
				"planName": name, "planCode": o.PlanCode, "amount": o.Amount,
				"channel": o.Channel, "status": o.Status,
				"createdAt": fmtTime(o.CreatedAt), "paidAt": fmtTimePtr(o.PaidAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoSubList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoMemberSubscription
		pdb(svcCtx).Order("id desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			items = append(items, map[string]interface{}{
				"id": s.ID, "userId": s.UserID, "planName": s.PlanName, "planCode": s.PlanCode,
				"status": s.Status, "signedAt": fmtTimePtr(s.SignedAt),
				"expireAt": fmtDatePtr(s.CurrentPeriodEnd), "lastPayAt": "",
				"renewPrice": s.RenewAmount,
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoSubCancel(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		now := time.Now()
		res := pdb(svcCtx).Model(&model.PhotoMemberSubscription{}).Where("id = ?", id).
			Updates(map[string]interface{}{"status": "cancelled", "cancel_at": now})
		if res.Error != nil {
			writeResponse(w, nil, logic.NewLogicError(500, res.Error.Error()))
			return
		}
		if res.RowsAffected == 0 {
			writeResponse(w, nil, logic.NewLogicError(404, "订阅不存在"))
			return
		}
		writeResponse(w, map[string]interface{}{"cancelled": true}, nil)
	}
}

func photoTaskList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoRecordRow
		pdb(svcCtx).Order("id desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, t := range list {
			// photo-api 语义：0=处理中/已删除（软删） 1=成功 2=失败
			st := "success"
			fail := t.FailReason
			switch t.Status {
			case 0:
				st = "pending"
			case 2:
				st = "failed"
				if fail == "" {
					fail = "处理失败"
				}
			}
			items = append(items, map[string]interface{}{
				"id":       "T" + strconv.FormatInt(t.ID, 10),
				"recordId": t.ID, "userId": t.UserID, "specName": t.SpecName,
				"status": st, "processMs": t.ProcessMs, "failReason": fail,
				"imageUrl": t.ImageURL, "createdAt": fmtTime(t.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

// ---------- banners ----------

func photoBannerList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoContentBanner
		pdb(svcCtx).Order("sort asc, id asc").Find(&list)
		writeResponse(w, list, nil)
	}
}

func photoBannerSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.PhotoContentBanner
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			if err := db.Model(&model.PhotoContentBanner{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"title": req.Title, "subtitle": req.Subtitle, "image_url": req.ImageURL,
				"link": req.Link, "sort": req.Sort, "status": req.Status,
			}).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		if err := db.Create(&req).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
	}
}

func photoBannerDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = pdb(svcCtx).Delete(&model.PhotoContentBanner{}, photoPathID(r))
		writeResponse(w, nil, nil)
	}
}

// ---------- agreements ----------

func photoAgreementList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoContentAgreement
		pdb(svcCtx).Order("id asc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, a := range list {
			ver := a.Version
			if ver == "" {
				ver = "1.0"
			}
			items = append(items, map[string]interface{}{
				"id": a.ID, "type": a.Type, "title": a.Title, "version": ver,
				"content": a.Body, "updatedAt": a.UpdatedAt.Format("2006-01-02"),
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoAgreementSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID      int64  `json:"id"`
			Type    string `json:"type"`
			Title   string `json:"title"`
			Version string `json:"version"`
			Content string `json:"content"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			if err := db.Model(&model.PhotoContentAgreement{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"type": req.Type, "title": req.Title, "version": req.Version, "body": req.Content,
			}).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		row := model.PhotoContentAgreement{Type: req.Type, Title: req.Title, Version: req.Version, Body: req.Content}
		if err := db.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, map[string]interface{}{"id": row.ID}, nil)
	}
}

func photoAgreementDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = pdb(svcCtx).Delete(&model.PhotoContentAgreement{}, photoPathID(r))
		writeResponse(w, nil, nil)
	}
}

// ---------- cloth / review / inbox ----------

func photoClothList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoCloth
		pdb(svcCtx).Order("sort asc, id asc").Find(&list)
		writeResponse(w, list, nil)
	}
}

func photoClothSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.PhotoCloth
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			_ = db.Model(&model.PhotoCloth{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"name": req.Name, "code": req.Code, "gender": req.Gender,
				"preview": req.Preview, "sort": req.Sort, "status": req.Status,
			})
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		_ = db.Create(&req)
		writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
	}
}

func photoClothDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = pdb(svcCtx).Delete(&model.PhotoCloth{}, photoPathID(r))
		writeResponse(w, nil, nil)
	}
}

func photoReviewList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoReview
		pdb(svcCtx).Order("sort asc, id desc").Find(&list)
		writeResponse(w, list, nil)
	}
}

func photoReviewSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.PhotoReview
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			_ = db.Model(&model.PhotoReview{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"nickname": req.Nickname, "tag": req.Tag, "stars": req.Stars,
				"content": req.Content, "sort": req.Sort, "status": req.Status,
			})
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		_ = db.Create(&req)
		writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
	}
}

func photoReviewDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = pdb(svcCtx).Delete(&model.PhotoReview{}, photoPathID(r))
		writeResponse(w, nil, nil)
	}
}

func photoInboxList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.PhotoInbox
		pdb(svcCtx).Order("id desc").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, m := range list {
			items = append(items, map[string]interface{}{
				"id": m.ID, "title": m.Title, "content": m.Content,
				"target": m.Target, "createdAt": fmtTime(m.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoInboxSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req model.PhotoInbox
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if id := photoPathID(r); id > 0 {
			req.ID = id
		}
		db := pdb(svcCtx)
		if req.ID > 0 {
			_ = db.Model(&model.PhotoInbox{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"title": req.Title, "content": req.Content, "target": req.Target,
			})
			writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
			return
		}
		if req.Target == "" {
			req.Target = "all"
		}
		_ = db.Create(&req)
		writeResponse(w, map[string]interface{}{"id": req.ID}, nil)
	}
}

func photoInboxDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = pdb(svcCtx).Delete(&model.PhotoInbox{}, photoPathID(r))
		writeResponse(w, nil, nil)
	}
}
