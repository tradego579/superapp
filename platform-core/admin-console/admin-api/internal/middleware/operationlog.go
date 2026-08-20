package middleware

import (
	"net/http"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/lumen/superapp-shared-go/pkg-auth"
)

type OperationLogMiddleware struct {
	svcCtx *svc.ServiceContext
}

func NewOperationLogMiddleware(svcCtx *svc.ServiceContext) *OperationLogMiddleware {
	return &OperationLogMiddleware{svcCtx: svcCtx}
}

func (m *OperationLogMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 使用自定义 ResponseWriter 捕获状态码
		rw := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next(rw, r)

		username := ""
		userID := int64(0)
		if userCtx, ok := auth.GetUserContext(r.Context()); ok {
			username = userCtx.Username
			userID = userCtx.UserID
		}

		// 异步记录日志，避免阻塞响应
		go func() {
			_ = m.svcCtx.DB.Create(&model.SysOperationLog{
				UserID:   userID,
				Username: username,
				Title:    r.URL.Path,
				Method:   r.Method,
				Path:     r.URL.Path,
				IP:       getClientIP(r),
				Status:   rw.statusCode,
				Duration: int(time.Since(start).Milliseconds()),
			}).Error
		}()
	}
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func getClientIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.Header.Get("X-Real-IP")
	}
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}
