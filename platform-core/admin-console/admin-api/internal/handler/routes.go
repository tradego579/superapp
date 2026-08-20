package handler

import (
	"net/http"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/middleware"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	jwtAuth := middleware.NewJWTAuth(svcCtx.JWTConfig)
	permChecker := middleware.NewPermissionChecker(svcCtx)
	opLog := middleware.NewOperationLogMiddleware(svcCtx)

	// 构建带认证 + 权限 + 操作日志的处理链
	wrap := func(perm string, handler http.HandlerFunc) http.HandlerFunc {
		return jwtAuth.Handle(permChecker.Check(perm)(opLog.Handle(handler)))
	}

	// 公开路由
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/auth/login", Handler: LoginHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/health", Handler: HealthHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/api/v1/pay/notify/:channel", Handler: PayNotifyHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/notify/:channel", Handler: PayNotifyHandler(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/pay/create", Handler: InternalPayCreateHandler(svcCtx)},
		{Method: http.MethodGet, Path: "/internal/v1/pay/query", Handler: InternalPayQueryHandler(svcCtx)},
	})

	// 需要认证的路由（无需额外权限码）
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/api/v1/auth/logout", Handler: jwtAuth.Handle(LogoutHandler(svcCtx))},
		{Method: http.MethodGet, Path: "/api/v1/auth/profile", Handler: jwtAuth.Handle(ProfileHandler(svcCtx))},
		{Method: http.MethodPut, Path: "/api/v1/auth/password", Handler: jwtAuth.Handle(ChangePasswordHandler(svcCtx))},
	})

	// 系统管理路由
	registerSystemRoutes(server, svcCtx, wrap)

	// 支付管理路由
	registerPaymentRoutes(server, svcCtx, wrap)

	// 证件照业务（读写 photo 库）
	registerPhotoRoutes(server, svcCtx, wrap)
	registerAppRoutes(server, svcCtx, wrap)
	registerHealthRoutes(server, svcCtx, wrap)
	registerSpinRoutes(server, svcCtx, wrap)
	registerGibberishRoutes(server, svcCtx, wrap)
	registerZodiacRoutes(server, svcCtx, wrap)
	registerMediaRoutes(server, svcCtx, wrap)

	// TODO: 文件管理路由将在后续阶段注册
}

func HealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeResponse(w, map[string]string{"status": "ok"}, nil)
	}
}
