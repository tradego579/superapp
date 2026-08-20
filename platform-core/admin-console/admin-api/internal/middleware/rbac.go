package middleware

import (
	"net/http"
	"strings"

	"github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/lumen/superapp-shared-go/pkg-auth"
)

// PermissionChecker 接口权限校验中间件
type PermissionChecker struct {
	svcCtx *svc.ServiceContext
}

func NewPermissionChecker(svcCtx *svc.ServiceContext) *PermissionChecker {
	return &PermissionChecker{svcCtx: svcCtx}
}

// Check 校验当前用户是否拥有指定权限码
func (p *PermissionChecker) Check(perm string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userCtx, ok := auth.GetUserContext(r.Context())
			if !ok {
				WriteResponse(w, types.Error(types.CodeUnauthorized, "未登录"))
				return
			}

			if userCtx.IsAdmin() {
				next(w, r)
				return
			}

			if perm == "" {
				next(w, r)
				return
			}

			if !p.hasPermission(userCtx.UserID, perm) {
				WriteResponse(w, types.Error(types.CodeForbidden, "无权访问"))
				return
			}

			next(w, r)
		}
	}
}

func (p *PermissionChecker) hasPermission(userID int64, perm string) bool {
	var roleIDs []int64
	if err := p.svcCtx.DB.Model(&model.SysUserRole{}).Where("user_id = ?", userID).Pluck("role_id", &roleIDs).Error; err != nil {
		return false
	}
	if len(roleIDs) == 0 {
		return false
	}

	// 1. 检查 sys_permissions 表
	var permIDs []int64
	if err := p.svcCtx.DB.Model(&model.SysPermission{}).Where("code = ?", perm).Pluck("id", &permIDs).Error; err != nil {
		return false
	}
	if len(permIDs) > 0 {
		var count int64
		if err := p.svcCtx.DB.Model(&model.SysRolePermission{}).
			Where("role_id IN ? AND permission_id IN ?", roleIDs, permIDs).
			Count(&count).Error; err != nil {
			return false
		}
		if count > 0 {
			return true
		}
	}

	// 2. 检查 sys_menus.perms（菜单权限）
	var menuIDs []int64
	if err := p.svcCtx.DB.Model(&model.SysMenu{}).Where("perms = ?", perm).Pluck("id", &menuIDs).Error; err != nil {
		return false
	}
	if len(menuIDs) > 0 {
		var count int64
		if err := p.svcCtx.DB.Model(&model.SysRoleMenu{}).
			Where("role_id IN ? AND menu_id IN ?", roleIDs, menuIDs).
			Count(&count).Error; err != nil {
			return false
		}
		if count > 0 {
			return true
		}
	}

	return false
}

// MatchPermission 支持通配符匹配，例如 system:user:* 匹配 system:user:list
func MatchPermission(perm, required string) bool {
	if perm == required {
		return true
	}
	if strings.HasSuffix(perm, ":*") {
		prefix := strings.TrimSuffix(perm, ":*")
		return strings.HasPrefix(required, prefix+":")
	}
	return false
}
