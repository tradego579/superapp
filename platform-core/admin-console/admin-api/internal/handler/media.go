package handler

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	medialogic "github.com/jishijipu/jishijipu-admin/admin-api/internal/logic/media"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

func registerMediaRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/m/:code", Handler: mediaShortRedirect(svcCtx)},
	})
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/media/companies", Handler: wrap("", mediaCompanyList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/media/companies", Handler: wrap("", mediaCompanyCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/media/companies/:id", Handler: wrap("", mediaCompanyUpdate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/media/companies/:id/status", Handler: wrap("", mediaCompanyStatus(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/media/companies/:id", Handler: wrap("", mediaCompanyDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/media/templates", Handler: wrap("", mediaTemplateList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/media/templates", Handler: wrap("", mediaTemplateCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/media/templates/:id", Handler: wrap("", mediaTemplateUpdate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/media/templates/:id/status", Handler: wrap("", mediaTemplateStatus(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/media/templates/:id", Handler: wrap("", mediaTemplateDelete(svcCtx))},

		{Method: http.MethodGet, Path: "/api/v1/media/links", Handler: wrap("", mediaLinkList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/media/links", Handler: wrap("", mediaLinkCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/media/links/:id", Handler: wrap("", mediaLinkUpdate(svcCtx))},
		{Method: http.MethodPatch, Path: "/api/v1/media/links/:id/quick", Handler: wrap("", mediaLinkQuick(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/media/links/:id", Handler: wrap("", mediaLinkDelete(svcCtx))},
	})
}

func mediaPage(r *http.Request) (page, size int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	size, _ = strconv.Atoi(r.URL.Query().Get("pageSize"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	return
}

func mediaCompanyList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.MediaCompany{})
		if st := q.Get("status"); st == "1" || st == "0" {
			db = db.Where("status = ?", st)
		}
		if q.Get("all") == "true" {
			var list []model.MediaCompany
			db.Order("id desc").Find(&list)
			writeResponse(w, map[string]interface{}{"list": list, "total": len(list)}, nil)
			return
		}
		page, size := mediaPage(r)
		var total int64
		db.Count(&total)
		var list []model.MediaCompany
		db.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&list)
		writeResponse(w, map[string]interface{}{"list": list, "total": total, "page": page, "pageSize": size}, nil)
	}
}

func mediaCompanyCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MediaName   string `json:"mediaName"`
			CompanyName string `json:"companyName"`
			Copyright   string `json:"copyright"`
			Address     string `json:"address"`
		}
		if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.MediaName) == "" || strings.TrimSpace(req.CompanyName) == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "媒体名称和开户公司不能为空"))
			return
		}
		var n int64
		svcCtx.DB.Model(&model.MediaCompany{}).Where("media_name = ? AND company_name = ?", req.MediaName, req.CompanyName).Count(&n)
		if n > 0 {
			writeResponse(w, nil, logic.NewLogicError(400, "该媒体公司已存在"))
			return
		}
		row := model.MediaCompany{
			MediaName: strings.TrimSpace(req.MediaName), CompanyName: strings.TrimSpace(req.CompanyName),
			Copyright: strings.TrimSpace(req.Copyright), Address: strings.TrimSpace(req.Address), Status: 1,
		}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, row, nil)
	}
}

