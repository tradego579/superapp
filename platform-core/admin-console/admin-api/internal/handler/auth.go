package handler

import (
	"net/http"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}

		l := logic.NewAuthLogic(r.Context(), svcCtx)
		resp, err := l.Login(&req)
		writeResponse(w, resp, err)
	}
}

func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAuthLogic(r.Context(), svcCtx)
		resp, err := l.Logout()
		writeResponse(w, resp, err)
	}
}

func ProfileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAuthLogic(r.Context(), svcCtx)
		resp, err := l.Profile()
		writeResponse(w, resp, err)
	}
}

func ChangePasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ChangePasswordReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}

		l := logic.NewAuthLogic(r.Context(), svcCtx)
		resp, err := l.ChangePassword(&req)
		writeResponse(w, resp, err)
	}
}
