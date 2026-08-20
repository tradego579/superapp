package model

import (
	"errors"
	"strings"

	"github.com/jishijipu/jishijipu-admin/admin-api/pkg/utils"
	"gorm.io/gorm"
)

const DefaultAdminPassword = "123456"

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&SysUser{},
		&SysRole{},
		&SysMenu{},
		&SysPermission{},
		&SysRoleMenu{},
		&SysRolePermission{},
		&SysUserRole{},
		&SysRoleApp{},
		&SysApp{},
		&SysOperationLog{},
		&PayChannel{},
		&PayTransaction{},
		&PayRefund{},
		&PaySettlement{},
		&PaySettlementDetail{},
		&PayInvoice{},
		&PayReconciliation{},
		&IncenseType{},
		&IncenseWish{},
		&IncenseBurnSession{},
		&HealthMetricType{},
		&HealthScan{},
		&SpinWheel{},
		&SpinRecord{},
		&GibberishCategory{},
		&GibberishTemplate{},
		&GibberishRecord{},
		&ZodiacSign{},
		&ZodiacQuiz{},
		&ZodiacRecord{},
		&MediaCompany{},
		&MediaTemplate{},
		&MediaLink{},
		&MediaCallback{},
	)
}

func InitData(db *gorm.DB) error {
	var count int64
	db.Model(&SysUser{}).Count(&count)
	if count > 0 {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// 创建超级管理员角色
		role := SysRole{
			Name:   "超级管理员",
			Code:   "super_admin",
			Status: 1,
			Sort:   0,
			Memo:   "系统默认超级管理员",
		}
		if err := tx.Create(&role).Error; err != nil {
			return err
		}

		// 创建默认管理员
		hash, err := utils.HashPassword(DefaultAdminPassword)
		if err != nil {
			return err
		}
		admin := SysUser{
			Username:     "admin",
			PasswordHash: hash,
			Nickname:     "管理员",
			Phone:        "13800138000",
			Email:        "admin@jishijipu.com",
			Status:       1,
		}
		if err := tx.Create(&admin).Error; err != nil {
			return err
		}

		// 绑定角色
		if err := tx.Create(&SysUserRole{UserID: admin.ID, RoleID: role.ID}).Error; err != nil {
			return err
		}

		// 初始化菜单
		menus := []SysMenu{
			{ParentID: 0, Name: "Dashboard", Title: "仪表盘", Path: "/dashboard", Component: "views/dashboard/index.vue", Icon: "Odometer", Type: 2, Sort: 1, Visible: 1, Status: 1, Perms: "dashboard:view"},
			{ParentID: 0, Name: "System", Title: "系统管理", Path: "/system", Icon: "Setting", Type: 1, Sort: 10, Visible: 1, Status: 1},
			{ParentID: 0, Name: "Payment", Title: "支付管理", Path: "/payment", Icon: "Money", Type: 1, Sort: 20, Visible: 1, Status: 1},
			{ParentID: 0, Name: "File", Title: "文件管理", Path: "/file", Icon: "Folder", Type: 1, Sort: 30, Visible: 1, Status: 1},
		}
		for i := range menus {
			if err := tx.Create(&menus[i]).Error; err != nil {
				return err
			}
		}

		systemParentID := menus[1].ID
		paymentParentID := menus[2].ID
		fileParentID := menus[3].ID

		subMenus := []SysMenu{
			// 系统管理子菜单
			{ParentID: systemParentID, Name: "User", Title: "用户管理", Path: "/system/users", Component: "views/system/user.vue", Icon: "User", Type: 2, Sort: 1, Visible: 1, Status: 1, Perms: "system:user:list"},
			{ParentID: systemParentID, Name: "Role", Title: "角色管理", Path: "/system/roles", Component: "views/system/role.vue", Icon: "UserFilled", Type: 2, Sort: 2, Visible: 1, Status: 1, Perms: "system:role:list"},
			{ParentID: systemParentID, Name: "Menu", Title: "菜单管理", Path: "/system/menus", Component: "views/system/menu.vue", Icon: "Menu", Type: 2, Sort: 3, Visible: 1, Status: 1, Perms: "system:menu:list"},
			{ParentID: systemParentID, Name: "Permission", Title: "权限管理", Path: "/system/permissions", Component: "views/system/permission.vue", Icon: "Lock", Type: 2, Sort: 4, Visible: 1, Status: 1, Perms: "system:permission:list"},
			// 支付管理子菜单
			{ParentID: paymentParentID, Name: "Channel", Title: "渠道配置", Path: "/payment/channels", Component: "views/payment/channel.vue", Icon: "CreditCard", Type: 2, Sort: 1, Visible: 1, Status: 1, Perms: "payment:channel:list"},
			{ParentID: paymentParentID, Name: "Transaction", Title: "交易流水", Path: "/payment/transactions", Component: "views/payment/transaction.vue", Icon: "List", Type: 2, Sort: 2, Visible: 1, Status: 1, Perms: "payment:transaction:list"},
			{ParentID: paymentParentID, Name: "Refund", Title: "退款管理", Path: "/payment/refunds", Component: "views/payment/refund.vue", Icon: "RefreshLeft", Type: 2, Sort: 3, Visible: 1, Status: 1, Perms: "payment:refund:list"},
			{ParentID: paymentParentID, Name: "Settlement", Title: "结算管理", Path: "/payment/settlements", Component: "views/payment/settlement.vue", Icon: "Wallet", Type: 2, Sort: 4, Visible: 1, Status: 1, Perms: "payment:settlement:list"},
			{ParentID: paymentParentID, Name: "Invoice", Title: "发票管理", Path: "/payment/invoices", Component: "views/payment/invoice.vue", Icon: "Document", Type: 2, Sort: 5, Visible: 1, Status: 1, Perms: "payment:invoice:list"},
			{ParentID: paymentParentID, Name: "Reconciliation", Title: "对账管理", Path: "/payment/reconciliations", Component: "views/payment/reconciliation.vue", Icon: "DataLine", Type: 2, Sort: 6, Visible: 1, Status: 1, Perms: "payment:reconciliation:list"},
			// 文件管理子菜单
			{ParentID: fileParentID, Name: "FileList", Title: "文件列表", Path: "/file/list", Component: "views/file/list.vue", Icon: "Files", Type: 2, Sort: 1, Visible: 1, Status: 1, Perms: "file:list"},
			{ParentID: fileParentID, Name: "FileCategory", Title: "分类管理", Path: "/file/categories", Component: "views/file/category.vue", Icon: "FolderOpened", Type: 2, Sort: 2, Visible: 1, Status: 1, Perms: "file:category:list"},
			{ParentID: fileParentID, Name: "StorageConfig", Title: "存储配置", Path: "/file/storage", Component: "views/file/storage.vue", Icon: "Cloudy", Type: 2, Sort: 3, Visible: 1, Status: 1, Perms: "file:storage:list"},
		}
		for i := range subMenus {
			if err := tx.Create(&subMenus[i]).Error; err != nil {
				return err
			}
		}

		// 初始化按钮/API 权限
		permissions := []SysPermission{
			// 用户
			{Name: "用户新增", Code: "system:user:add", Resource: "/api/v1/system/users", Method: "POST"},
			{Name: "用户编辑", Code: "system:user:edit", Resource: "/api/v1/system/users/:id", Method: "PUT"},
			{Name: "用户删除", Code: "system:user:delete", Resource: "/api/v1/system/users/:id", Method: "DELETE"},
			{Name: "用户状态", Code: "system:user:status", Resource: "/api/v1/system/users/:id/status", Method: "PUT"},
			{Name: "重置密码", Code: "system:user:reset", Resource: "/api/v1/system/users/:id/reset-password", Method: "PUT"},
			{Name: "分配角色", Code: "system:user:roles", Resource: "/api/v1/system/users/:id/roles", Method: "PUT"},
			// 角色
			{Name: "角色新增", Code: "system:role:add", Resource: "/api/v1/system/roles", Method: "POST"},
			{Name: "角色编辑", Code: "system:role:edit", Resource: "/api/v1/system/roles/:id", Method: "PUT"},
			{Name: "角色删除", Code: "system:role:delete", Resource: "/api/v1/system/roles/:id", Method: "DELETE"},
			{Name: "分配菜单", Code: "system:role:menus", Resource: "/api/v1/system/roles/:id/menus", Method: "PUT"},
			{Name: "分配权限", Code: "system:role:permissions", Resource: "/api/v1/system/roles/:id/permissions", Method: "PUT"},
			// 菜单
			{Name: "菜单新增", Code: "system:menu:add", Resource: "/api/v1/system/menus", Method: "POST"},
			{Name: "菜单编辑", Code: "system:menu:edit", Resource: "/api/v1/system/menus/:id", Method: "PUT"},
			{Name: "菜单删除", Code: "system:menu:delete", Resource: "/api/v1/system/menus/:id", Method: "DELETE"},
			// 权限
			{Name: "权限新增", Code: "system:permission:add", Resource: "/api/v1/system/permissions", Method: "POST"},
			{Name: "权限编辑", Code: "system:permission:edit", Resource: "/api/v1/system/permissions/:id", Method: "PUT"},
			{Name: "权限删除", Code: "system:permission:delete", Resource: "/api/v1/system/permissions/:id", Method: "DELETE"},
			// 支付渠道
			{Name: "渠道新增", Code: "payment:channel:add", Resource: "/api/v1/payment/channels", Method: "POST"},
			{Name: "渠道编辑", Code: "payment:channel:edit", Resource: "/api/v1/payment/channels/:id", Method: "PUT"},
			{Name: "渠道删除", Code: "payment:channel:delete", Resource: "/api/v1/payment/channels/:id", Method: "DELETE"},
			{Name: "渠道状态", Code: "payment:channel:status", Resource: "/api/v1/payment/channels/:id/status", Method: "PUT"},
			// 交易流水
			{Name: "交易退款", Code: "payment:transaction:refund", Resource: "/api/v1/payment/transactions/:no/refund", Method: "POST"},
			// 退款
			{Name: "退款审核", Code: "payment:refund:approve", Resource: "/api/v1/payment/refunds/:id/approve", Method: "PUT"},
			{Name: "退款驳回", Code: "payment:refund:reject", Resource: "/api/v1/payment/refunds/:id/reject", Method: "PUT"},
			{Name: "退款执行", Code: "payment:refund:execute", Resource: "/api/v1/payment/refunds/:id/execute", Method: "PUT"},
			// 结算
			{Name: "结算新增", Code: "payment:settlement:add", Resource: "/api/v1/payment/settlements", Method: "POST"},
			{Name: "结算执行", Code: "payment:settlement:execute", Resource: "/api/v1/payment/settlements/:id/execute", Method: "PUT"},
			// 发票
			{Name: "发票新增", Code: "payment:invoice:add", Resource: "/api/v1/payment/invoices", Method: "POST"},
			{Name: "发票开具", Code: "payment:invoice:issue", Resource: "/api/v1/payment/invoices/:id/issue", Method: "PUT"},
			{Name: "发票红冲", Code: "payment:invoice:red-flush", Resource: "/api/v1/payment/invoices/:id/red-flush", Method: "PUT"},
			// 对账
			{Name: "对账新增", Code: "payment:reconciliation:add", Resource: "/api/v1/payment/reconciliations", Method: "POST"},
			{Name: "对账下载", Code: "payment:reconciliation:download", Resource: "/api/v1/payment/reconciliations/:id/download", Method: "GET"},
		}
		for i := range permissions {
			if err := tx.Create(&permissions[i]).Error; err != nil {
				return err
			}
		}

		// 超级管理员绑定所有菜单和权限
		var allMenus []SysMenu
		if err := tx.Find(&allMenus).Error; err != nil {
			return err
		}
		for _, m := range allMenus {
			if err := tx.Create(&SysRoleMenu{RoleID: role.ID, MenuID: m.ID}).Error; err != nil {
				return err
			}
		}

		var allPermissions []SysPermission
		if err := tx.Find(&allPermissions).Error; err != nil {
			return err
		}
		for _, p := range allPermissions {
			if err := tx.Create(&SysRolePermission{RoleID: role.ID, PermissionID: p.ID}).Error; err != nil {
				return err
			}
		}

		// 超级管理员默认可以管理所有 App（"*"）
		if err := tx.Create(&SysRoleApp{RoleID: role.ID, AppID: "*"}).Error; err != nil {
			return err
		}

		return nil
	})
}

