package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func registerSpinRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/spin/dashboard", Handler: wrap("", spinDashboard(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/wheels", Handler: wrap("", spinWheelList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/spin/wheels/:id", Handler: wrap("", spinWheelSave(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/records", Handler: wrap("", spinRecordList(svcCtx))},
	})
}

func spinAppID(r *http.Request) string {
	id := requestAppID(r)
	if id == "" {
		return "spin-decide"
	}
	return id
}

func spinDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := spinAppID(r)
		var wheelCount, recordCount, todayCount int64
		svcCtx.DB.Model(&model.SpinWheel{}).Where("app_id = ?", appID).Count(&wheelCount)
		svcCtx.DB.Model(&model.SpinRecord{}).Where("app_id = ?", appID).Count(&recordCount)
		start := time.Now().Truncate(24 * time.Hour)
		svcCtx.DB.Model(&model.SpinRecord{}).Where("app_id = ? AND created_at >= ?", appID, start).Count(&todayCount)
		writeResponse(w, map[string]interface{}{
			"wheelCount":    wheelCount,
			"recordCount":   recordCount,
			"todayRecords":  todayCount,
		}, nil)
	}
}

func spinWheelList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.SpinWheel
		svcCtx.DB.Where("app_id = ?", spinAppID(r)).Order("builtin desc, sort, id").Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, row := range list {
			var opts []string
			_ = json.Unmarshal([]byte(row.Items), &opts)
			items = append(items, map[string]interface{}{
				"id": row.ID, "name": row.Name, "items": opts, "itemText": row.Items,
				"builtin": row.Builtin, "status": row.Status, "sort": row.Sort, "guestId": row.GuestID,
			})
		}
		writeResponse(w, items, nil)
	}
}

func spinWheelSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name   string   `json:"name"`
			Items  []string `json:"items"`
			Sort   *int     `json:"sort"`
			Status *int     `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if len(req.Items) >= 2 {
			b, _ := json.Marshal(req.Items)
			updates["items"] = string(b)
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
		if err := svcCtx.DB.Model(&model.SpinWheel{}).Where("id = ? AND app_id = ?", id, spinAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func spinRecordList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.SpinRecord{}).Where("app_id = ?", spinAppID(r))
		if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
			db = db.Where("guest_id ILIKE ? OR wheel_name ILIKE ? OR result ILIKE ?", "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.SpinRecord
		db.Order("created_at desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, rec := range list {
			items = append(items, map[string]interface{}{
				"id": rec.ID, "guestId": rec.GuestID, "userId": rec.UserID, "wheelId": rec.WheelID,
				"wheelName": rec.WheelName, "tool": rec.Tool, "result": rec.Result,
				"createdAt": fmtTime(rec.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}
