package logic

import (
	"context"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/utils"
)

type UserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLogic {
	return &UserLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *UserLogic) List(req *types.UserListReq) (*types.UserListResp, error) {
	db := l.svcCtx.DB.Model(&model.SysUser{})
	if req.Keyword != "" {
		db = db.Where("username LIKE ? OR nickname LIKE ? OR phone LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var users []model.SysUser
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&users).Error; err != nil {
		return nil, err
	}

	list := make([]types.UserInfo, 0, len(users))
	for _, u := range users {
		list = append(list, types.UserInfo{
			ID:        u.ID,
			Username:  u.Username,
			Phone:     u.Phone,
			Email:     u.Email,
			Nickname:  u.Nickname,
			Avatar:    u.Avatar,
			Status:    u.Status,
			CreatedAt: u.CreatedAt,
		})
	}

	return &types.UserListResp{List: list, Total: total}, nil
}

func (l *UserLogic) Create(req *types.UserCreateReq) (*types.UserInfo, error) {
	if req.Username == "" || req.Password == "" {
		return nil, NewLogicError(400, "用户名和密码不能为空")
	}

	var exists model.SysUser
	if err := l.svcCtx.DB.Where("username = ?", req.Username).First(&exists).Error; err == nil {
		return nil, NewLogicError(400, "用户名已存在")
	} else if !IsNotFound(err) {
		return nil, err
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := model.SysUser{
		Username:     req.Username,
		PasswordHash: hash,
		Phone:        req.Phone,
		Email:        req.Email,
		Nickname:     req.Nickname,
		Status:       req.Status,
	}
	if err := l.svcCtx.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	if len(req.RoleIDs) > 0 {
		for _, rid := range req.RoleIDs {
			l.svcCtx.DB.Create(&model.SysUserRole{UserID: user.ID, RoleID: rid})
		}
	}

	return &types.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Phone:    user.Phone,
		Email:    user.Email,
		Nickname: user.Nickname,
		Status:   user.Status,
	}, nil
}

func (l *UserLogic) Update(req *types.UserUpdateReq) (*types.UserInfo, error) {
	var user model.SysUser
	if err := l.svcCtx.DB.First(&user, req.ID).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"phone":    req.Phone,
		"email":    req.Email,
		"nickname": req.Nickname,
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if err := l.svcCtx.DB.Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}

	if len(req.RoleIDs) > 0 {
		l.svcCtx.DB.Where("user_id = ?", user.ID).Delete(&model.SysUserRole{})
		for _, rid := range req.RoleIDs {
			l.svcCtx.DB.Create(&model.SysUserRole{UserID: user.ID, RoleID: rid})
		}
	}

	status := user.Status
	if req.Status != nil {
		status = *req.Status
	}

	return &types.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Phone:    req.Phone,
		Email:    req.Email,
		Nickname: req.Nickname,
		Status:   status,
	}, nil
}

func (l *UserLogic) Delete(id int64) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Delete(&model.SysUser{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}

func (l *UserLogic) UpdateStatus(req *types.UserStatusReq) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Model(&model.SysUser{}).Where("id = ?", req.ID).Update("status", req.Status).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}

func (l *UserLogic) ResetPassword(req *types.ResetPasswordReq) (*commontypes.Resp, error) {
	if req.Password == "" {
		return nil, NewLogicError(400, "密码不能为空")
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.DB.Model(&model.SysUser{}).Where("id = ?", req.ID).Update("password_hash", hash).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}

func (l *UserLogic) AssignRoles(req *types.AssignUserRolesReq) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Where("user_id = ?", req.ID).Delete(&model.SysUserRole{}).Error; err != nil {
		return nil, err
	}
	for _, rid := range req.RoleIDs {
		if err := l.svcCtx.DB.Create(&model.SysUserRole{UserID: req.ID, RoleID: rid}).Error; err != nil {
			return nil, err
		}
	}
	return commontypes.Success(nil), nil
}
