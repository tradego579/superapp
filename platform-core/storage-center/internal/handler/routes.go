package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/lumen/superapp-storage-center/internal/svc"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/zeromicro/go-zero/rest"
)

func RegisterRoutes(server *rest.Server, svcCtx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: healthHandler()},
		{Method: http.MethodPost, Path: "/internal/v1/storage/presign-upload", Handler: presignUpload(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/storage/presign-download", Handler: presignDownload(svcCtx)},
		{Method: http.MethodPost, Path: "/internal/v1/storage/delete", Handler: deleteObject(svcCtx)},
	})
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

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ok(w, map[string]string{"service": "storage-center"})
	}
}

// safeSegment 校验规则照抄 apps/photo-idphoto/api/internal/handler/routes.go
// 里的 safeFileName：只允许 [a-zA-Z0-9_.-]，拒绝 .. 或 / ——避免调用方传路径
// 穿越字符拼出 bucket 之外/意料之外的 object key。
func safeSegment(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

// genObjectKey 生成日期分目录 + uuid 的 key，风格照抄
// photo-idphoto/api 本地上传接口的命名方式（time.Now 日期 + uuid + 扩展名），
// 只是从"本地文件名"变成"object key"。
func genObjectKey(appID, filename string) (string, error) {
	ext := filepath.Ext(filename) // 例如 ".jpg"，取不到就是空字符串
	if ext != "" && !safeSegment(strings.TrimPrefix(ext, ".")) {
		return "", errBadFilename
	}
	name := time.Now().Format("20060102") + "/" + uuid.NewString() + ext
	return svc.ObjectKey(appID, name), nil
}

var errBadFilename = errors.New("非法文件名")

func presignUpload(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID       string `json:"app_id"`
			Filename    string `json:"filename"`
			ContentType string `json:"content_type"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		objectKey, err := genObjectKey(req.AppID, req.Filename)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}

		presignedURL, err := svcCtx.Client.PresignedPutObject(r.Context(), svcCtx.Bucket, objectKey, svcCtx.Expire)
		if err != nil {
			fail(w, 500, "签发直传地址失败: "+err.Error())
			return
		}

		resp := map[string]interface{}{
			"object_key": objectKey,
			"upload_url": presignedURL.String(),
			"method":     "PUT",
			"expire_at":  time.Now().Add(svcCtx.Expire).Format(time.RFC3339),
		}
		if req.ContentType != "" {
			// 客户端直传时 PUT 请求要带上同样的 Content-Type，否则部分对象存储
			// 会拒绝（签名里没包含这个 header 的话通常没问题，但保留一致性）
			resp["content_type"] = req.ContentType
		}
		if svcCtx.Config.Storage.PublicBaseURL != "" {
			resp["public_url"] = strings.TrimRight(svcCtx.Config.Storage.PublicBaseURL, "/") + "/" + objectKey
		}
		ok(w, resp)
	}
}

func presignDownload(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID     string `json:"app_id"`
			ObjectKey string `json:"object_key"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		if req.ObjectKey == "" {
			fail(w, 400, "object_key 不能为空")
			return
		}
		if !strings.HasPrefix(req.ObjectKey, req.AppID+"/") && req.AppID != "" {
			fail(w, 403, "object_key 不属于这个 app_id")
			return
		}

		if svcCtx.Config.Storage.PublicBaseURL != "" {
			ok(w, map[string]interface{}{
				"download_url": strings.TrimRight(svcCtx.Config.Storage.PublicBaseURL, "/") + "/" + req.ObjectKey,
				"public":       true,
			})
			return
		}

		presignedURL, err := svcCtx.Client.PresignedGetObject(r.Context(), svcCtx.Bucket, req.ObjectKey, svcCtx.Expire, url.Values{})
		if err != nil {
			fail(w, 500, "签发下载地址失败: "+err.Error())
			return
		}
		ok(w, map[string]interface{}{
			"download_url": presignedURL.String(),
			"public":       false,
			"expire_at":    time.Now().Add(svcCtx.Expire).Format(time.RFC3339),
		})
	}
}

func deleteObject(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AppID     string `json:"app_id"`
			ObjectKey string `json:"object_key"`
		}
		if err := decode(r, &req); err != nil {
			fail(w, 400, "请求体解析失败: "+err.Error())
			return
		}
		if req.ObjectKey == "" {
			fail(w, 400, "object_key 不能为空")
			return
		}
		if req.AppID != "" && !strings.HasPrefix(req.ObjectKey, req.AppID+"/") {
			fail(w, 403, "object_key 不属于这个 app_id")
			return
		}
		if err := svcCtx.Client.RemoveObject(r.Context(), svcCtx.Bucket, req.ObjectKey, minio.RemoveObjectOptions{}); err != nil {
			fail(w, 500, "删除失败: "+err.Error())
			return
		}
		ok(w, map[string]bool{"deleted": true})
	}
}
