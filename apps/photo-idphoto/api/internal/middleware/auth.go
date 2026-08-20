package middleware

import (
	"net/http"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	"github.com/lumen/photo/photo-api/internal/svc"

	"encoding/json"
)

func JWTAuth(svcCtx *svc.ServiceContext) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := auth.ExtractBearer(r.Header.Get("Authorization"))
			if token == "" {
				writeJSON(w, http.StatusUnauthorized, commontypes.Error(commontypes.CodeUnauthorized, "未登录"))
				return
			}
			user, err := svcCtx.JWT.Parse(token)
			if err != nil {
				writeJSON(w, http.StatusUnauthorized, commontypes.Error(commontypes.CodeUnauthorized, "登录已失效"))
				return
			}
			ctx := auth.WithUser(r.Context(), user)
			next(w, r.WithContext(ctx))
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func CORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, platform")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}
