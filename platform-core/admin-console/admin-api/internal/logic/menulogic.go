package logic

import (
	"context"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type MenuLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MenuLogic {
	return &MenuLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *MenuLogic) Tree() ([]types.MenuTree, error) {
	var menus []model.SysMenu
	if err := l.svcCtx.DB.Order("sort ASC, id ASC").Find(&menus).Error; err != nil {
		return nil, err
	}
	return buildMenuTreeFromModel(menus, 0), nil
}

func buildMenuTreeFromModel(menus []model.SysMenu, parentID int64) []types.MenuTree {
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
			Children:  buildMenuTreeFromModel(menus, m.ID),
		})
	}
	return tree
}

func (l *MenuLogic) Create(req *types.MenuCreateReq) (*types.MenuTree, error) {
	menu := model.SysMenu{
		ParentID:  req.ParentID,
		Name:      req.Name,
		Title:     req.Title,
		Path:      req.Path,
		Component: req.Component,
		Icon:      req.Icon,
		Type:      req.Type,
		Sort:      req.Sort,
		Visible:   req.Visible,
		Status:    req.Status,
		Perms:     req.Perms,
	}
	if err := l.svcCtx.DB.Create(&menu).Error; err != nil {
		return nil, err
	}

	return &types.MenuTree{
		ID:        menu.ID,
		ParentID:  menu.ParentID,
		Name:      menu.Name,
		Title:     menu.Title,
		Path:      menu.Path,
		Component: menu.Component,
		Icon:      menu.Icon,
		Type:      menu.Type,
		Sort:      menu.Sort,
		Visible:   menu.Visible,
		Status:    menu.Status,
		Perms:     menu.Perms,
	}, nil
}

func (l *MenuLogic) Update(req *types.MenuUpdateReq) (*types.MenuTree, error) {
	var menu model.SysMenu
	if err := l.svcCtx.DB.First(&menu, req.ID).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"parent_id": req.ParentID,
		"name":      req.Name,
		"title":     req.Title,
		"path":      req.Path,
		"component": req.Component,
		"icon":      req.Icon,
		"type":      req.Type,
		"sort":      req.Sort,
		"visible":   req.Visible,
		"status":    req.Status,
		"perms":     req.Perms,
	}
	if err := l.svcCtx.DB.Model(&menu).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &types.MenuTree{
		ID:        menu.ID,
		ParentID:  req.ParentID,
		Name:      req.Name,
		Title:     req.Title,
		Path:      req.Path,
		Component: req.Component,
		Icon:      req.Icon,
		Type:      req.Type,
		Sort:      req.Sort,
		Visible:   req.Visible,
		Status:    req.Status,
		Perms:     req.Perms,
	}, nil
}

func (l *MenuLogic) Delete(id int64) (*commontypes.Resp, error) {
	var count int64
	if err := l.svcCtx.DB.Model(&model.SysMenu{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, NewLogicError(400, "请先删除子菜单")
	}

	if err := l.svcCtx.DB.Delete(&model.SysMenu{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}
