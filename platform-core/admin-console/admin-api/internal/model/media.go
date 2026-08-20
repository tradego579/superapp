package model

import "time"

// MediaCompany 投放媒体开户公司（对齐 tnXea4 qv_media_companies）
type MediaCompany struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	MediaName   string    `gorm:"size:32;index;not null" json:"mediaName"`
	CompanyName string    `gorm:"size:128;not null" json:"companyName"`
	Copyright   string    `gorm:"size:128" json:"copyright"`
	Address     string    `gorm:"size:255" json:"address"`
	Status      int       `gorm:"default:1;index" json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (MediaCompany) TableName() string { return "media_companies" }

// MediaTemplate 落地页模版（对齐 qv_media_templates）
type MediaTemplate struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	TemplateName string    `gorm:"size:128;not null" json:"templateName"`
	TemplateURL  string    `gorm:"size:512;not null" json:"templateUrl"`
	Status       int       `gorm:"default:1;index" json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (MediaTemplate) TableName() string { return "media_templates" }

// MediaLink 投放链接（对齐 qv_media_links，不含抽奖奖池）
type MediaLink struct {
	ID              int64      `gorm:"primaryKey" json:"id"`
	CompanyID       int64      `gorm:"index;not null" json:"companyId"`
	TemplateID      int64      `gorm:"index;not null" json:"templateId"`
	AppID           string     `gorm:"size:64;index" json:"appId"`
	Remark          string     `gorm:"size:128" json:"remark"`
	ShortLink       string     `gorm:"size:16;uniqueIndex;not null" json:"shortLink"`
	Price           float64    `gorm:"type:numeric(12,2);default:0" json:"price"`
	CouponPrice     float64    `gorm:"type:numeric(12,2);default:0" json:"couponPrice"`
	DeductionRatio  int        `gorm:"default:0" json:"deductionRatio"`
	CouponEnabled   bool       `gorm:"default:true" json:"couponEnabled"`
	PaymentProvider string     `gorm:"size:32;default:alipay" json:"paymentProvider"`
	SkipFirstTen    bool       `gorm:"default:false" json:"skipFirstTen"`
	Status          int        `gorm:"default:1;index" json:"status"`
	ClickCount      int64      `gorm:"default:0" json:"clickCount"`
	LastClickAt     *time.Time `json:"lastClickAt"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`

	Company  *MediaCompany  `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Template *MediaTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
}

func (MediaLink) TableName() string { return "media_links" }

// MediaCallback 支付成功后的扣量判定记录（对齐 qv_media_callbacks）
type MediaCallback struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	MediaLinkID int64     `gorm:"index;not null" json:"mediaLinkId"`
	PaymentID   int64     `gorm:"index;not null" json:"paymentId"`
	OrderNo     string    `gorm:"size:64;index" json:"orderNo"`
	RoundNumber int       `gorm:"not null" json:"roundNumber"`
	StepNumber  int       `gorm:"not null" json:"stepNumber"`
	IsDeducted  bool      `gorm:"index;not null" json:"isDeducted"`
	IsInvalid   bool      `gorm:"default:false;index" json:"isInvalid"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (MediaCallback) TableName() string { return "media_callbacks" }

// MediaLinkStats 链接维度统计（列表接口附加字段）
type MediaLinkStats struct {
	CurrentRound         int     `json:"currentRound"`
	CurrentStep          int     `json:"currentStep"`
	TotalCallbacks       int64   `json:"totalCallbacks"`
	DeductedCount        int64   `json:"deductedCount"`
	ValidDeductedCount   int64   `json:"validDeductedCount"`
	ActualDeductionRatio float64 `json:"actualDeductionRatio"`
}
