package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lumen/superapp-incense-wish/internal/store"
	"github.com/lumen/superapp-incense-wish/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: cors(healthHandler())},
		{Method: http.MethodGet, Path: "/api/v1/incense/types", Handler: cors(listIncenseTypes(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/wish", Handler: cors(createWish(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/wish/list", Handler: cors(listWishes(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/incense/light", Handler: cors(lightIncense(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/incense/session/:id", Handler: cors(getSession(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/meta", Handler: cors(meta(svcCtx))},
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

func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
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
		ok(w, map[string]string{"service": "incense-wish"})
	}
}

func meta(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"appId":   svcCtx.Config.AppID,
			"name":    "上柱香许愿助手",
			"tagline": "解压烧柱香，祈福许愿，心想事成",
			"ref":     "Huawei AppGallery C108523273",
		})
	}
}

func listIncenseTypes(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{"list": svcCtx.Store.ListTypes()})
	}
}

type createWishReq struct {
	IncenseID string `json:"incenseId"`
	Content   string `json:"content"`
	Scene     string `json:"scene"`
}

func createWish(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createWishReq
		if err := decode(r, &req); err != nil {
			fail(w, commontypes.CodeBadRequest, "参数错误")
			return
		}
		req.Content = strings.TrimSpace(req.Content)
		if req.IncenseID == "" {
			fail(w, commontypes.CodeBadRequest, "请选择香火")
			return
		}
		if req.Content == "" {
			fail(w, commontypes.CodeBadRequest, "请写下你的心愿")
			return
		}
		if utf8.RuneCountInString(req.Content) > 200 {
			fail(w, commontypes.CodeBadRequest, "心愿最多 200 字")
			return
		}
		wish, err := svcCtx.Store.CreateWish(guestID(r), req.IncenseID, req.Content, req.Scene)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				fail(w, commontypes.CodeNotFound, "香火类型不存在")
				return
			}
			fail(w, commontypes.CodeServerError, "保存失败")
			return
		}
		ok(w, wish)
	}
}

func listWishes(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]interface{}{
			"list": svcCtx.Store.ListWishes(guestID(r), 50),
		})
	}
}

type lightReq struct {
	IncenseID string `json:"incenseId"`
	WishID    string `json:"wishId"`
}

func lightIncense(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req lightReq
		if err := decode(r, &req); err != nil {
			fail(w, commontypes.CodeBadRequest, "参数错误")
			return
		}
		if req.IncenseID == "" {
			fail(w, commontypes.CodeBadRequest, "请选择香火")
			return
		}
		session, err := svcCtx.Store.StartBurn(guestID(r), req.IncenseID, req.WishID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				fail(w, commontypes.CodeNotFound, "香火类型不存在")
				return
			}
			fail(w, commontypes.CodeServerError, "点燃失败")
			return
		}
		ok(w, session)
	}
}

func getSession(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			// go-zero 旧路由参数兼容
			id = r.URL.Query().Get("id")
		}
		// go-zero rest 用 /:id，从 path 取
		if id == "" {
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			if len(parts) > 0 {
				id = parts[len(parts)-1]
			}
		}
		session, okFind := svcCtx.Store.GetSession(id)
		if !okFind {
			fail(w, commontypes.CodeNotFound, "会话不存在")
			return
		}
		ok(w, session)
	}
}
