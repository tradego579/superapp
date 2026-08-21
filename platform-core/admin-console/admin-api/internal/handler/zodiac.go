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

func registerZodiacRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/zodiac/dashboard", Handler: wrap("", zodiacDashboard(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/signs", Handler: wrap("", zodiacSignList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/zodiac/signs/:id", Handler: wrap("", zodiacSignSave(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/quizzes", Handler: wrap("", zodiacQuizList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/zodiac/quizzes/:id", Handler: wrap("", zodiacQuizSave(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/zodiac/records", Handler: wrap("", zodiacRecordList(svcCtx))},
	})
}

func zodiacAppID(r *http.Request) string {
	id := requestAppID(r)
	if id == "" {
		return "zodiac-fortune"
	}
	return id
}

func zodiacDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := zodiacAppID(r)
		var signCount, quizCount, recCount, todayCount int64
		svcCtx.DB.Model(&model.ZodiacSign{}).Where("app_id = ?", appID).Count(&signCount)
		svcCtx.DB.Model(&model.ZodiacQuiz{}).Where("app_id = ?", appID).Count(&quizCount)
		svcCtx.DB.Model(&model.ZodiacRecord{}).Where("app_id = ?", appID).Count(&recCount)
		start := time.Now().Truncate(24 * time.Hour)
		svcCtx.DB.Model(&model.ZodiacRecord{}).Where("app_id = ? AND created_at >= ?", appID, start).Count(&todayCount)
		writeResponse(w, map[string]interface{}{
			"signCount": signCount, "quizCount": quizCount,
			"recordCount": recCount, "todayRecords": todayCount,
		}, nil)
	}
}

func zodiacSignList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.ZodiacSign
		svcCtx.DB.Where("app_id = ?", zodiacAppID(r)).Order("sort, id").Find(&list)
		writeResponse(w, list, nil)
	}
}

func zodiacSignSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Status *int `json:"status"`
			Sort   *int `json:"sort"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if req.Sort != nil {
			updates["sort"] = *req.Sort
		}
		if len(updates) == 0 {
			writeResponse(w, nil, nil)
			return
		}
		if err := svcCtx.DB.Model(&model.ZodiacSign{}).Where("id = ? AND app_id = ?", id, zodiacAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func zodiacQuizList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.ZodiacQuiz
		svcCtx.DB.Where("app_id = ?", zodiacAppID(r)).Order("sort, id").Find(&list)
		writeResponse(w, list, nil)
	}
}

func zodiacQuizSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name   string `json:"name"`
			Intro  string `json:"intro"`
			Status *int   `json:"status"`
			Sort   *int   `json:"sort"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.Intro != "" {
			updates["intro"] = req.Intro
		}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if req.Sort != nil {
			updates["sort"] = *req.Sort
		}
		if len(updates) == 0 {
			writeResponse(w, nil, nil)
			return
		}
		if err := svcCtx.DB.Model(&model.ZodiacQuiz{}).Where("id = ? AND app_id = ?", id, zodiacAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func zodiacRecordList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.ZodiacRecord{}).Where("app_id = ?", zodiacAppID(r))
		if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
			db = db.Where("guest_id ILIKE ? OR title ILIKE ? OR result ILIKE ?", "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.ZodiacRecord
		db.Order("created_at desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, rec := range list {
			items = append(items, map[string]interface{}{
				"id": rec.ID, "guestId": rec.GuestID, "userId": rec.UserID, "kind": rec.Kind,
				"title": rec.Title, "result": rec.Result, "createdAt": fmtTime(rec.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}
