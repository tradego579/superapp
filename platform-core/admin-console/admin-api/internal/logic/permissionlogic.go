package logic

import (
	"context"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type PermissionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PermissionLogic {
	return &PermissionLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *PermissionLogic) List(req *types.PermissionListReq) (*types.PermissionListResp, error) {
	db := l.svcCtx.DB.Model(&model.SysPermission{})
	if req.Keyword != "" {
		db = db.Where("name LIKE ? OR code LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Type != nil {
		db = db.Where("type = ?", *req.Type)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var perms []model.SysPermission
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&perms).Error; err != nil {
		return nil, err
	}

	list := make([]types.PermissionInfo, 0, len(perms))
	for _, p := range perms {
		list = append(list, types.PermissionInfo{
			ID:        p.ID,
			Name:      p.Name,
			Code:      p.Code,
			Resource:  p.Resource,
			Method:    p.Method,
			Type:      p.Type,
			Status:    p.Status,
			CreatedAt: p.CreatedAt,
		})
	}

	return &types.PermissionListResp{List: list, Total: total}, nil
}

func (l *PermissionLogic) Create(req *types.PermissionCreateReq) (*types.PermissionInfo, error) {
	if req.Name == "" || req.Code == "" {
		return nil, NewLogicError(400, "权限名称和编码不能为空")
	}

	var exists model.SysPermission
	if err := l.svcCtx.DB.Where("code = ?", req.Code).First(&exists).Error; err == nil {
		return nil, NewLogicError(400, "权限编码已存在")
	} else if !IsNotFound(err) {
		return nil, err
	}

	perm := model.SysPermission{
		Name:     req.Name,
		Code:     req.Code,
		Resource: req.Resource,
		Method:   req.Method,
		Type:     req.Type,
		Status:   req.Status,
	}
	if err := l.svcCtx.DB.Create(&perm).Error; err != nil {
		return nil, err
	}

	return &types.PermissionInfo{
		ID:        perm.ID,
		Name:      perm.Name,
		Code:      perm.Code,
		Resource:  perm.Resource,
		Method:    perm.Method,
		Type:      perm.Type,
		Status:    perm.Status,
		CreatedAt: perm.CreatedAt,
	}, nil
}

func (l *PermissionLogic) Update(req *types.PermissionUpdateReq) (*types.PermissionInfo, error) {
	var perm model.SysPermission
	if err := l.svcCtx.DB.First(&perm, req.ID).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"name":     req.Name,
		"code":     req.Code,
		"resource": req.Resource,
		"method":   req.Method,
		"type":     req.Type,
		"status":   req.Status,
	}
	if err := l.svcCtx.DB.Model(&perm).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &types.PermissionInfo{
		ID:        perm.ID,
		Name:      req.Name,
		Code:      req.Code,
		Resource:  req.Resource,
		Method:    req.Method,
		Type:      req.Type,
		Status:    req.Status,
		CreatedAt: perm.CreatedAt,
	}, nil
}

func (l *PermissionLogic) Delete(id int64) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Delete(&model.SysPermission{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}
