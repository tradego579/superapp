package payment

import (
	"context"
	"fmt"
	"time"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/google/uuid"
)

type ReconciliationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReconciliationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReconciliationLogic {
	return &ReconciliationLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *ReconciliationLogic) List(req *types.PayReconciliationListReq) (*types.PayReconciliationListResp, error) {
	db := l.svcCtx.DB.Model(&model.PayReconciliation{})
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PayReconciliation
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PayReconciliationInfo, 0, len(list))
	for _, r := range list {
		name := ""
		if r.ChannelID > 0 {
			var ch model.PayChannel
			if err := l.svcCtx.DB.First(&ch, r.ChannelID).Error; err == nil {
				name = ch.Name
			}
		}
		items = append(items, types.PayReconciliationInfo{
			ID:             r.ID,
			ChannelID:      r.ChannelID,
			ChannelName:    name,
			ReconcileDate:  r.ReconcileDate.Format("2006-01-02"),
			TotalCount:     r.TotalCount,
			TotalAmount:    r.TotalAmount,
			MatchedCount:   r.MatchedCount,
			UnmatchedCount: r.UnmatchedCount,
			Status:         r.Status,
			FileURL:        r.FileURL,
			CreatedAt:      r.CreatedAt,
		})
	}

	return &types.PayReconciliationListResp{List: items, Total: total}, nil
}

func (l *ReconciliationLogic) Create(req *types.PayReconciliationCreateReq) (*types.PayReconciliationInfo, error) {
	var channel model.PayChannel
	if err := l.svcCtx.DB.First(&channel, req.ChannelID).Error; err != nil {
		return nil, err
	}

	date, err := time.Parse("2006-01-02", req.ReconcileDate)
	if err != nil {
		return nil, logic.NewLogicError(400, "对账日期格式错误")
	}

	start := date
	end := date.Add(24 * time.Hour)

	var txs []model.PayTransaction
	if err := l.svcCtx.DB.Where("channel_id = ? AND paid_at >= ? AND paid_at < ? AND status = ?", channel.ID, start, end, "success").Find(&txs).Error; err != nil {
		return nil, err
	}

	totalAmount := 0.0
	for _, t := range txs {
		totalAmount += t.Amount
	}

	rec := model.PayReconciliation{
		ChannelID:      channel.ID,
		ReconcileDate:  date,
		TotalCount:     len(txs),
		TotalAmount:    totalAmount,
		MatchedCount:   len(txs),
		UnmatchedCount: 0,
		Status:         "completed",
		FileURL:        fmt.Sprintf("/uploads/reconciliations/%s_%s.csv", channel.Code, req.ReconcileDate),
	}
	if err := l.svcCtx.DB.Create(&rec).Error; err != nil {
		return nil, err
	}

	return &types.PayReconciliationInfo{
		ID:             rec.ID,
		ChannelID:      rec.ChannelID,
		ChannelName:    channel.Name,
		ReconcileDate:  rec.ReconcileDate.Format("2006-01-02"),
		TotalCount:     rec.TotalCount,
		TotalAmount:    rec.TotalAmount,
		MatchedCount:   rec.MatchedCount,
		UnmatchedCount: rec.UnmatchedCount,
		Status:         rec.Status,
		FileURL:        rec.FileURL,
		CreatedAt:      rec.CreatedAt,
	}, nil
}

func (l *ReconciliationLogic) Download(id int64) (string, []byte, error) {
	var rec model.PayReconciliation
	if err := l.svcCtx.DB.First(&rec, id).Error; err != nil {
		return "", nil, err
	}

	filename := fmt.Sprintf("%s_%s_reconciliation.csv", rec.ReconcileDate.Format("20060102"), uuid.New().String()[:8])
	content := fmt.Sprintf("对账日期,%s\n渠道ID,%d\n交易笔数,%d\n交易金额,%.2f\n匹配笔数,%d\n未匹配笔数,%d\n",
		rec.ReconcileDate.Format("2006-01-02"),
		rec.ChannelID,
		rec.TotalCount,
		rec.TotalAmount,
		rec.MatchedCount,
		rec.UnmatchedCount,
	)
	return filename, []byte(content), nil
}

func (l *ReconciliationLogic) Delete(id int64) (*commontypes.Resp, error) {
	if err := l.svcCtx.DB.Delete(&model.PayReconciliation{}, id).Error; err != nil {
		return nil, err
	}
	return commontypes.Success(nil), nil
}
