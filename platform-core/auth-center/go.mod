module github.com/lumen/superapp-auth-center

go 1.25

require (
	github.com/lumen/superapp-shared-go v0.0.0
	github.com/zeromicro/go-zero v1.7.3
	gorm.io/driver/postgres v1.5.9
	gorm.io/gorm v1.25.12
)

// 本地开发阶段：shared-go-libs 还没发布到私有 registry，先用相对路径 replace 到
// 同一个 superApp 目录下的 shared-libs/go。等发布版本号后，把这行删掉，
// 上面的 require 改成具体版本号即可（不需要改任何调用代码）。写法照抄
// apps/photo-idphoto/api/go.mod 和 admin-api/go.mod 里的同一条 replace。
replace github.com/lumen/superapp-shared-go => ../../shared-libs/go
