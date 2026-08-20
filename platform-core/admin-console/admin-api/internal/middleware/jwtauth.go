package middleware

import (
	"net/http"

	"github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/lumen/superapp-shared-go/pkg-auth"
)

type JWTAuth struct {
	config auth.JWTConfig
}

func NewJWTAuth(config auth.JWTConfig) *JWTAuth {
	return &JWTAuth{config: config}
}

func (j *JWTAuth) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := auth.ExtractToken(r.Header.Get("Authorization"))
		if tokenString == "" {
			WriteResponse(w, types.Error(types.CodeUnauthorized, "missing token"))
			return
		}

		user, err := j.config.ParseToken(tokenString)
		if err != nil {
			WriteResponse(w, types.Error(types.CodeUnauthorized, "invalid or expired token"))
			return
		}

		ctx := auth.WithUserContext(r.Context(), user)
		next(w, r.WithContext(ctx))
	}
}
