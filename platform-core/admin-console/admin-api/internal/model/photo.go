package model

import (
	"time"

	"gorm.io/gorm"
)

// 以下模型映射 photo 库表（与 photo-api 共用），供管理端读写。

type PhotoSpecCategory struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:64;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:64" json:"name"`
	Icon      string    `gorm:"size:32" json:"icon"`
	Sort      int       `json:"sort"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoSpecCategory) TableName() string { return "spec_categories" }

type PhotoSpecRow struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"size:64;uniqueIndex" json:"code"`
	Name      string    `gorm:"size:128" json:"name"`
	Category  string    `gorm:"size:64;index" json:"category"`
	WidthPx   int       `json:"widthPx"`
	HeightPx  int       `json:"heightPx"`
	PrintWMm  int       `json:"printWMm"`
	PrintHMm  int       `json:"printHMm"`
	BgColor   string    `gorm:"size:16" json:"bgColor"`
	BgColors  string    `gorm:"size:256" json:"bgColors"`
	Standard  string    `gorm:"size:32" json:"standard"`
	Hot       bool      `json:"hot"`
	Sort      int       `json:"sort"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoSpecRow) TableName() string { return "photo_specs" }

type PhotoMemberPlan struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"size:64;uniqueIndex" json:"code"`
	Name        string    `gorm:"size:128" json:"name"`
	Tip         string    `gorm:"size:128" json:"tip"`
	Badge       string    `gorm:"size:64" json:"badge"`
	Price       float64   `gorm:"type:numeric(12,2)" json:"price"`
	OriginPrice float64   `gorm:"type:numeric(12,2)" json:"originPrice"`
	RenewPrice  float64   `gorm:"type:numeric(12,2)" json:"renewPrice"`
	TrialDays   int       `json:"trialDays"`
	PlanType    string    `gorm:"size:32" json:"planType"`
	Unit        string    `gorm:"size:16" json:"unit"`
	Features    string    `gorm:"type:text" json:"features"`
	Popular     bool      `json:"popular"`
	Sort        int       `json:"sort"`
	Status      int       `gorm:"default:1" json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"-"`
}

func (PhotoMemberPlan) TableName() string { return "member_plans" }

type PhotoAppUser struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Mobile    string    `gorm:"size:20;uniqueIndex" json:"mobile"`
	AppID     string    `gorm:"size:64;default:'photo-idphoto';index" json:"appId"`
	Nickname  string    `gorm:"size:64" json:"nickname"`
	Avatar    string    `gorm:"size:512" json:"avatar"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoAppUser) TableName() string { return "app_users" }

type PhotoAppOrder struct {
	ID        int64      `gorm:"primaryKey" json:"id"`
	OrderNo   string     `gorm:"size:64;uniqueIndex" json:"orderNo"`
	UserID    int64      `gorm:"index" json:"userId"`
	AppID     string     `gorm:"size:64;default:'photo-idphoto';index" json:"appId"`
	PlanCode  string     `gorm:"size:64" json:"planCode"`
	Amount    float64    `gorm:"type:numeric(12,2)" json:"amount"`
	Status    string     `gorm:"size:16" json:"status"`
	Channel   string     `gorm:"size:32" json:"channel"`
	PaidAt    *time.Time `json:"paidAt"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"-"`
}

func (PhotoAppOrder) TableName() string { return "app_orders" }

type PhotoMemberSubscription struct {
	ID               int64      `gorm:"primaryKey" json:"id"`
	UserID           int64      `gorm:"index" json:"userId"`
	PlanCode         string     `gorm:"size:64" json:"planCode"`
	PlanName         string     `gorm:"size:128" json:"planName"`
	Status           string     `gorm:"size:16" json:"status"`
	RenewAmount      float64    `gorm:"type:numeric(12,2)" json:"renewAmount"`
	ProtocolNo       string     `gorm:"size:128" json:"protocolNo"`
	BankCode         string     `gorm:"size:32" json:"bankCode"`
	SignedAt         *time.Time `json:"signedAt"`
	TrialEndAt       *time.Time `json:"trialEndAt"`
	CurrentPeriodEnd *time.Time `json:"currentPeriodEnd"`
	NextChargeAt     *time.Time `json:"nextChargeAt"`
	CancelAt         *time.Time `json:"cancelAt"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"-"`
}

func (PhotoMemberSubscription) TableName() string { return "member_subscriptions" }

type PhotoRecordRow struct {
	ID         int64     `gorm:"primaryKey" json:"id"`
	UserID     int64     `gorm:"index" json:"userId"`
	SpecCode   string    `gorm:"size:64" json:"specCode"`
	SpecName   string    `gorm:"size:128" json:"specName"`
	ImageURL   string    `gorm:"size:512" json:"imageUrl"`
	Status     int       `gorm:"default:1" json:"status"`
	ProcessMs  int64     `json:"processMs"`
	FailReason string    `gorm:"size:512" json:"failReason"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"-"`
}

func (PhotoRecordRow) TableName() string { return "photo_records" }

type PhotoContentBanner struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:128" json:"title"`
	Subtitle  string    `gorm:"size:256" json:"subtitle"`
	ImageURL  string    `gorm:"size:512" json:"image"`
	Link      string    `gorm:"size:512" json:"link"`
	Sort      int       `json:"sort"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoContentBanner) TableName() string { return "content_banners" }

type PhotoContentAgreement struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Type      string    `gorm:"size:32;uniqueIndex" json:"type"`
	Title     string    `gorm:"size:128" json:"title"`
	Version   string    `gorm:"size:32" json:"version"`
	Body      string    `gorm:"type:text" json:"content"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (PhotoContentAgreement) TableName() string { return "content_agreements" }

// 管理端扩展表（C 端暂未使用，落在 photo 库）

type PhotoCloth struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:128" json:"name"`
	Code      string    `gorm:"size:64;uniqueIndex" json:"code"`
	Gender    string    `gorm:"size:16" json:"gender"`
	Preview   string    `gorm:"size:512" json:"preview"`
	Sort      int       `json:"sort"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoCloth) TableName() string { return "photo_cloths" }

type PhotoReview struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Nickname  string    `gorm:"size:64" json:"nickname"`
	Tag       string    `gorm:"size:64" json:"tag"`
	Stars     int       `json:"stars"`
	Content   string    `gorm:"type:text" json:"content"`
	Sort      int       `json:"sort"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoReview) TableName() string { return "photo_reviews" }

type PhotoInbox struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:128" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	Target    string    `gorm:"size:32" json:"target"` // all / vip / user
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"-"`
}

func (PhotoInbox) TableName() string { return "photo_inbox" }

func AutoMigratePhoto(db *gorm.DB) error {
	return db.AutoMigrate(
		&PhotoSpecCategory{},
		&PhotoSpecRow{},
		&PhotoMemberPlan{},
		&PhotoAppUser{},
		&PhotoAppOrder{},
		&PhotoMemberSubscription{},
		&PhotoRecordRow{},
		&PhotoContentBanner{},
		&PhotoContentAgreement{},
		&PhotoCloth{},
		&PhotoReview{},
		&PhotoInbox{},
	)
}
