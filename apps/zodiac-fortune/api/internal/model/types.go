package model

import "time"

type Sign struct {
	ID          string `gorm:"primaryKey;size:64" json:"id"`
	AppID       string `gorm:"size:64;index;default:zodiac-fortune" json:"appId"`
	Name        string `gorm:"size:32" json:"name"`
	EnName      string `gorm:"size:32" json:"enName"`
	Symbol      string `gorm:"size:8" json:"symbol"`
	Dates       string `gorm:"size:32" json:"dates"`
	Element     string `gorm:"size:8" json:"element"`
	Ruler       string `gorm:"size:32" json:"ruler"`
	Color       string `gorm:"size:16" json:"color"`
	LuckyNumber string `gorm:"size:16" json:"luckyNumber"`
	Personality string `gorm:"type:text" json:"personality"`
	Love        string `gorm:"type:text" json:"love"`
	Career      string `gorm:"type:text" json:"career"`
	Origin      string `gorm:"type:text" json:"origin"`
	Sort        int    `json:"sort"`
	Status      int    `gorm:"default:1" json:"status"`
}

func (Sign) TableName() string { return "zodiac_signs" }

type Ranking struct {
	ID       string `gorm:"primaryKey;size:64" json:"id"`
	AppID    string `gorm:"size:64;index;default:zodiac-fortune" json:"appId"`
	Title    string `gorm:"size:64" json:"title"`
	Subtitle string `gorm:"size:128" json:"subtitle"`
	Items    string `gorm:"type:text" json:"items"`
	Sort     int    `json:"sort"`
	Status   int    `gorm:"default:1" json:"status"`
}

func (Ranking) TableName() string { return "zodiac_rankings" }

type Quiz struct {
	ID        string `gorm:"primaryKey;size:64" json:"id"`
	AppID     string `gorm:"size:64;index;default:zodiac-fortune" json:"appId"`
	Name      string `gorm:"size:64" json:"name"`
	Emoji     string `gorm:"size:16" json:"emoji"`
	Intro     string `gorm:"size:256" json:"intro"`
	Questions string `gorm:"type:text" json:"questions"`
	Results   string `gorm:"type:text" json:"results"`
	Sort      int    `json:"sort"`
	Status    int    `gorm:"default:1" json:"status"`
}

func (Quiz) TableName() string { return "zodiac_quizzes" }

type Record struct {
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:zodiac-fortune" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	// UserID 登录用户归属；0/NULL 表示纯游客数据。登录时会把同 guest_id 的
	// 存量游客记录绑定过来（见 store.BindGuest），游客行为完全不受影响。
	UserID    int64     `gorm:"index" json:"userId,omitempty"`
	Kind      string    `gorm:"size:16;index" json:"kind"` // fortune | match | quiz | combo
	Title     string    `gorm:"size:128" json:"title"`
	Result    string    `gorm:"type:text" json:"result"`
	Payload   string    `gorm:"type:text" json:"payload"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Record) TableName() string { return "zodiac_records" }
