package model

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

type AppUser struct {
	ID     int64  `gorm:"primaryKey"`
	Mobile string `gorm:"size:20;uniqueIndex"`
	// AppID 多 App 隔离字段，见根目录 docs/开发任务清单.md P3。默认值对齐这个
	// App 在 auth-center/etc/auth-center.yaml 里用的 app_id，跟现状保持一致。
	// 故意没有把 Mobile 的 uniqueIndex 改成 (mobile, app_id) 复合唯一索引——
	// 这张表现在只有一个 App 在用，改复合索引对现有数据没有实际影响，但那是
	// 一次真正的约束变更（不只是加列），需要单独验证，不在这次顺手做。
	AppID     string `gorm:"size:64;default:'photo-idphoto';index"`
	Nickname  string `gorm:"size:64"`
	Avatar    string `gorm:"size:512"`
	Status    int    `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SpecCategory struct {
	ID        int64  `gorm:"primaryKey"`
	Code      string `gorm:"size:64;uniqueIndex"`
	Name      string `gorm:"size:64"`
	Icon      string `gorm:"size:32"`
	Sort      int
	Status    int `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PhotoSpec struct {
	ID         int64  `gorm:"primaryKey"`
	Code       string `gorm:"size:64;uniqueIndex"`
	Name       string `gorm:"size:128"`
	Category   string `gorm:"size:64;index"` // common/travel/id/life/work/exam
	WidthPx    int
	HeightPx   int
	PrintWMm   int
	PrintHMm   int
	BgColor    string `gorm:"size:16"`  // white/blue/red
	BgColors   string `gorm:"size:256"` // JSON string array e.g. ["#FFFFFF","#448AFF"]
	Standard   string `gorm:"size:32"`
	Hot        bool
	Sort       int
	Status     int `gorm:"default:1"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type MemberPlan struct {
	ID          int64   `gorm:"primaryKey"`
	Code        string  `gorm:"size:64;uniqueIndex"`
	Name        string  `gorm:"size:128"`
	Tip         string  `gorm:"size:128"` // per-day copy
	Badge       string  `gorm:"size:64"`
	Price       float64 `gorm:"type:numeric(12,2)"`
	OriginPrice float64 `gorm:"type:numeric(12,2)"`
	RenewPrice  float64 `gorm:"type:numeric(12,2)"`
	TrialDays   int
	PlanType    string `gorm:"size:32"` // week/month/year/trial/life
	Unit        string `gorm:"size:16"` // /周 /月 /年
	Features    string `gorm:"type:text"` // JSON string array
	Popular     bool
	Sort        int
	Status      int `gorm:"default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type AppOrder struct {
	ID       int64  `gorm:"primaryKey"`
	OrderNo  string `gorm:"size:64;uniqueIndex"`
	UserID   int64  `gorm:"index"`
	AppID    string `gorm:"size:64;default:'photo-idphoto';index"` // 见 AppUser.AppID 上的注释
	PlanCode string  `gorm:"size:64"`
	Amount   float64 `gorm:"type:numeric(12,2)"`
	Status   string  `gorm:"size:16"` // pending/paid/cancelled
	Channel  string  `gorm:"size:32"`
	PaidAt    *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

type MemberSubscription struct {
	ID               int64   `gorm:"primaryKey"`
	UserID           int64   `gorm:"index"`
	PlanCode         string  `gorm:"size:64"`
	PlanName         string  `gorm:"size:128"`
	Status           string  `gorm:"size:16"` // trial/active/cancelled/expired
	RenewAmount      float64 `gorm:"type:numeric(12,2)"`
	ProtocolNo       string  `gorm:"size:128"`
	BankCode         string  `gorm:"size:32"`
	SignedAt         *time.Time
	TrialEndAt       *time.Time
	CurrentPeriodEnd *time.Time
	NextChargeAt     *time.Time
	CancelAt         *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type PhotoRecord struct {
	ID           int64  `gorm:"primaryKey"`
	UserID       int64  `gorm:"index"`
	SpecCode     string `gorm:"size:64"`
	SpecName     string `gorm:"size:128"`
	ImageURL     string `gorm:"size:512"`
	OriginalKey  string `gorm:"size:128"`
	OriginalURL  string `gorm:"size:512"`
	BgColor      string `gorm:"size:32"`
	HasWatermark bool
	ProcessMs    int64
	FailReason   string `gorm:"size:256"`
	Kind         string `gorm:"size:16;default:photo"` // photo/tool
	Status       int    `gorm:"default:1"`             // 0=deleted 1=success 2=failed
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ContentBanner struct {
	ID        int64  `gorm:"primaryKey"`
	Title     string `gorm:"size:128"`
	ImageURL  string `gorm:"size:512"`
	Link      string `gorm:"size:512"`
	Sort      int
	Status    int `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ContentAgreement struct {
	ID        int64  `gorm:"primaryKey"`
	Type      string `gorm:"size:32;uniqueIndex"`
	Title     string `gorm:"size:128"`
	Body      string `gorm:"type:text"`
	UpdatedAt time.Time
}

type PayBank struct {
	ID     int64  `gorm:"primaryKey"`
	Code   string `gorm:"size:32;uniqueIndex"`
	Name   string `gorm:"size:64"`
	Color  string `gorm:"size:16"`
	Sort   int
	Status int `gorm:"default:1"`
}

// UsageScenario 首页「按用途选择」，对齐 uniapp mock.js usageScenarios
type UsageScenario struct {
	ID          int64  `gorm:"primaryKey"`
	Code        string `gorm:"size:64;uniqueIndex"`
	Name        string `gorm:"size:64"`
	Description string `gorm:"size:128"` // 避免 PG 保留字 desc
	Icon        string `gorm:"size:16"`
	Bg          string `gorm:"size:16"`
	Color       string `gorm:"size:16"`
	Sort        int
	Status      int `gorm:"default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&AppUser{},
		&SpecCategory{},
		&PhotoSpec{},
		&MemberPlan{},
		&AppOrder{},
		&MemberSubscription{},
		&PhotoRecord{},
		&ContentBanner{},
		&ContentAgreement{},
		&PayBank{},
		&UsageScenario{},
	)
}

func jsonStrings(ss []string) string {
	b, _ := json.Marshal(ss)
	return string(b)
}

func ParseJSONStrings(s string) []string {
	if s == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return []string{}
	}
	return out
}

func Seed(db *gorm.DB) error {
	return SeedCatalog(db)
}

// SeedCatalog 幂等 upsert 运营目录数据，对齐 uniapp pages/zjz/common/mock.js
func SeedCatalog(db *gorm.DB) error {
	cats := []SpecCategory{
		{Code: "common", Name: "常用", Icon: "common", Sort: 1, Status: 1},
		{Code: "travel", Name: "出行", Icon: "travel", Sort: 2, Status: 1},
		{Code: "id", Name: "证件", Icon: "id", Sort: 3, Status: 1},
		{Code: "life", Name: "生活", Icon: "life", Sort: 4, Status: 1},
		{Code: "work", Name: "职场", Icon: "work", Sort: 5, Status: 1},
		{Code: "exam", Name: "考试专区", Icon: "exam", Sort: 6, Status: 1},
		{Code: "custom", Name: "自定义规格", Icon: "custom", Sort: 7, Status: 1},
	}
	for _, c := range cats {
		if err := upsertByCode(db, &c, "code"); err != nil {
			return err
		}
	}
	// 旧分类下线（保留行，避免外键/历史引用断裂）
	_ = db.Model(&SpecCategory{}).Where("code IN ?", []string{"personal", "visa"}).Update("status", 0).Error

	defaultColors := jsonStrings([]string{"#FFFFFF", "#448AFF", "#E53935", "#78909C"})
	threeColors := jsonStrings([]string{"#FFFFFF", "#448AFF", "#E53935"})

	specs := []PhotoSpec{
		// 首页常用规格（hot）
		{Code: "1-inch", Name: "一寸", Category: "common", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 1, Status: 1},
		{Code: "2-inch", Name: "二寸", Category: "common", WidthPx: 413, HeightPx: 579, PrintWMm: 35, PrintHMm: 49, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 2, Status: 1},
		{Code: "civil", Name: "公务员", Category: "work", WidthPx: 413, HeightPx: 531, PrintWMm: 35, PrintHMm: 45, BgColor: "white", BgColors: threeColors, Standard: "国标", Hot: true, Sort: 3, Status: 1},
		{Code: "teacher", Name: "教资", Category: "exam", WidthPx: 360, HeightPx: 480, PrintWMm: 30, PrintHMm: 41, BgColor: "white", BgColors: threeColors, Standard: "国标", Hot: true, Sort: 4, Status: 1},

		// 列表页 mock fallback
		{Code: "1inch-w", Name: "一寸白底", Category: "common", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 10, Status: 1},
		{Code: "1inch-b", Name: "一寸蓝底", Category: "common", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "blue", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 11, Status: 1},
		{Code: "1inch-r", Name: "一寸红底", Category: "common", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "red", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 12, Status: 1},
		{Code: "2inch-w", Name: "二寸白底", Category: "common", WidthPx: 413, HeightPx: 579, PrintWMm: 35, PrintHMm: 49, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 13, Status: 1},
		{Code: "2inch-b", Name: "二寸蓝底", Category: "common", WidthPx: 413, HeightPx: 579, PrintWMm: 35, PrintHMm: 49, BgColor: "blue", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 14, Status: 1},
		{Code: "small-1", Name: "小一寸", Category: "common", WidthPx: 260, HeightPx: 378, PrintWMm: 22, PrintHMm: 32, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 15, Status: 1},
		{Code: "large-1", Name: "大一寸", Category: "common", WidthPx: 390, HeightPx: 567, PrintWMm: 33, PrintHMm: 48, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 16, Status: 1},
		{Code: "large-2", Name: "大二寸", Category: "common", WidthPx: 413, HeightPx: 626, PrintWMm: 35, PrintHMm: 53, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: true, Sort: 17, Status: 1},
		{Code: "small-2", Name: "小二寸", Category: "common", WidthPx: 413, HeightPx: 531, PrintWMm: 35, PrintHMm: 45, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 18, Status: 1},
		{Code: "3-inch", Name: "三寸", Category: "common", WidthPx: 650, HeightPx: 992, PrintWMm: 55, PrintHMm: 84, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 19, Status: 1},
		{Code: "5-inch", Name: "五寸", Category: "common", WidthPx: 1051, HeightPx: 1500, PrintWMm: 89, PrintHMm: 127, BgColor: "white", BgColors: defaultColors, Standard: "国标", Hot: false, Sort: 20, Status: 1},

		{Code: "passport", Name: "护照照片", Category: "travel", WidthPx: 390, HeightPx: 567, PrintWMm: 33, PrintHMm: 48, BgColor: "white", BgColors: threeColors, Standard: "国际", Hot: true, Sort: 30, Status: 1},
		{Code: "visa-us", Name: "美国签证", Category: "travel", WidthPx: 600, HeightPx: 600, PrintWMm: 51, PrintHMm: 51, BgColor: "white", BgColors: threeColors, Standard: "美国", Hot: true, Sort: 31, Status: 1},
		{Code: "visa-jp", Name: "日本签证", Category: "travel", WidthPx: 413, HeightPx: 531, PrintWMm: 35, PrintHMm: 45, BgColor: "white", BgColors: threeColors, Standard: "日本", Hot: false, Sort: 32, Status: 1},

		{Code: "driving", Name: "驾驶证照片", Category: "id", WidthPx: 260, HeightPx: 378, PrintWMm: 22, PrintHMm: 32, BgColor: "white", BgColors: threeColors, Standard: "国标", Hot: false, Sort: 40, Status: 1},
		{Code: "id-front", Name: "身份证人像", Category: "id", WidthPx: 358, HeightPx: 441, PrintWMm: 26, PrintHMm: 32, BgColor: "white", BgColors: threeColors, Standard: "国标", Hot: true, Sort: 41, Status: 1},

		{Code: "social", Name: "社保照片", Category: "life", WidthPx: 358, HeightPx: 441, PrintWMm: 26, PrintHMm: 32, BgColor: "blue", BgColors: threeColors, Standard: "国标", Hot: false, Sort: 50, Status: 1},
		{Code: "student", Name: "学生证照片", Category: "life", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "blue", BgColors: threeColors, Standard: "通用", Hot: false, Sort: 51, Status: 1},
		{Code: "marriage", Name: "结婚登记照", Category: "life", WidthPx: 626, HeightPx: 413, PrintWMm: 60, PrintHMm: 40, BgColor: "red", BgColors: threeColors, Standard: "国标", Hot: false, Sort: 52, Status: 1},

		{Code: "resume-1", Name: "简历照（一寸）", Category: "work", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "white", BgColors: defaultColors, Standard: "通用", Hot: true, Sort: 60, Status: 1},
		{Code: "resume-2", Name: "简历照（二寸）", Category: "work", WidthPx: 402, HeightPx: 567, PrintWMm: 34, PrintHMm: 48, BgColor: "white", BgColors: defaultColors, Standard: "通用", Hot: true, Sort: 61, Status: 1},
		{Code: "resume-w", Name: "简历照白底", Category: "work", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "white", BgColors: defaultColors, Standard: "通用", Hot: false, Sort: 62, Status: 1},
		{Code: "resume-b", Name: "简历照蓝底", Category: "work", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "blue", BgColors: defaultColors, Standard: "通用", Hot: true, Sort: 63, Status: 1},
		{Code: "exam-teacher", Name: "教师资格证", Category: "exam", WidthPx: 295, HeightPx: 413, PrintWMm: 25, PrintHMm: 35, BgColor: "white", BgColors: threeColors, Standard: "国标", Hot: true, Sort: 70, Status: 1},
	}
	for _, s := range specs {
		if err := upsertByCode(db, &s, "code"); err != nil {
			return err
		}
	}

	plans := []MemberPlan{
		{
			Code: "week", Name: "周卡", Tip: "0.99元/天", Badge: "", Price: 6.9, OriginPrice: 9.9, RenewPrice: 6.9,
			TrialDays: 0, PlanType: "week", Unit: "/周", Features: jsonStrings([]string{"10张/天", "5种背景色"}), Popular: false, Sort: 1, Status: 1,
		},
		{
			Code: "month", Name: "月卡", Tip: "0.56元/天", Badge: "最受欢迎", Price: 16.9, OriginPrice: 29.9, RenewPrice: 16.9,
			TrialDays: 0, PlanType: "month", Unit: "/月", Features: jsonStrings([]string{"无限制作", "全部背景色", "高清下载"}), Popular: true, Sort: 2, Status: 1,
		},
		{
			Code: "year", Name: "年卡", Tip: "0.24元/天", Badge: "", Price: 88, OriginPrice: 199, RenewPrice: 88,
			TrialDays: 0, PlanType: "year", Unit: "/年", Features: jsonStrings([]string{"无限制作", "全部背景色", "高清下载", "专属模板"}), Popular: false, Sort: 3, Status: 1,
		},
	}
	for _, p := range plans {
		if err := upsertByCode(db, &p, "code"); err != nil {
			return err
		}
	}
	_ = db.Model(&MemberPlan{}).Where("code IN ?", []string{"trial", "life"}).Update("status", 0).Error

	banks := []PayBank{
		{Code: "icbc", Name: "中国工商银行", Color: "#C8161E", Sort: 1, Status: 1},
		{Code: "ccb", Name: "中国建设银行", Color: "#003B8F", Sort: 2, Status: 1},
		{Code: "abc", Name: "中国农业银行", Color: "#00866F", Sort: 3, Status: 1},
		{Code: "boc", Name: "中国银行", Color: "#C8161E", Sort: 4, Status: 1},
		{Code: "psbc", Name: "中国邮政储蓄银行", Color: "#007E3E", Sort: 5, Status: 1},
		{Code: "bcm", Name: "交通银行", Color: "#003B8F", Sort: 6, Status: 1},
		{Code: "citic", Name: "中信银行", Color: "#C8161E", Sort: 7, Status: 1},
		{Code: "cib", Name: "兴业银行", Color: "#003B8F", Sort: 8, Status: 1},
		{Code: "mybank", Name: "网商银行", Color: "#1677FF", Sort: 9, Status: 1},
		{Code: "pab", Name: "平安银行", Color: "#EA5404", Sort: 10, Status: 1},
		{Code: "cmbc", Name: "中国民生银行", Color: "#5B2C90", Sort: 11, Status: 1},
	}
	for _, b := range banks {
		if err := upsertByCode(db, &b, "code"); err != nil {
			return err
		}
	}

	agreements := []ContentAgreement{
		{Type: "user", Title: "用户协议", Body: "欢迎使用最美电子证件照。请遵守相关法律法规，合理使用本服务。"},
		{Type: "privacy", Title: "隐私政策", Body: "我们仅在提供证件照制作服务所必需的范围内处理您的照片与账号信息，并支持您删除历史作品。"},
		{Type: "collect", Title: "个人信息收集清单", Body: "可能收集：手机号、设备信息、相册选中图片、支付订单信息。"},
		{Type: "share", Title: "第三方信息共享清单", Body: "可能共享给：短信服务商、支付渠道（宝付）、运营商一键登录服务商。"},
		{Type: "member", Title: "会员服务协议", Body: "会员权益含无水印导出、美颜、换装等。试用到期后按公示价格自动续费，可随时在订阅管理中取消。"},
	}
	for _, a := range agreements {
		var existing ContentAgreement
		err := db.Where("type = ?", a.Type).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&a).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if err := db.Model(&existing).Updates(map[string]interface{}{
			"title": a.Title, "body": a.Body,
		}).Error; err != nil {
			return err
		}
	}

	scenarios := []UsageScenario{
		{Code: "resume", Name: "求职简历", Description: "简历 · 入职", Icon: "💼", Bg: "#EEF0FF", Color: "#5C6BC0", Sort: 1, Status: 1},
		{Code: "exam", Name: "考试报名", Description: "考试 · 报名", Icon: "📋", Bg: "#E0F2F1", Color: "#26A69A", Sort: 2, Status: 1},
		{Code: "passport", Name: "护照签证", Description: "出国 · 签证", Icon: "✈️", Bg: "#FCE4EC", Color: "#EC407A", Sort: 3, Status: 1},
		{Code: "student", Name: "学生证件", Description: "学生证 · 校园卡", Icon: "🎓", Bg: "#FFF8E1", Color: "#FFA000", Sort: 4, Status: 1},
		{Code: "idcard", Name: "身份证件", Description: "身份证 · 驾驶证", Icon: "🪪", Bg: "#FBE9E7", Color: "#FF7043", Sort: 5, Status: 1},
		{Code: "social", Name: "社保医保", Description: "政务 · 社保", Icon: "🛡️", Bg: "#E8EAF6", Color: "#5C6BC0", Sort: 6, Status: 1},
		{Code: "marriage", Name: "婚姻登记", Description: "结婚证 · 情侣照", Icon: "❤️", Bg: "#FCE4EC", Color: "#EC407A", Sort: 7, Status: 1},
		{Code: "vehicle", Name: "车辆证件", Description: "行驶证 · 驾驶证", Icon: "🚗", Bg: "#E0F2F1", Color: "#26A69A", Sort: 8, Status: 1},
	}
	for _, s := range scenarios {
		if err := upsertByCode(db, &s, "code"); err != nil {
			return err
		}
	}

	var bannerN int64
	db.Model(&ContentBanner{}).Count(&bannerN)
	if bannerN == 0 {
		banners := []ContentBanner{
			{Title: "全新升级", ImageURL: "/static/zjz/splash-illust.png", Link: "/pages/zjz/member/plans", Sort: 1, Status: 1},
			{Title: "常用规格", ImageURL: "/static/zjz/hero-life-to-id.jpg", Link: "/pages/zjz/spec/list", Sort: 2, Status: 1},
		}
		if err := db.Create(&banners).Error; err != nil {
			return err
		}
	}
	return nil
}

// upsertByCode 按唯一 code 字段幂等写入（Create or Updates）
func upsertByCode(db *gorm.DB, row interface{}, codeField string) error {
	switch v := row.(type) {
	case *SpecCategory:
		var existing SpecCategory
		err := db.Where("code = ?", v.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return db.Create(v).Error
		}
		if err != nil {
			return err
		}
		return db.Model(&existing).Updates(map[string]interface{}{
			"name": v.Name, "icon": v.Icon, "sort": v.Sort, "status": v.Status,
		}).Error
	case *PhotoSpec:
		var existing PhotoSpec
		err := db.Where("code = ?", v.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return db.Create(v).Error
		}
		if err != nil {
			return err
		}
		return db.Model(&existing).Updates(map[string]interface{}{
			"name": v.Name, "category": v.Category,
			"width_px": v.WidthPx, "height_px": v.HeightPx,
			"print_w_mm": v.PrintWMm, "print_h_mm": v.PrintHMm,
			"bg_color": v.BgColor, "bg_colors": v.BgColors, "standard": v.Standard,
			"hot": v.Hot, "sort": v.Sort, "status": v.Status,
		}).Error
	case *MemberPlan:
		var existing MemberPlan
		err := db.Where("code = ?", v.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return db.Create(v).Error
		}
		if err != nil {
			return err
		}
		return db.Model(&existing).Updates(map[string]interface{}{
			"name": v.Name, "tip": v.Tip, "badge": v.Badge,
			"price": v.Price, "origin_price": v.OriginPrice, "renew_price": v.RenewPrice,
			"trial_days": v.TrialDays, "plan_type": v.PlanType, "unit": v.Unit,
			"features": v.Features, "popular": v.Popular, "sort": v.Sort, "status": v.Status,
		}).Error
	case *PayBank:
		var existing PayBank
		err := db.Where("code = ?", v.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return db.Create(v).Error
		}
		if err != nil {
			return err
		}
		return db.Model(&existing).Updates(map[string]interface{}{
			"name": v.Name, "color": v.Color, "sort": v.Sort, "status": v.Status,
		}).Error
	case *UsageScenario:
		var existing UsageScenario
		err := db.Where("code = ?", v.Code).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return db.Create(v).Error
		}
		if err != nil {
			return err
		}
		return db.Model(&existing).Updates(map[string]interface{}{
			"name": v.Name, "description": v.Description, "icon": v.Icon,
			"bg": v.Bg, "color": v.Color, "sort": v.Sort, "status": v.Status,
		}).Error
	default:
		_ = codeField
		return errors.New("unsupported upsert type")
	}
}
