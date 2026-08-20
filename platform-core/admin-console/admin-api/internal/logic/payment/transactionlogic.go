package payment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	medialogic "github.com/jishijipu/jishijipu-admin/admin-api/internal/logic/media"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment/alipay"
	pkgpay "github.com/jishijipu/jishijipu-admin/admin-api/pkg/payment"
	"gorm.io/gorm"
)

type TransactionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TransactionLogic {
	return &TransactionLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *TransactionLogic) List(req *types.PayTransactionListReq) (*types.PayTransactionListResp, error) {
	db := l.svcCtx.DB.Model(&model.PayTransaction{})
	if req.OrderNo != "" {
		db = db.Where("order_no LIKE ?", "%"+req.OrderNo+"%")
	}
	if req.TransactionNo != "" {
		db = db.Where("transaction_no LIKE ?", "%"+req.TransactionNo+"%")
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	if req.ChannelID != nil {
		db = db.Where("channel_id = ?", *req.ChannelID)
	}
	if req.AppID != "" {
		db = db.Where("app_id = ?", req.AppID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PayTransaction
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PayTransactionInfo, 0, len(list))
	for _, t := range list {
		items = append(items, l.toInfo(t))
	}
	return &types.PayTransactionListResp{List: items, Total: total}, nil
}

func (l *TransactionLogic) GetByNo(no string) (*types.PayTransactionInfo, error) {
	var t model.PayTransaction
	if err := l.svcCtx.DB.Where("transaction_no = ?", no).First(&t).Error; err != nil {
		return nil, err
	}
	info := l.toInfo(t)
	return &info, nil
}

func (l *TransactionLogic) Refund(req *types.PayTransactionRefundReq) (*types.PayRefundInfo, error) {
	var t model.PayTransaction
	if err := l.svcCtx.DB.Where("transaction_no = ?", req.TransactionNo).First(&t).Error; err != nil {
		return nil, err
	}
	if t.Status != "success" {
		return nil, logic.NewLogicError(400, "仅已支付订单可申请退款")
	}
	if req.Amount <= 0 || req.Amount > t.Amount {
		return nil, logic.NewLogicError(400, "退款金额无效")
	}

	refund := model.PayRefund{
		RefundNo:      l.generateNo("REF"),
		TransactionNo: t.TransactionNo,
		OrderNo:       t.OrderNo,
		Amount:        req.Amount,
		Reason:        req.Reason,
		Status:        "pending",
	}
	if err := l.svcCtx.DB.Create(&refund).Error; err != nil {
		return nil, err
	}

	l.svcCtx.DB.Model(&t).Update("status", "refunded")

	return &types.PayRefundInfo{
		ID:            refund.ID,
		RefundNo:      refund.RefundNo,
		TransactionNo: refund.TransactionNo,
		OrderNo:       refund.OrderNo,
		Amount:        refund.Amount,
		Reason:        refund.Reason,
		Status:        refund.Status,
		CreatedAt:     refund.CreatedAt,
	}, nil
}

func (l *TransactionLogic) SimulatePaymentSuccess(no string) error {
	var t model.PayTransaction
	if err := l.svcCtx.DB.Where("transaction_no = ?", no).First(&t).Error; err != nil {
		return err
	}
	if t.Status != "pending" {
		return logic.NewLogicError(400, "当前状态不允许模拟支付")
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":         "success",
		"paid_at":        &now,
		"third_party_no": "SIM-" + strings.ToUpper(uuid.New().String()[:12]),
	}
	return l.svcCtx.DB.Model(&t).Updates(updates).Error
}

func (l *TransactionLogic) ApplyNotify(result pkgpay.NotifyResult, payload string) error {
	if result.TransactionNo == "" {
		return nil
	}
	var t model.PayTransaction
	err := l.svcCtx.DB.Where("transaction_no = ? OR order_no = ?", result.TransactionNo, result.TransactionNo).First(&t).Error
	if err != nil {
		return nil
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":         result.Status,
		"third_party_no": result.ThirdPartyNo,
		"notify_payload": payload,
	}
	if result.Success {
		updates["paid_at"] = &now
		updates["status"] = "success"
	}
	if err := l.svcCtx.DB.Model(&t).Updates(updates).Error; err != nil {
		return err
	}
	if result.Success {
		l.fulfillPhotoVIP(t.OrderNo)
		_ = l.svcCtx.DB.First(&t, t.ID)
		medialogic.HandlePaymentSuccess(l.svcCtx.DB, l.svcCtx.Config, &t)
	}
	return nil
}

func (l *TransactionLogic) CreateFromInternal(req *types.InternalCreatePayReq) (*types.InternalCreatePayResp, error) {
	if req == nil || req.OrderNo == "" || req.Amount <= 0 {
		return nil, logic.NewLogicError(400, "订单号或金额无效")
	}
	channel := strings.TrimSpace(req.Channel)
	if channel == "" {
		channel = "alipay"
	}
	var ch model.PayChannel
	if err := l.svcCtx.DB.Where("code = ? AND status = 1", channel).First(&ch).Error; err != nil {
		return nil, logic.NewLogicError(400, "支付渠道不可用")
	}
	p, err := l.svcCtx.PaymentManager.Get(channel)
	if err != nil {
		return nil, logic.NewLogicError(400, err.Error())
	}

	var t model.PayTransaction
	err = l.svcCtx.DB.Where("order_no = ?", req.OrderNo).Order("id desc").First(&t).Error
	if err == nil && t.Status == "success" {
		return &types.InternalCreatePayResp{
			TransactionNo: t.TransactionNo,
			OrderNo:       t.OrderNo,
			Status:        "success",
			Amount:        t.Amount,
		}, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		appID := req.AppID
		if appID == "" {
			appID = "photo-idphoto"
		}
		t = model.PayTransaction{
			TransactionNo: req.OrderNo,
			ChannelID:     ch.ID,
			ChannelCode:   ch.Code,
			AppID:         appID,
			OrderNo:       req.OrderNo,
			UserID:        req.UserID,
			MediaLinkID:   req.MediaLinkID,
			MediaUid:      strings.TrimSpace(req.MediaUid),
			Amount:        req.Amount,
			FeeAmount:     roundFee(req.Amount * ch.FeeRate),
			Currency:      "CNY",
			PaymentMethod: "h5",
			Status:        "pending",
		}
		if err := l.svcCtx.DB.Create(&t).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	notifyURL := strings.TrimSpace(req.NotifyURL)
	if notifyURL == "" {
		if ch.ChannelType == "alipay" || ch.Code == "alipay" || ch.Code == "langzhijie" {
			cfg := alipay.ParseChannelConfig(ch.Config)
			notifyURL = strings.TrimSpace(cfg.NotifyURL)
		}
	}
	if notifyURL == "" {
		notifyURL = l.svcCtx.Config.Payment.Alipay.NotifyURL
	}
	resp, err := p.CreatePayment(l.ctx, pkgpay.CreatePaymentReq{
		OrderNo:       req.OrderNo,
		Amount:        req.Amount,
		Currency:      "CNY",
		PaymentMethod: "h5",
		Description:   req.Description,
		NotifyURL:     notifyURL,
	})
	if err != nil {
		return nil, logic.NewLogicError(500, err.Error())
	}
	return &types.InternalCreatePayResp{
		TransactionNo: firstNonEmpty(resp.TransactionNo, t.TransactionNo),
		OrderNo:       req.OrderNo,
		PayURL:        resp.PayURL,
		Status:        firstNonEmpty(resp.Status, t.Status),
		Amount:        req.Amount,
	}, nil
}

func (l *TransactionLogic) QueryAndRefresh(req *types.InternalQueryPayReq) (*types.InternalQueryPayResp, error) {
	orderNo := strings.TrimSpace(req.OrderNo)
	txNo := strings.TrimSpace(req.TransactionNo)
	if orderNo == "" && txNo == "" {
		return nil, logic.NewLogicError(400, "缺少订单号")
	}
	var t model.PayTransaction
	q := l.svcCtx.DB
	switch {
	case txNo != "" && orderNo != "":
		q = q.Where("transaction_no = ? OR order_no = ?", txNo, orderNo)
	case txNo != "":
		q = q.Where("transaction_no = ? OR order_no = ?", txNo, txNo)
	default:
		q = q.Where("order_no = ? OR transaction_no = ?", orderNo, orderNo)
	}
	if err := q.Order("id desc").First(&t).Error; err != nil {
		return &types.InternalQueryPayResp{OrderNo: orderNo, Status: "pending"}, nil
	}
	if t.Status != "success" {
		channel := t.ChannelCode
		if channel == "" {
			channel = "alipay"
		}
		if p, err := l.svcCtx.PaymentManager.Get(channel); err == nil {
			if qr, err := p.Query(l.ctx, pkgpay.QueryReq{
				TransactionNo: t.OrderNo,
				ThirdPartyNo:  t.ThirdPartyNo,
			}); err == nil && qr.Status == "success" {
				now := time.Now()
				_ = l.svcCtx.DB.Model(&t).Updates(map[string]interface{}{
					"status":         "success",
					"third_party_no": firstNonEmpty(qr.ThirdPartyNo, t.ThirdPartyNo),
					"paid_at":        &now,
				})
				t.Status = "success"
				t.ThirdPartyNo = firstNonEmpty(qr.ThirdPartyNo, t.ThirdPartyNo)
				t.PaidAt = &now
				l.fulfillPhotoVIP(t.OrderNo)
				medialogic.HandlePaymentSuccess(l.svcCtx.DB, l.svcCtx.Config, &t)
			}
		}
	} else {
		l.fulfillPhotoVIP(t.OrderNo)
	}
	paidAt := ""
	if t.PaidAt != nil {
		paidAt = t.PaidAt.Format(time.RFC3339)
	}
	return &types.InternalQueryPayResp{
		TransactionNo: t.TransactionNo,
		OrderNo:       t.OrderNo,
		Status:        t.Status,
		ThirdPartyNo:  t.ThirdPartyNo,
		Amount:        t.Amount,
		PaidAt:        paidAt,
	}, nil
}

func (l *TransactionLogic) fulfillPhotoVIP(orderNo string) {
	if orderNo == "" {
		return
	}
	// 证件照订单只落 C 端库 PhotoDB，不再双写系统库。
	if l.svcCtx.PhotoDB != nil {
		_ = fulfillPhotoOrder(l.svcCtx.PhotoDB, orderNo)
		return
	}
	if l.svcCtx.DB != nil {
		_ = fulfillPhotoOrder(l.svcCtx.DB, orderNo)
	}
}

func fulfillPhotoOrder(db *gorm.DB, orderNo string) error {
	var o model.PhotoAppOrder
	if err := db.Where("order_no = ?", orderNo).First(&o).Error; err != nil {
		return err
	}
	now := time.Now()
	if o.Status != "paid" {
		if err := db.Model(&o).Updates(map[string]interface{}{
			"status":  "paid",
			"paid_at": now,
		}).Error; err != nil {
			return err
		}
	}
	var exist model.PhotoMemberSubscription
	if err := db.Where("user_id = ? AND status IN ?", o.UserID, []string{"trial", "active"}).
		Order("id desc").First(&exist).Error; err == nil {
		return nil
	}
	var plan model.PhotoMemberPlan
	_ = db.Where("code = ?", o.PlanCode).First(&plan)
	periodEnd := photoPlanPeriodEnd(now, plan)
	status := "active"
	if plan.PlanType == "trial" {
		status = "trial"
	}
	sub := model.PhotoMemberSubscription{
		UserID:           o.UserID,
		PlanCode:         plan.Code,
		PlanName:         plan.Name,
		Status:           status,
		RenewAmount:      plan.RenewPrice,
		ProtocolNo:       "ALIPAY-" + orderNo,
		BankCode:         "alipay",
		SignedAt:         &now,
		CurrentPeriodEnd: &periodEnd,
		NextChargeAt:     &periodEnd,
	}
	if status == "trial" {
		sub.TrialEndAt = &periodEnd
	}
	return db.Create(&sub).Error
}

func photoPlanPeriodEnd(now time.Time, plan model.PhotoMemberPlan) time.Time {
	switch plan.PlanType {
	case "week":
		return now.AddDate(0, 0, 7)
	case "month":
		return now.AddDate(0, 1, 0)
	case "year":
		return now.AddDate(1, 0, 0)
	case "life":
		return now.AddDate(99, 0, 0)
	case "trial":
		days := plan.TrialDays
		if days <= 0 {
			days = 3
		}
		return now.AddDate(0, 0, days)
	default:
		if plan.TrialDays > 0 {
			return now.AddDate(0, 0, plan.TrialDays)
		}
		return now.AddDate(0, 1, 0)
	}
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func roundFee(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

func (l *TransactionLogic) toInfo(t model.PayTransaction) types.PayTransactionInfo {
	name := ""
	if t.ChannelID > 0 {
		var ch model.PayChannel
		if err := l.svcCtx.DB.First(&ch, t.ChannelID).Error; err == nil {
			name = ch.Name
		}
	}
	return types.PayTransactionInfo{
		ID:            t.ID,
		TransactionNo: t.TransactionNo,
		ChannelID:     t.ChannelID,
		ChannelName:   name,
		ChannelCode:   t.ChannelCode,
		OrderNo:       t.OrderNo,
		UserID:        t.UserID,
		Amount:        t.Amount,
		FeeAmount:     t.FeeAmount,
		Currency:      t.Currency,
		PaymentMethod: t.PaymentMethod,
		ThirdPartyNo:  t.ThirdPartyNo,
		Status:        t.Status,
		PaidAt:        t.PaidAt,
		CreatedAt:     t.CreatedAt,
	}
}

func (l *TransactionLogic) generateNo(prefix string) string {
	return fmt.Sprintf("%s%s%s", prefix, time.Now().Format("20060102"), strings.ReplaceAll(uuid.New().String(), "-", "")[:12])
}
