package model

import (
	"time"
)

// PayChannel 支付渠道
type PayChannel struct {
	ID          int64     `gorm:"primaryKey"`
	Name        string    `gorm:"size:64;not null"`
	Code        string    `gorm:"uniqueIndex;size:64;not null"`
	ChannelType string    `gorm:"size:32"`
	Config      string    `gorm:"type:jsonb;default:'{}'"`
	FeeRate     float64   `gorm:"type:numeric(5,4);default:0"`
	Status      int       `gorm:"default:1"`
	Sort        int       `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PayTransaction 交易流水
type PayTransaction struct {
	ID            int64     `gorm:"primaryKey"`
	TransactionNo string    `gorm:"uniqueIndex;size:64;not null"`
	ChannelID     int64
	ChannelCode   string `gorm:"size:64"`
	// AppID 多 App 隔离字段，见根目录 docs/开发任务清单.md P3。跟
	// apps/photo-idphoto/api 的 model.AppUser.AppID 是同一套约定（默认值对齐
	// auth-center 用的 app_id），只是加列，没有改动任何已有约束/索引。
	AppID   string `gorm:"size:64;default:'photo-idphoto';index"`
	OrderNo string `gorm:"size:64"`
	UserID  int64
	// MediaLinkID / MediaUid：投放归因；有值时支付成功走扣量判定与渠道回传
	MediaLinkID int64  `gorm:"index;default:0"`
	MediaUid    string `gorm:"size:512"`
	Amount        float64   `gorm:"type:numeric(12,2);not null"`
	FeeAmount     float64   `gorm:"type:numeric(12,2);default:0"`
	Currency      string    `gorm:"size:8;default:'CNY'"`
	PaymentMethod string    `gorm:"size:32"`
	ThirdPartyNo  string    `gorm:"size:128"`
	Status        string    `gorm:"size:16;default:'pending'"` // pending/success/failed/refunded
	PaidAt        *time.Time
	NotifyPayload string    `gorm:"type:jsonb;default:'{}'"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PayRefund 退款记录
type PayRefund struct {
	ID            int64  `gorm:"primaryKey"`
	RefundNo      string `gorm:"uniqueIndex;size:64;not null"`
	TransactionNo string `gorm:"size:64;not null"`
	AppID         string `gorm:"size:64;default:'photo-idphoto';index"` // 见 PayTransaction.AppID 上的注释
	OrderNo       string `gorm:"size:64"`
	Amount        float64   `gorm:"type:numeric(12,2);not null"`
	Reason        string    `gorm:"size:255"`
	Status        string    `gorm:"size:16;default:'pending'"` // pending/approved/rejected/success/failed
	OperatorID    int64
	ApprovedAt    *time.Time
	CompletedAt   *time.Time
	ThirdPartyNo  string    `gorm:"size:128"`
	CreatedAt     time.Time
}

// PaySettlement 结算批次
type PaySettlement struct {
	ID           int64     `gorm:"primaryKey"`
	BatchNo      string    `gorm:"uniqueIndex;size:64;not null"`
	TotalAmount  float64   `gorm:"type:numeric(14,2);default:0"`
	TotalCount   int       `gorm:"default:0"`
	Status       string    `gorm:"size:16;default:'pending'"` // pending/processing/completed/failed
	SettledAt    *time.Time
	CreatedAt    time.Time
}

// PaySettlementDetail 结算明细
type PaySettlementDetail struct {
	ID            int64     `gorm:"primaryKey"`
	SettlementID  int64     `gorm:"index"`
	TransactionNo string    `gorm:"size:64"`
	MerchantID    int64
	Amount        float64   `gorm:"type:numeric(12,2);not null"`
	Fee           float64   `gorm:"type:numeric(12,2);default:0"`
	Tax           float64   `gorm:"type:numeric(12,2);default:0"`
	Status        string    `gorm:"size:16;default:'pending'"`
	CreatedAt     time.Time
}

// PayInvoice 发票
type PayInvoice struct {
	ID        int64     `gorm:"primaryKey"`
	InvoiceNo string    `gorm:"uniqueIndex;size:64;not null"`
	Type      string    `gorm:"size:16"` // personal/enterprise
	Title     string    `gorm:"size:128"`
	TaxNo     string    `gorm:"size:32"`
	Amount    float64   `gorm:"type:numeric(12,2);not null"`
	Email     string    `gorm:"size:128"`
	OrderNo   string    `gorm:"size:64"`
	Status    string    `gorm:"size:16;default:'pending'"` // pending/issued/red_flushed
	PDFURL    string    `gorm:"size:255"`
	IssuedAt  *time.Time
	CreatedAt time.Time
}

// PayReconciliation 对账记录
type PayReconciliation struct {
	ID             int64     `gorm:"primaryKey"`
	ChannelID      int64
	ReconcileDate  time.Time `gorm:"type:date"`
	TotalCount     int       `gorm:"default:0"`
	TotalAmount    float64   `gorm:"type:numeric(14,2);default:0"`
	MatchedCount   int       `gorm:"default:0"`
	UnmatchedCount int       `gorm:"default:0"`
	Status         string    `gorm:"size:16;default:'pending'"`
	FileURL        string    `gorm:"size:255"`
	CreatedAt      time.Time
}
