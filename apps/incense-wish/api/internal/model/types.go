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
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	AppID       string    `gorm:"size:64;index;default:incense-wish" json:"appId"`
	GuestID     string    `gorm:"size:64;index" json:"guestId"`
	IncenseID   string    `gorm:"size:64;index" json:"incenseId"`
	IncenseName string    `gorm:"size:64" json:"incenseName"`
	Content     string    `gorm:"size:512" json:"content"`
	Scene       string    `gorm:"size:32" json:"scene"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (Wish) TableName() string { return "incense_wishes" }

type BurnSession struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	AppID       string    `gorm:"size:64;index;default:incense-wish" json:"appId"`
	GuestID     string    `gorm:"size:64;index" json:"guestId"`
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
