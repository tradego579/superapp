package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lumen/superapp-spin-decide/internal/model"
	"github.com/lumen/superapp-spin-decide/internal/store"
	"github.com/lumen/superapp-spin-decide/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodGet, Path: "/api/v1/meta", Handler: cors(meta(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/wheels", Handler: cors(listWheels(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/spin/wheels", Handler: cors(saveWheel(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/spin/play", Handler: cors(play(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/spin/records", Handler: cors(listRecords(svcCtx))},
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

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "spin-decide"})
	}
}

func meta(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"appId":   svcCtx.Config.AppID,
			"name":    "大转盘小决定",
			"tagline": "用转盘轻松做决定",
			"ref":     "Huawei AppGallery C101957955",
		})
	}
}

func listWheels(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListWheels(guestID(r))})
	}
}

func saveWheel(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID    string   `json:"id"`
			Name  string   `json:"name"`
			Items []string `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, commontypes.CodeBadRequest, "参数错误")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" || len(req.Items) < 2 {
			fail(w, commontypes.CodeBadRequest, "至少填写名称和 2 个选项")
			return
		}
		row := model.Wheel{
			ID: req.ID, GuestID: guestID(r), Name: req.Name,
			Items: store.EncodeItems(req.Items), Builtin: 0, Status: 1, Sort: 20,
		}
		saved, err := svcCtx.Store.SaveWheel(row)
		if err != nil {
			fail(w, commontypes.CodeServerError, "保存失败")
			return
		}
		ok(w, saved)
	}
}

func play(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			WheelID string                 `json:"wheelId"`
			Tool    string                 `json:"tool"`
			Extra   map[string]interface{} `json:"extra"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		rec, err := svcCtx.Store.Play(guestID(r), req.WheelID, req.Tool, req.Extra)
		if err != nil {
			fail(w, commontypes.CodeBadRequest, err.Error())
			return
		}
		ok(w, rec)
	}
}

func listRecords(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListRecords(guestID(r), 50)})
	}
}
