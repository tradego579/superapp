package handler

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/catalog"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

func requestAppID(r *http.Request) string {
	id := strings.TrimSpace(r.Header.Get("X-App-Id"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("appId"))
	}
	return id
}

func registerAppRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/api/v1/apps", Handler: wrap("", listApps(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/app/users", Handler: wrap("", appUserList(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/incense/dashboard", Handler: wrap("", incenseDashboard(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/incense/types", Handler: wrap("", incenseTypeList(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/incense/types/:id", Handler: wrap("", incenseTypeSave(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/incense/wishes", Handler: wrap("", incenseWishList(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/incense/sessions", Handler: wrap("", incenseSessionList(svcCtx))},
	})
}

func listApps(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scopes := []string{"*"}
		if user, ok := auth.GetUserContext(r.Context()); ok {
			l := logic.NewAuthLogic(r.Context(), svcCtx)
			var roleIDs []int64
			_ = svcCtx.DB.Model(&model.SysUserRole{}).Where("user_id = ?", user.UserID).Pluck("role_id", &roleIDs)
			if got, err := l.RoleAppScopes(roleIDs); err == nil {
				scopes = got
			}
		}
		writeResponse(w, map[string]interface{}{"list": catalog.FilterByScopes(loadEnabledApps(svcCtx), scopes)}, nil)
	}
}

func loadEnabledApps(svcCtx *svc.ServiceContext) []catalog.App {
	var rows []model.SysApp
	svcCtx.DB.Where("status = ?", 1).Order("sort, id").Find(&rows)
	if len(rows) == 0 {
		return catalog.Builtin()
	}
	return sysAppsToCatalog(rows)
}

func loadAllApps(svcCtx *svc.ServiceContext) []catalog.App {
	var rows []model.SysApp
	svcCtx.DB.Order("sort, id").Find(&rows)
	if len(rows) == 0 {
		return catalog.Builtin()
	}
	return sysAppsToCatalog(rows)
}

func sysAppsToCatalog(rows []model.SysApp) []catalog.App {
	out := make([]catalog.App, 0, len(rows))
	for _, r := range rows {
		out = append(out, catalog.App{
			ID: r.ID, Name: r.Name, Kind: r.Kind, Tagline: r.Tagline, H5URL: r.H5URL, Status: r.Status, Sort: r.Sort,
		})
	}
	return out
}

var appIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,62}$`)

func sysAppList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeResponse(w, map[string]interface{}{"list": loadAllApps(svcCtx)}, nil)
	}
}

func sysAppCreate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Kind    string `json:"kind"`
			Tagline string `json:"tagline"`
			H5URL   string `json:"h5Url"`
			Status  *int   `json:"status"`
			Sort    int    `json:"sort"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		req.ID = strings.TrimSpace(strings.ToLower(req.ID))
		req.Name = strings.TrimSpace(req.Name)
		req.Kind = normalizeAppKind(req.Kind)
		if !appIDPattern.MatchString(req.ID) {
			writeResponse(w, nil, logic.NewLogicError(400, "App ID 需为小写字母开头，仅含字母数字和连字符"))
			return
		}
		if req.Name == "" {
			writeResponse(w, nil, logic.NewLogicError(400, "名称不能为空"))
			return
		}
		status := 1
		if req.Status != nil {
			status = *req.Status
		}
		row := model.SysApp{ID: req.ID, Name: req.Name, Kind: req.Kind, Tagline: strings.TrimSpace(req.Tagline), H5URL: strings.TrimSpace(req.H5URL), Status: status, Sort: req.Sort}
		if err := svcCtx.DB.Create(&row).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "App ID 已存在"))
			return
		}
		writeResponse(w, row, nil)
	}
}

