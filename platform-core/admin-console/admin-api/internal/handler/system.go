package handler

import (
	"net/http"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func registerSystemRoutes(server *rest.Server, svcCtx *svc.ServiceContext, wrap func(string, http.HandlerFunc) http.HandlerFunc) {
	server.AddRoutes([]rest.Route{
		// 用户
		{Method: http.MethodGet, Path: "/api/v1/system/users", Handler: wrap("system:user:list", UserListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/system/users", Handler: wrap("system:user:add", UserCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/users/:id", Handler: wrap("system:user:edit", UserUpdateHandler(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/system/users/:id", Handler: wrap("system:user:delete", UserDeleteHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/users/:id/status", Handler: wrap("system:user:status", UserStatusHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/users/:id/reset-password", Handler: wrap("system:user:reset", UserResetPasswordHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/users/:id/roles", Handler: wrap("system:user:roles", UserAssignRolesHandler(svcCtx))},

		// 角色
		{Method: http.MethodGet, Path: "/api/v1/system/roles", Handler: wrap("system:role:list", RoleListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/system/roles", Handler: wrap("system:role:add", RoleCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/roles/:id", Handler: wrap("system:role:edit", RoleUpdateHandler(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/system/roles/:id", Handler: wrap("system:role:delete", RoleDeleteHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/roles/:id/menus", Handler: wrap("system:role:menus", RoleAssignMenusHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/roles/:id/permissions", Handler: wrap("system:role:permissions", RoleAssignPermissionsHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/roles/:id/apps", Handler: wrap("system:role:edit", RoleAssignAppsHandler(svcCtx))},

		// 应用
		{Method: http.MethodGet, Path: "/api/v1/system/apps", Handler: wrap("", sysAppList(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/system/apps", Handler: wrap("", sysAppCreate(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/apps/:id", Handler: wrap("", sysAppUpdate(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/system/apps/:id", Handler: wrap("", sysAppDelete(svcCtx))},

		// 菜单
		{Method: http.MethodGet, Path: "/api/v1/system/menus", Handler: wrap("system:menu:list", MenuListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/system/menus", Handler: wrap("system:menu:add", MenuCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/menus/:id", Handler: wrap("system:menu:edit", MenuUpdateHandler(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/system/menus/:id", Handler: wrap("system:menu:delete", MenuDeleteHandler(svcCtx))},

		// 权限
		{Method: http.MethodGet, Path: "/api/v1/system/permissions", Handler: wrap("system:permission:list", PermissionListHandler(svcCtx))},
		{Method: http.MethodPost, Path: "/api/v1/system/permissions", Handler: wrap("system:permission:add", PermissionCreateHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/system/permissions/:id", Handler: wrap("system:permission:edit", PermissionUpdateHandler(svcCtx))},
		{Method: http.MethodDelete, Path: "/api/v1/system/permissions/:id", Handler: wrap("system:permission:delete", PermissionDeleteHandler(svcCtx))},
	})
}

// ==================== User Handlers ====================

func UserListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func UserCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func UserUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserUpdateReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.Update(&req)
		writeResponse(w, resp, err)
	}
}

func UserDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.Delete(req.ID)
		writeResponse(w, resp, err)
	}
}

func UserStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserStatusReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.UpdateStatus(&req)
		writeResponse(w, resp, err)
	}
}

func UserResetPasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ResetPasswordReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.ResetPassword(&req)
		writeResponse(w, resp, err)
	}
}

func UserAssignRolesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssignUserRolesReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewUserLogic(r.Context(), svcCtx)
		resp, err := l.AssignRoles(&req)
		writeResponse(w, resp, err)
	}
}

// ==================== Role Handlers ====================

func RoleListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RoleListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func RoleCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RoleCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func RoleUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RoleUpdateReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.Update(&req)
		writeResponse(w, resp, err)
	}
}

func RoleDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.Delete(req.ID)
		writeResponse(w, resp, err)
	}
}

func RoleAssignMenusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssignRoleMenusReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.AssignMenus(&req)
		writeResponse(w, resp, err)
	}
}

func RoleAssignPermissionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssignRolePermissionsReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.AssignPermissions(&req)
		writeResponse(w, resp, err)
	}
}

func RoleAssignAppsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssignRoleAppsReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewRoleLogic(r.Context(), svcCtx)
		resp, err := l.AssignApps(&req)
		writeResponse(w, resp, err)
	}
}

// ==================== Menu Handlers ====================

func MenuListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewMenuLogic(r.Context(), svcCtx)
		resp, err := l.Tree()
		writeResponse(w, resp, err)
	}
}

func MenuCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MenuCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewMenuLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func MenuUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MenuUpdateReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewMenuLogic(r.Context(), svcCtx)
		resp, err := l.Update(&req)
		writeResponse(w, resp, err)
	}
}

func MenuDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewMenuLogic(r.Context(), svcCtx)
		resp, err := l.Delete(req.ID)
		writeResponse(w, resp, err)
	}
}

// ==================== Permission Handlers ====================

func PermissionListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PermissionListReq
		if err := httpx.ParseForm(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewPermissionLogic(r.Context(), svcCtx)
		resp, err := l.List(&req)
		writeResponse(w, resp, err)
	}
}

func PermissionCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PermissionCreateReq
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewPermissionLogic(r.Context(), svcCtx)
		resp, err := l.Create(&req)
		writeResponse(w, resp, err)
	}
}

func PermissionUpdateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PermissionUpdateReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		if err := httpx.ParseJsonBody(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewPermissionLogic(r.Context(), svcCtx)
		resp, err := l.Update(&req)
		writeResponse(w, resp, err)
	}
}

func PermissionDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.IDReq
		if err := httpx.ParsePath(r, &req); err != nil {
			writeResponse(w, nil, logic.NewLogicError(400, err.Error()))
			return
		}
		l := logic.NewPermissionLogic(r.Context(), svcCtx)
		resp, err := l.Delete(req.ID)
		writeResponse(w, resp, err)
	}
}
