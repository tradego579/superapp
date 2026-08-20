package logic

import (
	"context"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/utils"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
)

type AuthLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthLogic {
	return &AuthLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *AuthLogic) Login(req *types.LoginReq) (*types.LoginResp, error) {
	if req.Username == "" || req.Password == "" {
		return nil, NewLogicError(400, "用户名或密码不能为空")
	}

	var user model.SysUser
	if err := l.svcCtx.DB.Where("username = ? OR phone = ?", req.Username, req.Username).First(&user).Error; err != nil {
		if IsNotFound(err) {
			return nil, NewLogicError(400, "用户名或密码错误")
		}
		return nil, err
	}

	if user.Status != 1 {
		return nil, NewLogicError(403, "账号已被禁用")
	}

	if !l.svcCtx.Config.Auth.AllowDefaultPassword && req.Password == model.DefaultAdminPassword {
		return nil, NewLogicError(403, "默认口令已禁用，请使用部署时配置的管理员密码")
	}

	if !utils.VerifyPassword(req.Password, user.PasswordHash) {
		return nil, NewLogicError(400, "用户名或密码错误")
	}

	// 获取角色
	var roles []model.SysRole
	if err := l.svcCtx.DB.Model(&user).Association("Roles").Find(&roles); err != nil {
		return nil, err
	}
	roleCodes := make([]string, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
	}

	token, expireAt, err := l.svcCtx.JWTConfig.GenerateToken(user.ID, user.Username, roleCodes)
	if err != nil {
		return nil, err
	}

	// 更新最后登录时间
	now := time.Now()
	l.svcCtx.DB.Model(&user).Update("last_login_at", now)

	return &types.LoginResp{
		Token:     token,
		ExpiresAt: expireAt,
		User: types.UserInfo{
			ID:        user.ID,
			Username:  user.Username,
			Phone:     user.Phone,
			Email:     user.Email,
			Nickname:  user.Nickname,
			Avatar:    user.Avatar,
			Status:    user.Status,
			Roles:     roleCodes,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (l *AuthLogic) Logout() (*commontypes.Resp, error) {
	// TODO: 将 token 加入 Redis 黑名单
	return commontypes.Success(nil), nil
}

func (l *AuthLogic) Profile() (*types.ProfileResp, error) {
	userCtx, ok := auth.GetUserContext(l.ctx)
	if !ok {
		return nil, NewLogicError(401, "未登录")
	}

	var user model.SysUser
	if err := l.svcCtx.DB.First(&user, userCtx.UserID).Error; err != nil {
		return nil, err
	}

	// 角色
	var roles []model.SysRole
	if err := l.svcCtx.DB.Model(&user).Association("Roles").Find(&roles); err != nil {
		return nil, err
	}
	roleBriefs := make([]types.RoleBrief, 0, len(roles))
	roleCodes := make([]string, 0, len(roles))
	roleIDs := make([]int64, 0, len(roles))
	for _, r := range roles {
		roleBriefs = append(roleBriefs, types.RoleBrief{ID: r.ID, Name: r.Name, Code: r.Code})
		roleCodes = append(roleCodes, r.Code)
		roleIDs = append(roleIDs, r.ID)
	}

	// 菜单
	menus, err := l.getRoleMenus(roleIDs)
	if err != nil {
		return nil, err
	}

	// 权限
	perms, err := l.getRolePermissions(roleIDs)
	if err != nil {
		return nil, err
	}

	// 可管理的 App 范围（P3，见根目录 docs/开发任务清单.md）
	appScopes, err := l.getRoleAppScopes(roleIDs)
	if err != nil {
		return nil, err
	}

	return &types.ProfileResp{
		User: types.UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Phone:    user.Phone,
			Email:    user.Email,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Status:   user.Status,
			Roles:    roleCodes,
		},
		Menus:       menus,
		Permissions: perms,
		Roles:       roleBriefs,
		AppScopes:   appScopes,
	}, nil
}

func (l *AuthLogic) ChangePassword(req *types.ChangePasswordReq) (*commontypes.Resp, error) {
	userCtx, ok := auth.GetUserContext(l.ctx)
	if !ok {
		return nil, NewLogicError(401, "未登录")
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		return nil, NewLogicError(400, "旧密码和新密码不能为空")
	}

	var user model.SysUser
	if err := l.svcCtx.DB.First(&user, userCtx.UserID).Error; err != nil {
		return nil, err
	}

	if !utils.VerifyPassword(req.OldPassword, user.PasswordHash) {
		return nil, NewLogicError(400, "旧密码错误")
	}

	hash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}

	if err := l.svcCtx.DB.Model(&user).Update("password_hash", hash).Error; err != nil {
		return nil, err
	}

	return commontypes.Success(nil), nil
}

func (l *AuthLogic) getRoleMenus(roleIDs []int64) ([]types.MenuTree, error) {
	if len(roleIDs) == 0 {
		return []types.MenuTree{}, nil
	}

	var menuIDs []int64
	if err := l.svcCtx.DB.Model(&model.SysRoleMenu{}).Where("role_id IN ?", roleIDs).Pluck("menu_id", &menuIDs).Error; err != nil {
		return nil, err
	}

	var menus []model.SysMenu
	if err := l.svcCtx.DB.Where("id IN ? AND status = ?", menuIDs, 1).Order("sort ASC, id ASC").Find(&menus).Error; err != nil {
		return nil, err
	}

	return buildMenuTree(menus, 0), nil
}

// getRoleAppScopes 返回这些角色能管理的 app_id 列表；只要其中一个角色带
// "*"，就直接返回 ["*"]（表示不限）。跟 getRoleMenus/getRolePermissions
// 一样的写法：手动查关联表，不走 GORM Association API。
func (l *AuthLogic) RoleAppScopes(roleIDs []int64) ([]string, error) {
	return l.getRoleAppScopes(roleIDs)
}

func (l *AuthLogic) getRoleAppScopes(roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	var appIDs []string
	if err := l.svcCtx.DB.Model(&model.SysRoleApp{}).Where("role_id IN ?", roleIDs).
		Distinct().Pluck("app_id", &appIDs).Error; err != nil {
		return nil, err
	}

	for _, id := range appIDs {
		if id == "*" {
			return []string{"*"}, nil
		}
	}
	return appIDs, nil
}

func (l *AuthLogic) getRolePermissions(roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	var permIDs []int64
	if err := l.svcCtx.DB.Model(&model.SysRolePermission{}).Where("role_id IN ?", roleIDs).Pluck("permission_id", &permIDs).Error; err != nil {
		return nil, err
	}

	var codes []string
	if err := l.svcCtx.DB.Model(&model.SysPermission{}).Where("id IN ? AND status = ?", permIDs, 1).Pluck("code", &codes).Error; err != nil {
		return nil, err
	}

	return codes, nil
}

func buildMenuTree(menus []model.SysMenu, parentID int64) []types.MenuTree {
	var tree []types.MenuTree
	for _, m := range menus {
		if m.ParentID != parentID {
			continue
		}
		tree = append(tree, types.MenuTree{
			ID:        m.ID,
			ParentID:  m.ParentID,
			Name:      m.Name,
			Title:     m.Title,
			Path:      m.Path,
			Component: m.Component,
			Icon:      m.Icon,
			Type:      m.Type,
			Sort:      m.Sort,
			Visible:   m.Visible,
			Status:    m.Status,
			Perms:     m.Perms,
			Children:  buildMenuTree(menus, m.ID),
		})
	}
	return tree
}
