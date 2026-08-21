package handler

import (
	"net/http"
	"strings"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
)

// appUserList 查 auth-center 的注册用户（users 表，与各 App C 端登录共用）。
// 必须带 X-App-Id 才按 app_id 过滤；没带直接返回空列表，
// 防止缺省时默认串到别的 App 的用户。
func appUserList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appID := requestAppID(r)
		if appID == "" {
			writeResponse(w, []interface{}{}, nil)
			return
		}
		q := r.URL.Query()
		db := svcCtx.DB.Model(&model.AuthUser{}).Where("app_id = ?", appID)
		if kw := strings.TrimSpace(q.Get("keyword")); kw != "" {
			db = db.Where("mobile LIKE ? OR nickname ILIKE ?", "%"+kw+"%", "%"+kw+"%")
		}
		var list []model.AuthUser
		db.Order("id desc").Limit(200).Find(&list)
		items := make([]map[string]interface{}, 0, len(list))
		for _, u := range list {
			items = append(items, map[string]interface{}{
				"id": u.ID, "phone": maskMobile(u.Mobile), "nickname": u.Nickname,
				"status": u.Status, "createdAt": fmtTime(u.CreatedAt),
			})
		}
		writeResponse(w, items, nil)
	}
}
