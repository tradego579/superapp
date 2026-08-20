package payment

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

const (
	// defaultFeeRate 渠道缺省手续费率（小数口径，0.006 = 0.6%）
	defaultFeeRate = 0.006
	// defaultTaxRate 缺省增值税率（小数口径，0.06 = 6%），与服务配置 Payment.TaxRate 默认值一致
	defaultTaxRate = 0.06
)

type SettlementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSettlementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SettlementLogic {
	return &SettlementLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *SettlementLogic) List(req *types.PaySettlementListReq) (*types.PaySettlementListResp, error) {
	db := l.svcCtx.DB.Model(&model.PaySettlement{})
	if req.BatchNo != "" {
		db = db.Where("batch_no LIKE ?", "%"+req.BatchNo+"%")
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PaySettlement
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PaySettlementInfo, 0, len(list))
	for _, s := range list {
		items = append(items, types.PaySettlementInfo{
			ID:          s.ID,
			BatchNo:     s.BatchNo,
			TotalAmount: s.TotalAmount,
			TotalCount:  s.TotalCount,
			Status:      s.Status,
			SettledAt:   s.SettledAt,
			CreatedAt:   s.CreatedAt,
		})
	}
	return &types.PaySettlementListResp{List: items, Total: total}, nil
}

func (l *SettlementLogic) Create(req *types.PaySettlementCreateReq) (*types.PaySettlementInfo, error) {
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, logic.NewLogicError(400, "开始日期格式错误")
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, logic.NewLogicError(400, "结束日期格式错误")
	}
	end = end.Add(24 * time.Hour)

	var txs []model.PayTransaction
	if err := l.svcCtx.DB.Where("status = ? AND paid_at >= ? AND paid_at < ?", "success", start, end).Find(&txs).Error; err != nil {
		return nil, err
	}
	if len(txs) == 0 {
		return nil, logic.NewLogicError(400, "该时间段无可结算交易")
	}

	// 预加载渠道费率：pay_channels.fee_rate 为小数口径（0.006 = 0.6%，见 admin-ui 渠道管理页展示 feeRate*100%）
	feeRates := l.loadChannelFeeRates(txs)
	// 税率口径：对扣费后金额（交易额 - 渠道手续费）计提，取服务配置 Payment.TaxRate（默认 0.06 = 6%）
	taxRate := l.svcCtx.Config.Payment.TaxRate
	if taxRate <= 0 {
		taxRate = defaultTaxRate
	}

	batchNo := fmt.Sprintf("STL%s%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:8]))
	var totalAmount float64
	details := make([]model.PaySettlementDetail, 0, len(txs))
	for _, t := range txs {
		fee := round(t.Amount*feeRates[l.channelKey(t)], 2)
		tax := round((t.Amount-fee)*taxRate, 2)
		totalAmount += t.Amount
		details = append(details, model.PaySettlementDetail{
			TransactionNo: t.TransactionNo,
			MerchantID:    t.UserID,
			Amount:        t.Amount,
			Fee:           fee,
			Tax:           tax,
			Status:        "pending",
		})
	}

	settlement := model.PaySettlement{
		BatchNo:     batchNo,
		TotalAmount: totalAmount,
		TotalCount:  len(txs),
		Status:      "pending",
	}
	if err := l.svcCtx.DB.Create(&settlement).Error; err != nil {
		return nil, err
	}
	for i := range details {
		details[i].SettlementID = settlement.ID
	}
	if err := l.svcCtx.DB.Create(&details).Error; err != nil {
		return nil, err
	}

	return &types.PaySettlementInfo{
		ID:          settlement.ID,
		BatchNo:     settlement.BatchNo,
		TotalAmount: settlement.TotalAmount,
		TotalCount:  settlement.TotalCount,
		Status:      settlement.Status,
		CreatedAt:   settlement.CreatedAt,
	}, nil
}

