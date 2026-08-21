package model

import "time"

// PayChannel 支付渠道配置（admin 库 pay_channels 表）。字段定义照抄
// admin-api/internal/model/payment.go 的 PayChannel——两边读的是同一张表，
// 字段名/类型必须保持一致，否则 gorm 映射出来的列对不上。
// 这里只读不写：渠道的增删改永远在 admin-api，payment-center 只是按 code
// 加载渠道配置（Config 是 jsonb 文本，由 pkg-payment/alipay.ParseChannelConfig 解析）。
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
