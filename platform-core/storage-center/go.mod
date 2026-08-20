module github.com/lumen/superapp-storage-center

go 1.25

require (
	github.com/google/uuid v1.6.0
	github.com/lumen/superapp-shared-go v0.0.0
	github.com/minio/minio-go/v7 v7.0.77
	github.com/zeromicro/go-zero v1.7.3
)

// 本地开发阶段：shared-go-libs 还没发布到私有 registry，先用相对路径 replace，
// 写法照抄其它几个服务的同一条 replace。
replace github.com/lumen/superapp-shared-go => ../../shared-libs/go