func (l *SettlementLogic) Execute(id int64) (*types.PaySettlementInfo, error) {
	var s model.PaySettlement
	if err := l.svcCtx.DB.First(&s, id).Error; err != nil {
		return nil, err
	}
	if s.Status != "pending" {
		return nil, logic.NewLogicError(400, "仅待处理结算可执行")
	}
	now := time.Now()
	s.Status = "completed"
	s.SettledAt = &now
	if err := l.svcCtx.DB.Save(&s).Error; err != nil {
		return nil, err
	}
	l.svcCtx.DB.Model(&model.PaySettlementDetail{}).Where("settlement_id = ?", s.ID).Update("status", "completed")
	return &types.PaySettlementInfo{
		ID:          s.ID,
		BatchNo:     s.BatchNo,
		TotalAmount: s.TotalAmount,
		TotalCount:  s.TotalCount,
		Status:      s.Status,
		SettledAt:   s.SettledAt,
		CreatedAt:   s.CreatedAt,
	}, nil
}

func (l *SettlementLogic) Details(id int64) (*types.PaySettlementDetailsResp, error) {
	var details []model.PaySettlementDetail
	if err := l.svcCtx.DB.Where("settlement_id = ?", id).Find(&details).Error; err != nil {
		return nil, err
	}
	items := make([]types.PaySettlementDetailInfo, 0, len(details))
	for _, d := range details {
		items = append(items, types.PaySettlementDetailInfo{
			ID:            d.ID,
			SettlementID:  d.SettlementID,
			TransactionNo: d.TransactionNo,
			MerchantID:    d.MerchantID,
			Amount:        d.Amount,
			Fee:           d.Fee,
			Tax:           d.Tax,
			Status:        d.Status,
			CreatedAt:     d.CreatedAt,
		})
	}
	return &types.PaySettlementDetailsResp{Details: items, Total: int64(len(items))}, nil
}

// channelKey 返回交易所属渠道的标识，优先 ChannelID，其次 ChannelCode
func (l *SettlementLogic) channelKey(t model.PayTransaction) string {
	if t.ChannelID > 0 {
		return fmt.Sprintf("id:%d", t.ChannelID)
	}
	return "code:" + t.ChannelCode
}

// loadChannelFeeRates 批量查询交易所涉渠道的 fee_rate；
// 渠道不存在或 fee_rate <= 0 时回退默认费率 defaultFeeRate 并打日志（每个渠道只记一次）
func (l *SettlementLogic) loadChannelFeeRates(txs []model.PayTransaction) map[string]float64 {
	var channelIDs []int64
	var channelCodes []string
	seenID := make(map[int64]bool)
	seenCode := make(map[string]bool)
	for _, t := range txs {
		if t.ChannelID > 0 && !seenID[t.ChannelID] {
			seenID[t.ChannelID] = true
			channelIDs = append(channelIDs, t.ChannelID)
		}
		if t.ChannelCode != "" && !seenCode[t.ChannelCode] {
			seenCode[t.ChannelCode] = true
			channelCodes = append(channelCodes, t.ChannelCode)
		}
	}

	var channels []model.PayChannel
	if len(channelIDs) > 0 || len(channelCodes) > 0 {
		l.svcCtx.DB.Where("id IN ? OR code IN ?", channelIDs, channelCodes).Find(&channels)
	}
	rateByID := make(map[int64]float64, len(channels))
	rateByCode := make(map[string]float64, len(channels))
	for _, c := range channels {
		rateByID[c.ID] = c.FeeRate
		rateByCode[c.Code] = c.FeeRate
	}

	logger := logx.WithContext(l.ctx)
	rates := make(map[string]float64, len(txs))
	for _, t := range txs {
		key := l.channelKey(t)
		if _, ok := rates[key]; ok {
			continue
		}
		rate, ok := rateByID[t.ChannelID]
		if !ok && t.ChannelCode != "" {
			rate, ok = rateByCode[t.ChannelCode]
		}
		if !ok || rate <= 0 {
			logger.Infof("settlement: channel(id=%d, code=%s) fee_rate missing or invalid, fallback to default %.4f",
				t.ChannelID, t.ChannelCode, defaultFeeRate)
			rate = defaultFeeRate
		}
		rates[key] = rate
	}
	return rates
}

func round(val float64, precision int) float64 {
	p := 1.0
	for i := 0; i < precision; i++ {
		p *= 10
	}
	return float64(int64(val*p+0.5)) / p
}
