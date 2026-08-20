package payment

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/model"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/types"
)

type InvoiceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInvoiceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InvoiceLogic {
	return &InvoiceLogic{ctx: ctx, svcCtx: svcCtx}
}

func (l *InvoiceLogic) List(req *types.PayInvoiceListReq) (*types.PayInvoiceListResp, error) {
	db := l.svcCtx.DB.Model(&model.PayInvoice{})
	if req.Title != "" {
		db = db.Where("title LIKE ?", "%"+req.Title+"%")
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var list []model.PayInvoice
	if err := db.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}

	items := make([]types.PayInvoiceInfo, 0, len(list))
	for _, inv := range list {
		items = append(items, types.PayInvoiceInfo{
			ID:        inv.ID,
			InvoiceNo: inv.InvoiceNo,
			Type:      inv.Type,
			Title:     inv.Title,
			TaxNo:     inv.TaxNo,
			Amount:    inv.Amount,
			Email:     inv.Email,
			OrderNo:   inv.OrderNo,
			Status:    inv.Status,
			PDFURL:    inv.PDFURL,
			IssuedAt:  inv.IssuedAt,
			CreatedAt: inv.CreatedAt,
		})
	}
	return &types.PayInvoiceListResp{List: items, Total: total}, nil
}

func (l *InvoiceLogic) Create(req *types.PayInvoiceCreateReq) (*types.PayInvoiceInfo, error) {
	if req.Amount <= 0 {
		return nil, logic.NewLogicError(400, "发票金额必须大于0")
	}
	inv := model.PayInvoice{
		InvoiceNo: fmt.Sprintf("INV%s%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:8])),
		Type:      req.Type,
		Title:     req.Title,
		TaxNo:     req.TaxNo,
		Amount:    req.Amount,
		Email:     req.Email,
		OrderNo:   req.OrderNo,
		Status:    "pending",
	}
	if err := l.svcCtx.DB.Create(&inv).Error; err != nil {
		return nil, err
	}
	return &types.PayInvoiceInfo{
		ID:        inv.ID,
		InvoiceNo: inv.InvoiceNo,
		Type:      inv.Type,
		Title:     inv.Title,
		TaxNo:     inv.TaxNo,
		Amount:    inv.Amount,
		Email:     inv.Email,
		OrderNo:   inv.OrderNo,
		Status:    inv.Status,
		PDFURL:    inv.PDFURL,
		CreatedAt: inv.CreatedAt,
	}, nil
}

func (l *InvoiceLogic) Issue(id int64) (*types.PayInvoiceInfo, error) {
	var inv model.PayInvoice
	if err := l.svcCtx.DB.First(&inv, id).Error; err != nil {
		return nil, err
	}
	if inv.Status != "pending" {
		return nil, logic.NewLogicError(400, "仅待开票可申请开具")
	}
	now := time.Now()
	inv.Status = "issued"
	inv.IssuedAt = &now
	inv.PDFURL = fmt.Sprintf("/uploads/invoices/%s.pdf", inv.InvoiceNo)
	if err := l.svcCtx.DB.Save(&inv).Error; err != nil {
		return nil, err
	}
	return l.toInfo(inv), nil
}

func (l *InvoiceLogic) RedFlush(id int64) (*types.PayInvoiceInfo, error) {
	var inv model.PayInvoice
	if err := l.svcCtx.DB.First(&inv, id).Error; err != nil {
		return nil, err
	}
	if inv.Status != "issued" {
		return nil, logic.NewLogicError(400, "仅已开票可红冲")
	}
	inv.Status = "red_flushed"
	if err := l.svcCtx.DB.Save(&inv).Error; err != nil {
		return nil, err
	}
	return l.toInfo(inv), nil
}

func (l *InvoiceLogic) toInfo(inv model.PayInvoice) *types.PayInvoiceInfo {
	return &types.PayInvoiceInfo{
		ID:        inv.ID,
		InvoiceNo: inv.InvoiceNo,
		Type:      inv.Type,
		Title:     inv.Title,
		TaxNo:     inv.TaxNo,
		Amount:    inv.Amount,
		Email:     inv.Email,
		OrderNo:   inv.OrderNo,
		Status:    inv.Status,
		PDFURL:    inv.PDFURL,
		IssuedAt:  inv.IssuedAt,
		CreatedAt: inv.CreatedAt,
	}
}
