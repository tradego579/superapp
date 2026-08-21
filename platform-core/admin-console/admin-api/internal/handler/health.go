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

func registerHealthRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/health/dashboard", Handler: wrap("", healthDashboard(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/health/metrics", Handler: wrap("", healthMetricList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/health/metrics", Handler: wrap("", healthMetricCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/health/metrics/:id", Handler: wrap("", healthMetricSave(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/health/metrics/:id", Handler: wrap("", healthMetricDelete(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/health/scans", Handler: wrap("", healthScanList(svcCtx))},
	})
}

func healthAppID(r *http.Request) string {
	id := requestAppID(r)
	if id == "" {
		return "health-recorder"
	}
	return id
}

func healthDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := healthAppID(r)
		var scanCount, todayCount, scanningCount int64
		svcCtx.DB.Model(&model.HealthScan{}).Where("app_id = ?", appID).Count(&scanCount)
		svcCtx.DB.Model(&model.HealthScan{}).Where("app_id = ? AND status = ?", appID, "scanning").Count(&scanningCount)
		start := time.Now().Truncate(24 * time.Hour)
		svcCtx.DB.Model(&model.HealthScan{}).Where("app_id = ? AND started_at >= ?", appID, start).Count(&todayCount)
		writeResponse(w, map[string]interface{}{
			"scanCount":      scanCount,
			"todayScans":     todayCount,
			"scanningCount":  scanningCount,
		}, nil)
	}
}

func healthMetricList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.HealthMetricType
		svcCtx.DB.Where("app_id = ?", healthAppID(r)).Order("sort, id").Find(&list)
		writeResponse(w, list, nil)
	}
}

func healthMetricSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name   string `json:"name"`
			Unit   string `json:"unit"`
			Emoji  string `json:"emoji"`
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
		if req.Unit != "" {
			updates["unit"] = req.Unit
		}
		if req.Emoji != "" {
			updates["emoji"] = req.Emoji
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
		if err := svcCtx.DB.Model(&model.HealthMetricType{}).Where("id = ? AND app_id = ?", id, healthAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func healthMetricCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Unit   string `json:"unit"`
			Emoji  string `json:"emoji"`
			Hint   string `json:"hint"`
			Sort   int    `json:"sort"`
			Status *int   `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		req.ID = strings.TrimSpace(req.ID)
		req.Name = strings.TrimSpace(req.Name)
		if req.ID == "" || req.Name == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "ID 和名称不能为空"))
			return
		}
		status := 1
		if req.Status != nil {
			status = *req.Status
		}
		row := model.HealthMetricType{
			ID: req.ID, AppID: healthAppID(r), Name: req.Name, Unit: req.Unit,
			Emoji: req.Emoji, Hint: req.Hint, Sort: req.Sort, Status: status,
		}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "指标 ID 已存在"))
			return
		}
		writeResponse(w, row, nil)
	}
}

func healthMetricDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		if err := svcCtx.DB.Where("id = ? AND app_id = ?", id, healthAppID(r)).Delete(&model.HealthMetricType{}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func healthScanList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.HealthScan{}).Where("app_id = ?", healthAppID(r))
		if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
			db = db.Where("guest_id ILIKE ? OR report ILIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.HealthScan
		db.Order("started_at desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			items = append(items, map[string]interface{}{
				"id": s.ID, "guestId": s.GuestID, "userId": s.UserID, "status": s.Status,
				"heartRate": s.HeartRate, "systolic": s.Systolic, "diastolic": s.Diastolic,
				"glucose": s.Glucose, "breath": s.Breath, "hrv": s.HRV, "stress": s.Stress,
				"bmi": s.BMI, "skinAge": s.SkinAge, "report": s.Report,
				"startedAt": fmtTime(s.StartedAt), "endedAt": fmtTime(s.EndedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}