func sysAppUpdate(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name    string `json:"name"`
			Kind    string `json:"kind"`
			Tagline string `json:"tagline"`
			H5URL   *string `json:"h5Url"`
			Status  *int   `json:"status"`
			Sort    *int   `json:"sort"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		var row model.SysApp
		if err := svcCtx.DB.Where("id = ?", id).First(&row).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				writeResponse(w, nil, logic.NewLogicError(404, "App 不存在"))
				return
			}
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		updates := map[string]interface{}{}
		if strings.TrimSpace(req.Name) != "" {
			updates["name"] = strings.TrimSpace(req.Name)
		}
		if req.Kind != "" {
			updates["kind"] = normalizeAppKind(req.Kind)
		}
		if req.Tagline != "" || r.ContentLength > 0 {
			updates["tagline"] = strings.TrimSpace(req.Tagline)
		}
		if req.H5URL != nil {
			updates["h5_url"] = strings.TrimSpace(*req.H5URL)
		}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if req.Sort != nil {
			updates["sort"] = *req.Sort
		}
		if len(updates) > 0 {
			if err := svcCtx.DB.Model(&row).Updates(updates).Error; err != nil {
				writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
				return
			}
		}
		_ = svcCtx.DB.Where("id = ?", id).First(&row).Error
		writeResponse(w, row, nil)
	}
}

func sysAppDelete(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		if catalog.IsBuiltin(id) {
			writeResponse(w, nil, logic.NewLogicError(400, "内置 App 不能删除，可改为停用"))
			return
		}
		if err := svcCtx.DB.Where("id = ?", id).Delete(&model.SysApp{}).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func normalizeAppKind(kind string) string {
	switch strings.TrimSpace(kind) {
	case "photo", "incense", "health", "spin", "gibberish", "zodiac":
		return kind
	default:
		return "generic"
	}
}

func incenseAppID(r *http.Request) string {
	id := requestAppID(r)
	if id == "" {
		return "incense-wish"
	}
	return id
}

func incenseDashboard(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := incenseAppID(r)
		var wishCount, sessionCount, burningCount int64
		svcCtx.DB.Model(&model.IncenseWish{}).Where("app_id = ?", appID).Count(&wishCount)
		svcCtx.DB.Model(&model.IncenseBurnSession{}).Where("app_id = ?", appID).Count(&sessionCount)
		svcCtx.DB.Model(&model.IncenseBurnSession{}).Where("app_id = ? AND status = ?", appID, "burning").Count(&burningCount)
		writeResponse(w, map[string]interface{}{
			"wishCount":     wishCount,
			"sessionCount":  sessionCount,
			"burningCount":  burningCount,
			"todayWishes":   countToday(svcCtx, appID),
		}, nil)
	}
}

func countToday(svcCtx *svc.ServiceContext, appID string) int64 {
	start := time.Now().Truncate(24 * time.Hour)
	var n int64
	svcCtx.DB.Model(&model.IncenseWish{}).Where("app_id = ? AND created_at >= ?", appID, start).Count(&n)
	return n
}

func incenseTypeList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []model.IncenseType
		svcCtx.DB.Where("app_id = ?", incenseAppID(r)).Order("id").Find(&list)
		writeResponse(w, list, nil)
	}
}

func incenseTypeSave(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := photoPathIDStr(r)
		var req struct {
			Name        string `json:"name"`
			DurationSec int    `json:"durationSec"`
			Blessing    string `json:"blessing"`
			Status      *int   `json:"status"`
		}
		if err := decodeJSON(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, "参数错误"))
			return
		}
		updates := map[string]interface{}{}
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.DurationSec > 0 {
			updates["duration_sec"] = req.DurationSec
		}
		if req.Blessing != "" {
			updates["blessing"] = req.Blessing
		}
		if req.Status != nil {
			updates["status"] = *req.Status
		}
		if len(updates) == 0 {
			writeResponse(w, nil, nil)
			return
		}
		if err := svcCtx.DB.Model(&model.IncenseType{}).Where("id = ? AND app_id = ?", id, incenseAppID(r)).Updates(updates).Error; err != nil {
			writeResponse(w, nil, logic.NewLogicError(500, err.Error()))
			return
		}
		writeResponse(w, nil, nil)
	}
}

func incenseWishList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.IncenseWish{}).Where("app_id = ?", incenseAppID(r))
		if kw := q.Get("keyword"); kw != "" {
			db = db.Where("content ILIKE ? OR guest_id ILIKE ? OR incense_name ILIKE ?", "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.IncenseWish
		db.Order("created_at desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, wsh := range list {
			items = append(items, map[string]interface{}{
				"id": wsh.ID, "guestId": wsh.GuestID, "userId": wsh.UserID, "incenseId": wsh.IncenseID,
				"incenseName": wsh.IncenseName, "content": wsh.Content, "scene": wsh.Scene,
				"createdAt": fmtTime(wsh.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

func incenseSessionList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.IncenseBurnSession{}).Where("app_id = ?", incenseAppID(r))
		if st := q.Get("status"); st != "" {
			db = db.Where("status = ?", st)
		}
		var list []model.IncenseBurnSession
		db.Order("started_at desc").Limit(200).Find(&list)
		now := time.Now()
		items := make([]map[string]interface{}, 0, len(list))
		for _, s := range list {
			status := s.Status
			progress := 1.0
			if now.Before(s.EndsAt) {
				status = "burning"
				elapsed := now.Sub(s.StartedAt).Seconds()
				progress = elapsed / float64(s.DurationSec)
				if progress < 0 {
					progress = 0
				}
				if progress > 1 {
					progress = 1
				}
			} else {
				status = "done"
			}
			items = append(items, map[string]interface{}{
				"id": s.ID, "guestId": s.GuestID, "userId": s.UserID, "wishId": s.WishID,
				"incenseName": s.IncenseName, "durationSec": s.DurationSec,
				"status": status, "progress": progress,
				"startedAt": fmtTime(s.StartedAt), "endsAt": fmtTime(s.EndsAt),
			})
		}
		writeResponse(w, items, nil)
	}
}

func photoPathIDStr(r *http.Request) string {
	id := r.PathValue("id")
	if id != "" {
		return id
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}
