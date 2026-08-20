package logic

import (
	"context"
	"strings"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type RoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleLogic {
	return &RoleLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *RoleLogic) List(req *types.RoleListReq) (*types.RoleListResp, error) {
	db := l.svcCtx.DB.Model(&model.SysRole{})
	if req.Keyword != "" {
		db = db.Where("name LIKE ? OR code LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var roles []model.SysRole
	if err := db.Order("sort ASC, id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&roles).Error; err != nil {
		return nil, err
	}

	list := make([]types.RoleInfo, 0, len(roles))
	for _, r := range roles {
		menuIDs, _ := l.getRoleMenuIDs(r.ID)
		permIDs, _ := l.getRolePermissionIDs(r.ID)
		appIDs, _ := l.getRoleAppIDs(r.ID)
		list = append(list, types.RoleInfo{
			ID:            r.ID,
			Name:          r.Name,
			Code:          r.Code,
			Status:        r.Status,
			Sort:          r.Sort,
			Memo:          r.Memo,
			MenuIDs:       menuIDs,
			PermissionIDs: permIDs,
			AppIDs:        appIDs,
		})
	}

	return &types.RoleListResp{List: list, Total: total}, nil
}

func (l *RoleLogic) Create(req *types.RoleCreateReq) (*types.RoleInfo, error) {
	if req.Name == "" || req.Code == "" {
		return nil, NewLogicError(400, "角色名称和编码不能为空")
	}

	var exists model.SysRole
	if err := l.svcCtx.DB.Where("code = ?", req.Code).First(&exists).Error; err == nil {
		return nil, NewLogicError(400, "角色编码已存在")
	} else if !IsNotFound(err) {
		return nil, err
	}

	role := model.SysRole{
		Name:   req.Name,
		Code:   req.Code,
		Status: req.Status,
		Sort:   req.Sort,
		Memo:   req.Memo,
	}
	if err := l.svcCtx.DB.Create(&role).Error; err != nil {
		return nil, err
	}

	return &types.RoleInfo{
		ID:     role.ID,
		Name:   role.Name,
		Code:   role.Code,
		Status: role.Status,
		Sort:   role.Sort,
		Memo:   role.Memo,
	}, nil
}

func (l *RoleLogic) Update(req *types.RoleUpdateReq) (*types.RoleInfo, error) {
	var role model.SysRole
	if err := l.svcCtx.DB.First(&role, req.ID).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Code != "" {
		updates["code"] = req.Code
	}
	updates["status"] = req.Status
	updates["sort"] = req.Sort
	updates["memo"] = req.Memo

	if err := l.svcCtx.DB.Model(&role).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &types.RoleInfo{
		ID:     role.ID,
		Name:   role.Name,
		Code:   role.Code,
		Status: req.Status,
		Sort:   req.Sort,
		Memo:   req.Memo,
	}, nil
}

func (l *RoleLogic) Delete(id int64) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Delete(&model.SysRole{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}

func (l *RoleLogic) AssignMenus(req *types.AssignRoleMenusReq) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Where("role_id = ?", req.ID).Delete(&model.SysRoleMenu{}).Error; err != nil {
		return nil, err
	}
	for _, mid := range req.MenuIDs {
		if err := l.svcCtx.DB.Create(&model.SysRoleMenu{RoleID: req.ID, MenuID: mid}).Error; err != nil {
			return nil, err
		}
	}
	return commontypes.Success(nil), nil
}

func (l *RoleLogic) getRoleMenuIDs(roleID int64) ([]int64, error) {
	var ids []int64
	if err := l.svcCtx.DB.Model(&model.SysRoleMenu{}).Where("role_id = ?", roleID).Pluck("menu_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (l *RoleLogic) getRolePermissionIDs(roleID int64) ([]int64, error) {
	var ids []int64
	if err := l.svcCtx.DB.Model(&model.SysRolePermission{}).Where("role_id = ?", roleID).Pluck("permission_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (l *RoleLogic) AssignPermissions(req *types.AssignRolePermissionsReq) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Where("role_id = ?", req.ID).Delete(&model.SysRolePermission{}).Error; err != nil {
		return nil, err
	}
	for _, pid := range req.PermissionIDs {
		if err := l.svcCtx.DB.Create(&model.SysRolePermission{RoleID: req.ID, PermissionID: pid}).Error; err != nil {
			return nil, err
		}
	}
	return commontypes.Success(nil), nil
}

func (l *RoleLogic) getRoleAppIDs(roleID int64) ([]string, error) {
	var ids []string
	if err := l.svcCtx.DB.Model(&model.SysRoleApp{}).Where("role_id = ?", roleID).Pluck("app_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (l *RoleLogic) AssignApps(req *types.AssignRoleAppsReq) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Where("role_id = ?", req.ID).Delete(&model.SysRoleApp{}).Error; err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, id := range req.AppIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if err := l.svcCtx.DB.Create(&model.SysRoleApp{RoleID: req.ID, AppID: id}).Error; err != nil {
			return nil, err
		}
		if id == "*" {
			break
		}
	}
	return commontypes.Success(nil), nil
}
