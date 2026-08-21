module github.com/lumen/superapp-payment-center

go 1.25

require (
	github.com/google/uuid v1.6.0
	github.com/lumen/superapp-shared-go v0.0.0
	github.com/zeromicro/go-zero v1.7.3
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.6.0 // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/crypto v0.28.0 // indirect
	golang.org/x/sync v0.8.0 // indirect
	golang.org/x/text v0.19.0 // indirect
	gorm.io/driver/postgres v1.5.9 // indirect
	gorm.io/gorm v1.25.12 // indirect
)

// 本地开发阶段：shared-go-libs 还没发布到私有 registry，先用相对路径 replace 到
// 同一个 superApp 目录下的 shared-libs/go。写法照抄 auth-center/photo-idphoto/api
// 的同一条 replace。
replace github.com/lumen/superapp-shared-go => ../../shared-libs/go
