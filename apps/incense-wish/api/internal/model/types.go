package model

import "time"

type IncenseType struct {
	ID          string `gorm:"primaryKey;size:64" json:"id"`
	AppID       string `gorm:"size:64;index;default:incense-wish" json:"appId"`
	Name        string `gorm:"size:64" json:"name"`
	Emoji       string `gorm:"size:16" json:"emoji"`
	DurationSec int    `json:"durationSec"`
	Blessing    string `gorm:"size:128" json:"blessing"`
	Scene       string `gorm:"size:32" json:"scene"`
	Status      int    `gorm:"default:1" json:"status"`
}

func (IncenseType) TableName() string { return "incense_types" }

type Wish struct {
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:incense-wish" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	// UserID 登录用户归属；0/NULL 表示纯游客数据。登录时会把同 guest_id 的
	// 存量游客记录绑定过来（见 store.BindGuest），游客行为完全不受影响。
	UserID      int64     `gorm:"index" json:"userId,omitempty"`
	IncenseID   string    `gorm:"size:64;index" json:"incenseId"`
	IncenseName string    `gorm:"size:64" json:"incenseName"`
	Content     string    `gorm:"size:512" json:"content"`
	Scene       string    `gorm:"size:32" json:"scene"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (Wish) TableName() string { return "incense_wishes" }

type BurnSession struct {
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:incense-wish" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	// UserID 同 Wish.UserID：登录用户归属，游客为 0/NULL。
	UserID      int64     `gorm:"index" json:"userId,omitempty"`
	WishID      string    `gorm:"size:64" json:"wishId,omitempty"`
	IncenseID   string    `gorm:"size:64" json:"incenseId"`
	IncenseName string    `gorm:"size:64" json:"incenseName"`
	DurationSec int       `json:"durationSec"`
	StartedAt   time.Time `json:"startedAt"`
	EndsAt      time.Time `json:"endsAt"`
	Status      string    `gorm:"size:16" json:"status"`
	Progress    float64   `gorm:"-" json:"progress"`
}

func (BurnSession) TableName() string { return "incense_burn_sessions" }
