package model

import (
	"time"

	"gorm.io/gorm"
)

// User 是 auth-center 自己的用户表，跟 apps/photo-idphoto/api 的 model.AppUser
// 字段一致（这一版没有做数据迁移/合并，是各存各的——photo-idphoto/api 还没有切过来
// 调用 auth-center，见 README「现状与范围」）。
type User struct {
	ID        int64  `gorm:"primaryKey"`
	Mobile    string `gorm:"size:20;uniqueIndex"`
	Nickname  string `gorm:"size:64"`
	Avatar    string `gorm:"size:512"`
	Status    int    `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}
