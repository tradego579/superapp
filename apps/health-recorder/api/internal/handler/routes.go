package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lumen/superapp-health-recorder/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodGet, Path: "/api/v1/meta", Handler: cors(meta(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/health/metrics", Handler: cors(listMetrics(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/health/scan", Handler: cors(startScan(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/health/scan/:id", Handler: cors(getScan(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/health/records", Handler: cors(listRecords(svcCtx))},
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

func pathID(r *http.Request) string {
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

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "health-recorder"})
	}
}

func meta(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"appId":      svcCtx.Config.AppID,
			"name":       "健康记录仪",
			"tagline":    "30s 测一测，AI 扫脸测血压心率",
			"disclaimer": "评估结果仅供日常健康参考，不能替代医疗专业判断。",
			"ref":        "Huawei AppGallery C116809315",
		})
	}
}

func listMetrics(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListMetrics()})
	}
}

func startScan(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, err := svcCtx.Store.StartScan(guestID(r))
		if err != nil {
			fail(w, commontypes.CodeServerError, "开始检测失败")
			return
		}
		ok(w, s)
	}
}

func getScan(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, okFind := svcCtx.Store.GetScan(pathID(r))
		if !okFind {
			fail(w, commontypes.CodeNotFound, "记录不存在")
			return
		}
		ok(w, s)
	}
}

func listRecords(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"list": svcCtx.Store.ListScans(guestID(r), 50),
		})
	}
}
