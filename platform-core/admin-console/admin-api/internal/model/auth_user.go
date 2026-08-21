package model

import "time"

// AuthUser 对应 auth-center 的 users 表（platform-core/auth-center/internal/model.User），
// 5 个新 App 的 C 端注册用户都在这张表（Mobile + AppID 联合唯一）。
// 只读用：表由 auth-center 负责建/迁移，admin-api 只查不写，
// 因此不要注册进 AutoMigrate，避免两边抢建表。
type AuthUser struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	Mobile    string    `gorm:"size:20" json:"mobile"`
	AppID     string    `gorm:"size:64" json:"appId"`
	Nickname  string    `gorm:"size:64" json:"nickname"`
	Avatar    string    `gorm:"size:512" json:"avatar"`
	Status    int       `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (AuthUser) TableName() string { return "users" }
