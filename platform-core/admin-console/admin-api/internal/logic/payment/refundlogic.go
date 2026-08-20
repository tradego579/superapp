package payment

import (
	"context"
	"time"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/lumen/superapp-shared-go/pkg-auth"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type RefundLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRefundLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefundLogic {
	return &RefundLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *RefundLogic) List(req *types.PayRefundListReq) (*types.PayRefundListResp, error) {
	db := l.svcCtx.DB.Model(&model.PayRefund{})
	if req.TransactionNo != "" {
		db = db.Where("transaction_no LIKE ?", "%"+req.TransactionNo+"%")
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PayRefund
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PayRefundInfo, 0, len(list))
	for _, r := range list {
		items = append(items, types.PayRefundInfo{
			ID:            r.ID,
			RefundNo:      r.RefundNo,
			TransactionNo: r.TransactionNo,
			OrderNo:       r.OrderNo,
			Amount:        r.Amount,
			Reason:        r.Reason,
			Status:        r.Status,
			OperatorID:    r.OperatorID,
			ApprovedAt:    r.ApprovedAt,
			CompletedAt:   r.CompletedAt,
			CreatedAt:     r.CreatedAt,
		})
	}
	return &types.PayRefundListResp{List: items, Total: total}, nil
}

func (l *RefundLogic) Approve(id int64) (*types.PayRefundInfo, error) {
	refund, err := l.get(id)
	if err != nil {
		return nil, err
	}
	if refund.Status != "pending" {
		return nil, logic.NewLogicError(400, "仅待审核退款可申请审核")
	}
	now := time.Now()
	refund.Status = "approved"
	refund.ApprovedAt = &now
	if err := l.svcCtx.DB.Save(&refund).Error; err != nil {
		return nil, err
	}
	return l.toInfo(refund), nil
}

func (l *RefundLogic) Reject(id int64) (*types.PayRefundInfo, error) {
	refund, err := l.get(id)
	if err != nil {
		return nil, err
	}
	if refund.Status != "pending" && refund.Status != "approved" {
		return nil, logic.NewLogicError(400, "当前状态不允许驳回")
	}
	refund.Status = "rejected"
	if err := l.svcCtx.DB.Save(&refund).Error; err != nil {
		return nil, err
	}

	// 回滚交易状态
	var tx model.PayTransaction
	if err := l.svcCtx.DB.Where("transaction_no = ?", refund.TransactionNo).First(&tx).Error; err == nil && tx.Status == "refunded" {
		l.svcCtx.DB.Model(&tx).Update("status", "success")
	}

	return l.toInfo(refund), nil
}

func (l *RefundLogic) Execute(id int64) (*types.PayRefundInfo, error) {
	refund, err := l.get(id)
	if err != nil {
		return nil, err
	}
	if refund.Status != "approved" {
		return nil, logic.NewLogicError(400, "仅已审核退款可执行")
	}
	now := time.Now()
	refund.Status = "success"
	refund.CompletedAt = &now

	opID := int64(0)
	if u, ok := auth.GetUserContext(l.ctx); ok {
		opID = u.UserID
	}
	refund.OperatorID = opID

	if err := l.svcCtx.DB.Save(&refund).Error; err != nil {
		return nil, err
	}
	return l.toInfo(refund), nil
}

func (l *RefundLogic) get(id int64) (model.PayRefund, error) {
	var r model.PayRefund
	err := l.svcCtx.DB.First(&r, id).Error
	return r, err
}

func (l *RefundLogic) toInfo(r model.PayRefund) *types.PayRefundInfo {
	return &types.PayRefundInfo{
		ID:            r.ID,
		RefundNo:      r.RefundNo,
		TransactionNo: r.TransactionNo,
		OrderNo:       r.OrderNo,
		Amount:        r.Amount,
		Reason:        r.Reason,
		Status:        r.Status,
		OperatorID:    r.OperatorID,
		ApprovedAt:    r.ApprovedAt,
		CompletedAt:   r.CompletedAt,
		CreatedAt:     r.CreatedAt,
	}
}
