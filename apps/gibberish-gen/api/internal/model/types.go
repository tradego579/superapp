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
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:gibberish-gen" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	// UserID 登录用户归属；0/NULL 表示纯游客数据。登录时会把同 guest_id 的
	// 存量游客记录绑定过来（见 store.BindGuest），游客行为完全不受影响。
	UserID       int64     `gorm:"index" json:"userId,omitempty"`
	CategoryID   string    `gorm:"size:64;index" json:"categoryId"`
	CategoryName string    `gorm:"size:64" json:"categoryName"`
	Topic        string    `gorm:"size:64" json:"topic"`
	Result       string    `gorm:"type:text" json:"result"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (Record) TableName() string { return "gibberish_records" }
