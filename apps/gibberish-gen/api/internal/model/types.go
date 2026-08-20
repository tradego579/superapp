package model

import "time"

type Category struct {
	ID        string `gorm:"primaryKey;size:64" json:"id"`
	AppID     string `gorm:"size:64;index;default:gibberish-gen" json:"appId"`
	Name      string `gorm:"size:64" json:"name"`
	Emoji     string `gorm:"size:16" json:"emoji"`
	Kind      string `gorm:"size:16;index" json:"kind"` // copy | meme | article
	Hint      string `gorm:"size:128" json:"hint"`
	NeedTopic int    `gorm:"default:0" json:"needTopic"`
	Sort      int    `json:"sort"`
	Status    int    `gorm:"default:1" json:"status"`
}

func (Category) TableName() string { return "gibberish_categories" }

type Template struct {
	ID         string `gorm:"primaryKey;size:64" json:"id"`
	AppID      string `gorm:"size:64;index;default:gibberish-gen" json:"appId"`
	CategoryID string `gorm:"size:64;index" json:"categoryId"`
	Body       string `gorm:"type:text" json:"body"`
	Sort       int    `json:"sort"`
	Status     int    `gorm:"default:1" json:"status"`
}

func (Template) TableName() string { return "gibberish_templates" }

type Record struct {
	ID           string    `gorm:"primaryKey;size:64" json:"id"`
	AppID        string    `gorm:"size:64;index;default:gibberish-gen" json:"appId"`
	GuestID      string    `gorm:"size:64;index" json:"guestId"`
	CategoryID   string    `gorm:"size:64;index" json:"categoryId"`
	CategoryName string    `gorm:"size:64" json:"categoryName"`
	Topic        string    `gorm:"size:64" json:"topic"`
	Result       string    `gorm:"type:text" json:"result"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (Record) TableName() string { return "gibberish_records" }