// EnsureApps 每次启动补齐内置 App，已存在的不覆盖（后台改过的名称/状态会保留）。
func EnsureApps(db *gorm.DB) error {
	builtins := []SysApp{
		{ID: "photo-idphoto", Name: "最美电子证件照", Kind: "photo", Tagline: "证件照生成与会员", H5URL: "http://127.0.0.1:3001/", Status: 1, Sort: 1},
		{ID: "incense-wish", Name: "上柱香许愿助手", Kind: "incense", Tagline: "模拟上香 · 祈福许愿", H5URL: "http://127.0.0.1:3010/", Status: 1, Sort: 2},
		{ID: "health-recorder", Name: "健康记录仪", Kind: "health", Tagline: "扫脸测心率血压", H5URL: "http://127.0.0.1:3020/", Status: 1, Sort: 3},
		{ID: "spin-decide", Name: "大转盘小决定", Kind: "spin", Tagline: "用转盘轻松做决定", H5URL: "http://127.0.0.1:3030/", Status: 1, Sort: 4},
		{ID: "gibberish-gen", Name: "胡言乱语生成器", Kind: "gibberish", Tagline: "语言艺术的天花板", H5URL: "http://127.0.0.1:3040/", Status: 1, Sort: 5},
		{ID: "zodiac-fortune", Name: "星座运势大全", Kind: "zodiac", Tagline: "星座运势和心理测试查询", H5URL: "http://127.0.0.1:3050/", Status: 1, Sort: 6},
	}
	for _, a := range builtins {
		var exist SysApp
		err := db.Where("id = ?", a.ID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&a).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if strings.TrimSpace(exist.H5URL) == "" && a.H5URL != "" {
			if err := db.Model(&exist).Update("h5_url", a.H5URL).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsureRoleApps 给超级管理员补 "*" 范围（旧库在 SysRoleApp 表出现前就初始化过）。
func EnsureRoleApps(db *gorm.DB) error {
	var role SysRole
	if err := db.Where("code = ?", "super_admin").First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var n int64
	if err := db.Model(&SysRoleApp{}).Where("role_id = ?", role.ID).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return db.Create(&SysRoleApp{RoleID: role.ID, AppID: "*"}).Error
}

// EnsurePayChannels 补齐内置支付渠道。已存在的不覆盖后台改过的 config。
func EnsurePayChannels(db *gorm.DB) error {
	const alipayCfg = `{"product":"wap_pay","productCode":"QUICK_WAP_WAY","signType":"RSA2","gateway":"https://openapi.alipay.com/gateway.do","notifyURL":"https://www.dogxfast.com/api/v1/pay/notify/alipay","returnURL":"https://www.dogxfast.com/a/photo/pay/return","quitURL":"https://www.dogxfast.com/a/photo/","sandbox":true,"appId":"","privateKey":"","alipayPublicKey":"","pid":""}`
	const langzhijieCfg = `{"product":"wap_pay","productCode":"QUICK_WAP_WAY","signType":"RSA2","gateway":"https://openapi.alipay.com/gateway.do","notifyURL":"https://www.dogxfast.com/api/v1/pay/notify/langzhijie","returnURL":"https://www.dogxfast.com/a/photo/pay/return","quitURL":"https://www.dogxfast.com/a/photo/","sandbox":false,"merchantName":"南京朗之捷科技有限公司","appId":"","privateKey":"","alipayPublicKey":"","appPublicKey":"","pid":""}`
	builtins := []PayChannel{
		{Name: "宝付协议支付", Code: "baofu", ChannelType: "bank_protocol", Config: `{"product":"protocol_pay","billing":"monthly","sandbox":true}`, Status: 1, Sort: 10},
		{Name: "支付宝官方H5", Code: "alipay", ChannelType: "alipay", Config: alipayCfg, Status: 1, Sort: 20},
		{Name: "南京朗之捷支付宝", Code: "langzhijie", ChannelType: "alipay", Config: langzhijieCfg, Status: 1, Sort: 30},
	}
	for _, c := range builtins {
		var exist PayChannel
		err := db.Where("code = ?", c.Code).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&c).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func WeakAdminPassword(p string) bool {
	p = strings.TrimSpace(p)
	return p == "" || p == DefaultAdminPassword
}

// EnsureAdminPassword 生产启动时轮换仍为 123456 的 admin；未配置强口令则禁用该账号。
func EnsureAdminPassword(db *gorm.DB, bootstrap string, allowDefault bool) error {
	if allowDefault {
		return nil
	}
	var user SysUser
	if err := db.Where("username = ?", "admin").First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if !utils.VerifyPassword(DefaultAdminPassword, user.PasswordHash) {
		return nil
	}
	if WeakAdminPassword(bootstrap) {
		_ = db.Model(&user).Update("status", 0).Error
		return errors.New("admin 仍是默认口令，且未配置 Auth.BootstrapPassword；账号已禁用")
	}
	hash, err := utils.HashPassword(strings.TrimSpace(bootstrap))
	if err != nil {
		return err
	}
	return db.Model(&user).Updates(map[string]interface{}{
		"password_hash": hash,
		"status":        1,
	}).Error
}
