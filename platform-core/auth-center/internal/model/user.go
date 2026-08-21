package model

import (
	"time"

	"gorm.io/gorm"
)

// User 是 auth-center 自己的用户表，跟 apps/photo-idphoto/api 的 model.AppUser
// 字段一致（这一版没有做数据迁移/合并，是各存各的——photo-idphoto/api 还没有切过来
// 调用 auth-center，见 README「现状与范围」）。
type User struct {
	ID int64 `gorm:"primaryKey"`
	// Mobile + AppID 联合唯一：同一个手机号在不同 App 下是不同的用户记录，
	// 这样各 App 的用户体系互相隔离（登录请求带哪个 app_id 就查/建哪条）。
	Mobile    string `gorm:"size:20;uniqueIndex:idx_users_mobile_app"`
	AppID     string `gorm:"size:64;uniqueIndex:idx_users_mobile_app"`
	Nickname  string `gorm:"size:64"`
	Avatar    string `gorm:"size:512"`
	Status    int    `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}
