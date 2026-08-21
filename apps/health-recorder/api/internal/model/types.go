package model

import "time"

type MetricType struct {
	ID     string `gorm:"primaryKey;size:64" json:"id"`
	AppID  string `gorm:"size:64;index;default:health-recorder" json:"appId"`
	Name   string `gorm:"size:64" json:"name"`
	Unit   string `gorm:"size:16" json:"unit"`
	Emoji  string `gorm:"size:16" json:"emoji"`
	Hint   string `gorm:"size:128" json:"hint"`
	Sort   int    `json:"sort"`
	Status int    `gorm:"default:1" json:"status"`
}

func (MetricType) TableName() string { return "health_metric_types" }

type Scan struct {
	ID      string `gorm:"primaryKey;size:64" json:"id"`
	AppID   string `gorm:"size:64;index;default:health-recorder" json:"appId"`
	GuestID string `gorm:"size:64;index" json:"guestId"`
	// UserID 登录用户归属；0/NULL 表示纯游客数据。登录时会把同 guest_id 的
	// 存量游客记录绑定过来（见 store.BindGuest），游客行为完全不受影响。
	UserID      int64     `gorm:"index" json:"userId,omitempty"`
	DurationSec int       `json:"durationSec"`
	Status      string    `gorm:"size:16" json:"status"` // scanning | done
	HeartRate   int       `json:"heartRate"`
	Systolic    int       `json:"systolic"`
	Diastolic   int       `json:"diastolic"`
	Glucose     float64   `json:"glucose"`
	Breath      int       `json:"breath"`
	HRV         int       `json:"hrv"`
	Stress      int       `json:"stress"`
	BMI         float64   `json:"bmi"`
	SkinAge     int       `json:"skinAge"`
	Report      string    `gorm:"size:1024" json:"report"`
	StartedAt   time.Time `json:"startedAt"`
	EndedAt     time.Time `json:"endedAt"`
	Progress    float64   `gorm:"-" json:"progress"`
}

func (Scan) TableName() string { return "health_scans" }