func mediaCompanyUpdate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		var req struct {
			MediaName   string `json:"mediaName"`
			CompanyName string `json:"companyName"`
			Copyright   string `json:"copyright"`
			Address     string `json:"address"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if err := svcCtx.DB.Model(&model.MediaCompany{}).Where("id = ?", id).Updates(map[string]interface{}{
			"media_name": strings.TrimSpace(req.MediaName), "company_name": strings.TrimSpace(req.CompanyName),
			"copyright": strings.TrimSpace(req.Copyright), "address": strings.TrimSpace(req.Address),
		}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaCompanyStatus(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaToggleStatus(w, r, svcCtx.DB.Model(&model.MediaCompany{}))
	}
}

func mediaCompanyDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		var n int64
		svcCtx.DB.Model(&model.MediaLink{}).Where("company_id = ?", id).Count(&n)
		if n > 0 {
			writeResponse(w, nil, logic.NewLogicError(400, "仍有投放链接使用该公司，无法删除"))
			return
		}
		if err := svcCtx.DB.Delete(&model.MediaCompany{}, id).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaTemplateList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.MediaTemplate{})
		if st := q.Get("status"); st == "1" || st == "0" {
			db = db.Where("status = ?", st)
		}
		if q.Get("all") == "true" {
			var list []model.MediaTemplate
			db.Order("id desc").Find(&list)
			writeResponse(w, map[string]interface{}{"list": list, "total": len(list)}, nil)
			return
		}
		page, size := mediaPage(r)
		var total int64
		db.Count(&total)
		var list []model.MediaTemplate
		db.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&list)
		writeResponse(w, map[string]interface{}{"list": list, "total": total, "page": page, "pageSize": size}, nil)
	}
}

func mediaTemplateCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			TemplateName string `json:"templateName"`
			TemplateURL  string `json:"templateUrl"`
		}
		if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.TemplateName) == "" || strings.TrimSpace(req.TemplateURL) == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "模版名称和 URL 不能为空"))
			return
		}
		row := model.MediaTemplate{TemplateName: strings.TrimSpace(req.TemplateName), TemplateURL: strings.TrimSpace(req.TemplateURL), Status: 1}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, row, nil)
	}
}

func mediaTemplateUpdate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		var req struct {
			TemplateName string `json:"templateName"`
			TemplateURL  string `json:"templateUrl"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		if err := svcCtx.DB.Model(&model.MediaTemplate{}).Where("id = ?", id).Updates(map[string]interface{}{
			"template_name": strings.TrimSpace(req.TemplateName), "template_url": strings.TrimSpace(req.TemplateURL),
		}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaTemplateStatus(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaToggleStatus(w, r, svcCtx.DB.Model(&model.MediaTemplate{}))
	}
}

func mediaTemplateDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		var n int64
		svcCtx.DB.Model(&model.MediaLink{}).Where("template_id = ?", id).Count(&n)
		if n > 0 {
			writeResponse(w, nil, logic.NewLogicError(400, "仍有投放链接使用该模版，无法删除"))
			return
		}
		if err := svcCtx.DB.Delete(&model.MediaTemplate{}, id).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaLinkList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.MediaLink{}).Preload("Company").Preload("Template")
		if cid, _ := strconv.ParseInt(q.Get("companyId"), 10, 64); cid > 0 {
			db = db.Where("company_id = ?", cid)
		}
		if tid, _ := strconv.ParseInt(q.Get("templateId"), 10, 64); tid > 0 {
			db = db.Where("template_id = ?", tid)
		}
		if appID := strings.TrimSpace(requestAppID(r)); appID != "" {
			db = db.Where("app_id = ? OR app_id = ''", appID)
		}
		page, size := mediaPage(r)
		var total int64
		db.Count(&total)
		var list []model.MediaLink
		db.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&list)

		ids := make([]int64, 0, len(list))
		skipMap := make(map[int64]bool, len(list))
		for _, row := range list {
			ids = append(ids, row.ID)
			skipMap[row.ID] = row.SkipFirstTen
		}
		stats := medialogic.AggregateLinkStats(svcCtx.DB, ids, skipMap)
		out := make([]map[string]interface{}, 0, len(list))
		for _, row := range list {
			st := stats[row.ID]
			out = append(out, map[string]interface{}{
				"id": row.ID, "companyId": row.CompanyID, "templateId": row.TemplateID,
				"appId": row.AppID, "remark": row.Remark, "shortLink": row.ShortLink,
				"price": row.Price, "couponPrice": row.CouponPrice, "deductionRatio": row.DeductionRatio,
				"couponEnabled": row.CouponEnabled, "paymentProvider": row.PaymentProvider,
				"skipFirstTen": row.SkipFirstTen, "status": row.Status,
				"clickCount": row.ClickCount, "lastClickAt": row.LastClickAt,
				"createdAt": row.CreatedAt, "updatedAt": row.UpdatedAt,
				"company": row.Company, "template": row.Template, "stats": st,
			})
		}
		writeResponse(w, map[string]interface{}{"list": out, "total": total, "page": page, "pageSize": size}, nil)
	}
}

func mediaLinkCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeLinkBody(w, r)
		if !ok {
			return
		}
		code, err := uniqueShortLink(svcCtx.DB)
		if err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, "生成短链失败"))
			return
		}
		row := model.MediaLink{
			CompanyID: req.CompanyID, TemplateID: req.TemplateID, AppID: strings.TrimSpace(requestAppID(r)),
			Remark: req.Remark, ShortLink: code, Price: req.Price, CouponPrice: req.CouponPrice,
			DeductionRatio: req.DeductionRatio, CouponEnabled: req.CouponEnabled,
			PaymentProvider: req.PaymentProvider, SkipFirstTen: req.SkipFirstTen, Status: 1,
		}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		_ = svcCtx.DB.Preload("Company").Preload("Template").First(&row, row.ID)
		writeResponse(w, row, nil)
	}
}

