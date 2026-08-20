package model

import (
	"time"

	"gorm.io/gorm"
)

// SysUser 管理员用户
type SysUser struct {
	ID           int64          `gorm:"primaryKey"`
	Username     string         `gorm:"uniqueIndex;size:64;not null"`
	Phone        string         `gorm:"size:20"`
	Email        string         `gorm:"size:128"`
	PasswordHash string         `gorm:"size:255;not null"`
	Nickname     string         `gorm:"size:64"`
	Avatar       string         `gorm:"size:255"`
	Status       int            `gorm:"default:1"`
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`

	Roles []SysRole `gorm:"many2many:sys_user_roles;joinForeignKey:user_id;joinReferences:role_id"`
}

// SysRole 角色
type SysRole struct {
	ID          int64 `gorm:"primaryKey"`
	Name        string `gorm:"size:64;not null"`
	Code        string `gorm:"uniqueIndex;size:64;not null"`
	Status      int    `gorm:"default:1"`
	Sort        int    `gorm:"default:0"`
	Memo        string `gorm:"size:255"`
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Menus       []SysMenu       `gorm:"many2many:sys_role_menus;joinForeignKey:role_id;joinReferences:menu_id"`
	Permissions []SysPermission `gorm:"many2many:sys_role_permissions;joinForeignKey:role_id;joinReferences:permission_id"`
}

// SysMenu 菜单
type SysMenu struct {
	ID        int64  `gorm:"primaryKey"`
	ParentID  int64  `gorm:"default:0;index"`
	Name      string `gorm:"size:64;not null"`
	Title     string `gorm:"size:64;not null"`
	Path      string `gorm:"size:128"`
	Component string `gorm:"size:128"`
	Icon      string `gorm:"size:64"`
	Type      int    `gorm:"default:1"` // 1 目录 2 菜单 3 按钮
	Sort      int    `gorm:"default:0"`
	Visible   int    `gorm:"default:1"`
	Status    int    `gorm:"default:1"`
	Perms     string `gorm:"size:128"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SysPermission 接口/按钮权限
type SysPermission struct {
	ID        int64  `gorm:"primaryKey"`
	Name      string `gorm:"size:64;not null"`
	Code      string `gorm:"uniqueIndex;size:128;not null"`
	Resource  string `gorm:"size:128"` // API path
	Method    string `gorm:"size:10"`
	Type      int    `gorm:"default:2"` // 1 菜单权限 2 按钮/API 权限
	Status    int    `gorm:"default:1"`
	CreatedAt time.Time
}

// SysRoleMenu 角色-菜单关联
type SysRoleMenu struct {
	RoleID int64 `gorm:"primaryKey"`
	MenuID int64 `gorm:"primaryKey"`
}

// SysRolePermission 角色-权限关联
type SysRolePermission struct {
	RoleID       int64 `gorm:"primaryKey"`
	PermissionID int64 `gorm:"primaryKey"`
}

// SysUserRole 用户-角色关联
type SysUserRole struct {
	UserID int64 `gorm:"primaryKey"`
	RoleID int64 `gorm:"primaryKey"`
}

// SysRoleApp 角色-可管理 App 范围关联，见根目录 docs/开发任务清单.md P3。
// 跟 SysRoleMenu/SysRolePermission 是同一种"扁平关联表，手动查询"的写法
// （见 authlogic.go 里 getRoleMenus/getRolePermissions 的模式），没有走 GORM
// 的 many2many Association API，保持风格一致。
//
// AppID 目前没有一张"App 注册表"能外键关联——App 是靠仓库里的
// apps/<name>/app.yaml 文件登记的，不在数据库里，所以这里的 AppID 就是个
// 字符串，不是外键。AppID = "*" 表示"可以管理所有 App"（超级管理员用这个）。
type SysRoleApp struct {
	RoleID int64  `gorm:"primaryKey"`
	AppID  string `gorm:"primaryKey;size:64"`
}

// SysApp 后台可管理的业务 App 注册表。切换器、角色「可管理范围」都读这张表。
type SysApp struct {
	ID        string    `gorm:"primaryKey;size:64" json:"id"`
	Name      string    `gorm:"size:64;not null" json:"name"`
	Kind      string    `gorm:"size:32" json:"kind"` // photo | incense | health | spin | gibberish | zodiac | generic
	Tagline   string    `gorm:"size:128" json:"tagline"`
	H5URL     string    `gorm:"size:256" json:"h5Url"`
	Status    int       `gorm:"default:1" json:"status"`
	Sort      int       `gorm:"default:0" json:"sort"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (SysApp) TableName() string { return "sys_apps" }

// SysOperationLog 操作日志
type SysOperationLog struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64
	Username  string `gorm:"size:64"`
	Title     string `gorm:"size:128"`
	Method    string `gorm:"size:10"`
	Path      string `gorm:"size:255"`
	IP        string `gorm:"size:64"`
	Params    string `gorm:"type:text"`
	Status    int
	ErrorMsg  string `gorm:"type:text"`
	Duration  int
	CreatedAt time.Time
}
