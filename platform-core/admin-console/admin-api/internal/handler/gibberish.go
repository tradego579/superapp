package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func registerGibberishRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/gibberish/dashboard", Handler: wrap("", gibberishDashboard(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/gibberish/categories", Handler: wrap("", gibberishCategoryList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/gibberish/categories/:id", Handler: wrap("", gibberishCategorySave(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/gibberish/templates", Handler: wrap("", gibberishTemplateList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/gibberish/templates", Handler: wrap("", gibberishTemplateCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/gibberish/templates/:id", Handler: wrap("", gibberishTemplateSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/gibberish/templates/:id", Handler: wrap("", gibberishTemplateDelete(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/gibberish/records", Handler: wrap("", gibberishRecordList(svcCtx))},
	})
}

func gibberishAppID(r *http.Request) string {
	id := requestAppID(r)
	if id == "" {
		return "gibberish-gen"
	}
	return id
}

func gibberishDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := gibberishAppID(r)
		var catCount, tplCount, recCount, todayCount int64
		svcCtx.DB.Model(&model.GibberishCategory{}).Where("app_id = ?", appID).Count(&catCount)
		svcCtx.DB.Model(&model.GibberishTemplate{}).Where("app_id = ?", appID).Count(&tplCount)
		svcCtx.DB.Model(&model.GibberishRecord{}).Where("app_id = ?", appID).Count(&recCount)
		start := time.Now().Truncate(24 * time.Hour)
		svcCtx.DB.Model(&model.GibberishRecord{}).Where("app_id = ? AND created_at >= ?", appID, start).Count(&todayCount)
		writeResponse(w, map[string]interface{}{
			"categoryCount": catCount, "templateCount": tplCount,
			"recordCount": recCount, "todayRecords": todayCount,
		}, nil)
	}
}

func gibberishCategoryList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.GibberishCategory
		svcCtx.DB.Where("app_id = ?", gibberishAppID(r)).Order("sort, id").Find(&list)
		writeResponse(w, list, nil)
	}
}

func gibberishCategorySave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name   string `json:"name"`
			Hint   string `json:"hint"`
			Sort   *int   `json:"sort"`
			Status *int   `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.Hint != "" {
			updates["hint"] = req.Hint
		}
		if req.Sort != nil {
			updates["sort"] = *req.Sort
		}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if len(updates) == 0 {
			writeResponse(w, nil, nil)
			return
		}
		if err := svcCtx.DB.Model(&model.GibberishCategory{}).Where("id = ? AND app_id = ?", id, gibberishAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func gibberishTemplateList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.GibberishTemplate{}).Where("app_id = ?", gibberishAppID(r))
		if cat := strings.TrimSpace(q.Get("categoryId")); cat != "" {
			db = db.Where("category_id = ?", cat)
		}
		var list []model.GibberishTemplate
		db.Order("sort, id").Limit(500).Find(&list)
		writeResponse(w, list, nil)
	}
}

func gibberishTemplateCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID         string `json:"id"`
			CategoryID string `json:"categoryId"`
			Body       string `json:"body"`
			Sort       int    `json:"sort"`
			Status     *int   `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		req.CategoryID = strings.TrimSpace(req.CategoryID)
		req.Body = strings.TrimSpace(req.Body)
		if req.CategoryID == "" || req.Body == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "分类和正文不能为空"))
			return
		}
		status := 1
		if req.Status != nil {
			status = *req.Status
		}
		id := strings.TrimSpace(req.ID)
		if id == "" {
			id = "t-" + time.Now().Format("150405")
		}
		row := model.GibberishTemplate{
			ID: id, AppID: gibberishAppID(r), CategoryID: req.CategoryID,
			Body: req.Body, Sort: req.Sort, Status: status,
		}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "模板 ID 已存在"))
			return
		}
		writeResponse(w, row, nil)
	}
}

func gibberishTemplateSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Body   string `json:"body"`
			Sort   *int   `json:"sort"`
			Status *int   `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Body != "" {
			updates["body"] = req.Body
		}
		if req.Sort != nil {
			updates["sort"] = *req.Sort
		}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if len(updates) == 0 {
			writeResponse(w, nil, nil)
			return
		}
		if err := svcCtx.DB.Model(&model.GibberishTemplate{}).Where("id = ? AND app_id = ?", id, gibberishAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func gibberishTemplateDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		if err := svcCtx.DB.Where("id = ? AND app_id = ?", id, gibberishAppID(r)).Delete(&model.GibberishTemplate{}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func gibberishRecordList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.GibberishRecord{}).Where("app_id = ?", gibberishAppID(r))
		if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
			db = db.Where("guest_id ILIKE ? OR category_name ILIKE ? OR result ILIKE ?", "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.GibberishRecord
		db.Order("created_at desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, rec := range list {
			items = append(items, map[string]interface{}{
				"id": rec.ID, "guestId": rec.GuestID, "userId": rec.UserID, "categoryId": rec.CategoryID,
				"categoryName": rec.CategoryName, "topic": rec.Topic, "result": rec.Result,
				"createdAt": fmtTime(rec.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}
