package payment

import (
	"context"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type ChannelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChannelLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChannelLogic {
	return &ChannelLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *ChannelLogic) List(req *types.PayChannelListReq) (*types.PayChannelListResp, error) {
	db := l.svcCtx.DB.Model(&model.PayChannel{})
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}
	if req.Keyword != "" {
		db = db.Where("name LIKE ? OR code LIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PayChannel
	if err := db.Order("sort ASC, id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PayChannelInfo, 0, len(list))
	for _, c := range list {
		items = append(items, types.PayChannelInfo{
			ID:          c.ID,
			Name:        c.Name,
			Code:        c.Code,
			ChannelType: c.ChannelType,
			Config:      c.Config,
			FeeRate:     c.FeeRate,
			Status:      c.Status,
			Sort:        c.Sort,
			CreatedAt:   c.CreatedAt,
		})
	}

	return &types.PayChannelListResp{List: items, Total: total}, nil
}

func (l *ChannelLogic) Create(req *types.PayChannelCreateReq) (*types.PayChannelInfo, error) {
	ch := model.PayChannel{
		Name:        req.Name,
		Code:        req.Code,
		ChannelType: req.ChannelType,
		Config:      req.Config,
		FeeRate:     req.FeeRate,
		Status:      req.Status,
		Sort:        req.Sort,
	}
	if err := l.svcCtx.DB.Create(&ch).Error; err != nil {
		return nil, err
	}
	return &types.PayChannelInfo{
		ID:          ch.ID,
		Name:        ch.Name,
		Code:        ch.Code,
		ChannelType: ch.ChannelType,
		Config:      ch.Config,
		FeeRate:     ch.FeeRate,
		Status:      ch.Status,
		Sort:        ch.Sort,
		CreatedAt:   ch.CreatedAt,
	}, nil
}

func (l *ChannelLogic) Update(req *types.PayChannelUpdateReq) (*types.PayChannelInfo, error) {
	var ch model.PayChannel
	if err := l.svcCtx.DB.First(&ch, req.ID).Error; err != nil {
		return nil, err
	}
	if req.Name != "" {
		ch.Name = req.Name
	}
	if req.Code != "" {
		ch.Code = req.Code
	}
	if req.ChannelType != "" {
		ch.ChannelType = req.ChannelType
	}
	if req.Config != "" {
		ch.Config = req.Config
	}
	ch.FeeRate = req.FeeRate
	ch.Sort = req.Sort
	if err := l.svcCtx.DB.Save(&ch).Error; err != nil {
		return nil, err
	}
	return &types.PayChannelInfo{
		ID:          ch.ID,
		Name:        ch.Name,
		Code:        ch.Code,
		ChannelType: ch.ChannelType,
		Config:      ch.Config,
		FeeRate:     ch.FeeRate,
		Status:      ch.Status,
		Sort:        ch.Sort,
		CreatedAt:   ch.CreatedAt,
	}, nil
}

func (l *ChannelLogic) Delete(id int64) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Delete(&model.PayChannel{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}

func (l *ChannelLogic) UpdateStatus(req *types.PayChannelStatusReq) (*types.PayChannelInfo, error) {
	var ch model.PayChannel
	if err := l.svcCtx.DB.First(&ch, req.ID).Error; err != nil {
		return nil, err
	}
	ch.Status = req.Status
	if err := l.svcCtx.DB.Save(&ch).Error; err != nil {
		return nil, err
	}
	return &types.PayChannelInfo{
		ID:          ch.ID,
		Name:        ch.Name,
		Code:        ch.Code,
		ChannelType: ch.ChannelType,
		Config:      ch.Config,
		FeeRate:     ch.FeeRate,
		Status:      ch.Status,
		Sort:        ch.Sort,
		CreatedAt:   ch.CreatedAt,
	}, nil
}
