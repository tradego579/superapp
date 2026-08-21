package model

import "time"

type HealthMetricType struct {
	ID     string `gorm:"primaryKey;size:64" json:"id"`
	AppID  string `gorm:"size:64;index;default:health-recorder" json:"appId"`
	Name   string `gorm:"size:64" json:"name"`
	Unit   string `gorm:"size:16" json:"unit"`
	Emoji  string `gorm:"size:16" json:"emoji"`
	Hint   string `gorm:"size:128" json:"hint"`
	Sort   int    `json:"sort"`
	Status int    `gorm:"default:1" json:"status"`
}

func (HealthMetricType) TableName() string { return "health_metric_types" }

type HealthScan struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	AppID       string    `gorm:"size:64;index;default:health-recorder" json:"appId"`
	GuestID     string    `gorm:"size:64;index" json:"guestId"`
	// UserID 登录用户归属；0/NULL 表示纯游客数据（与 App 侧 model 一致）。
	UserID      int64     `gorm:"index" json:"userId"`
	DurationSec int       `json:"durationSec"`
	Status      string    `gorm:"size:16" json:"status"`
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
}

func (HealthScan) TableName() string { return "health_scans" }
