module github.com/lumen/superapp-incense-wish

go 1.25

require (
	github.com/lumen/superapp-shared-go v0.0.0
	github.com/zeromicro/go-zero v1.7.3
	gorm.io/driver/postgres v1.5.9
	gorm.io/gorm v1.25.12
)

replace github.com/lumen/superapp-shared-go => ../../../shared-libs/go
