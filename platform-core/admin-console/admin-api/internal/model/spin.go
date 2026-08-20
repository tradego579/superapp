package model

import "time"

type SpinWheel struct {
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:spin-decide" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	Name    string `gorm:"size:64" json:"name"`
	Items   string `gorm:"type:text" json:"items"`
	Colors  string `gorm:"size:512" json:"colors"`
	Builtin int    `gorm:"default:0" json:"builtin"`
	Status  int    `gorm:"default:1" json:"status"`
	Sort    int    `json:"sort"`
}

func (SpinWheel) TableName() string { return "spin_wheels" }

type SpinRecord struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	AppID     string    `gorm:"size:64;index;default:spin-decide" json:"appId"`
	GuestID   string    `gorm:"size:64;index" json:"guestId"`
	WheelID   string    `gorm:"size:64" json:"wheelId"`
	WheelName string    `gorm:"size:64" json:"wheelName"`
	Tool      string    `gorm:"size:16;index" json:"tool"`
	Result    string    `gorm:"size:128" json:"result"`
	CreatedAt time.Time `json:"createdAt"`
}

func (SpinRecord) TableName() string { return "spin_records" }