func mediaLinkUpdate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		req, ok := decodeLinkBody(w, r)
		if !ok {
			return
		}
		if err := svcCtx.DB.Model(&model.MediaLink{}).Where("id = ?", id).Updates(map[string]interface{}{
			"company_id": req.CompanyID, "template_id": req.TemplateID, "remark": req.Remark,
			"price": req.Price, "coupon_price": req.CouponPrice, "deduction_ratio": req.DeductionRatio,
			"coupon_enabled": req.CouponEnabled, "payment_provider": req.PaymentProvider, "skip_first_ten": req.SkipFirstTen,
		}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaLinkQuick(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathID(r)
		var req struct {
			Field string      `json:"field"`
			Value interface{} `json:"value"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		col := map[string]string{
			"status": "status", "price": "price", "couponPrice": "coupon_price",
			"deductionRatio": "deduction_ratio", "couponEnabled": "coupon_enabled",
			"remark": "remark", "skipFirstTen": "skip_first_ten",
		}[req.Field]
		if col == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "不支持的字段"))
			return
		}
		if err := svcCtx.DB.Model(&model.MediaLink{}).Where("id = ?", id).Update(col, req.Value).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaLinkDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := svcCtx.DB.Delete(&model.MediaLink{}, photoPathID(r)).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func mediaShortRedirect(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := strings.TrimSpace(r.PathValue("code"))
		if code == "" {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) > 0 {
				code = parts[len(parts)-1]
			}
		}
		var link model.MediaLink
		if err := svcCtx.DB.Preload("Template").Where("short_link = ? AND status = 1", code).First(&link).Error; err != nil {
			http.NotFound(w, r)
			return
		}
		now := time.Now()
		_ = svcCtx.DB.Model(&link).Updates(map[string]interface{}{
			"click_count": gorm.Expr("click_count + 1"), "last_click_at": now,
		}).Error
		target := strings.TrimSpace(link.Template.TemplateURL)
		if target == "" {
			http.NotFound(w, r)
			return
		}
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		http.Redirect(w, r, target+sep+"code="+link.ShortLink, http.StatusFound)
	}
}

type mediaLinkBody struct {
	CompanyID       int64   `json:"companyId"`
	TemplateID      int64   `json:"templateId"`
	Remark          string  `json:"remark"`
	Price           float64 `json:"price"`
	CouponPrice     float64 `json:"couponPrice"`
	DeductionRatio  int     `json:"deductionRatio"`
	CouponEnabled   bool    `json:"couponEnabled"`
	PaymentProvider string  `json:"paymentProvider"`
	SkipFirstTen    bool    `json:"skipFirstTen"`
}

func decodeLinkBody(w http.ResponseWriter, r *http.Request) (mediaLinkBody, bool) {
	var req mediaLinkBody
	if err := decodeJSON(r, &req); err != nil || req.CompanyID == 0 || req.TemplateID == 0 {
		writeResponse(w, nil, logic.NewLogicError(400, "请选择媒体公司和落地页模版"))
		return req, false
	}
	if req.DeductionRatio < 0 || req.DeductionRatio > 100 || req.DeductionRatio%5 != 0 {
		writeResponse(w, nil, logic.NewLogicError(400, "扣量比例必须是 0–100 之间 5 的倍数"))
		return req, false
	}
	switch req.PaymentProvider {
	case "alipay", "wechat", "baofu", "langzhijie":
	case "":
		req.PaymentProvider = "alipay"
	default:
		writeResponse(w, nil, logic.NewLogicError(400, "支付渠道仅支持 alipay / wechat / baofu / langzhijie"))
		return req, false
	}
	req.Remark = strings.TrimSpace(req.Remark)
	return req, true
}

func mediaToggleStatus(w http.ResponseWriter, r *http.Request, db *gorm.DB) {
	id := photoPathID(r)
	var req struct {
		Status *int `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Status == nil {
		writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
		return
	}
	if err := db.Where("id = ?", id).Update("status", *req.Status).Error; err != nil {
		writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
		return
	}
	writeResponse(w, nil, nil)
}

func uniqueShortLink(db *gorm.DB) (string, error) {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for i := 0; i < 10; i++ {
		var b strings.Builder
		for j := 0; j < 8; j++ {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
			if err != nil {
				return "", err
			}
			b.WriteByte(chars[n.Int64()])
		}
		code := b.String()
		var n int64
		db.Model(&model.MediaLink{}).Where("short_link = ?", code).Count(&n)
		if n == 0 {
			return code, nil
		}
	}
	return "", errors.New("生成短链失败")
}
