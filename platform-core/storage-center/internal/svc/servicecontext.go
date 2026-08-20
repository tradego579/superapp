package svc

import (
	"context"
	"fmt"
	"time"

	"github.com/lumen/superapp-storage-center/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type ServiceContext struct {
	Config config.Config
	Client *minio.Client
	Bucket string
	Expire time.Duration
}

func NewServiceContext(c config.Config) *ServiceContext {
	client, err := minio.New(c.Storage.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(c.Storage.AccessKey, c.Storage.SecretKey, ""),
		Secure: c.Storage.UseSSL,
	})
	if err != nil {
		panic(fmt.Sprintf("storage-center: minio client init: %v", err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 启动时确认 bucket 存在，不存在就建一个。云 OSS 场景通常 bucket 是提前在
	// 控制台建好的，这一步失败（比如权限不够创建 bucket）只记日志，不阻止服务启动——
	// 后面实际调用 presign 接口时如果 bucket 真的不存在，请求会失败并报错，
	// 不会是"服务假装成功但文件传丢了"这种更危险的情况。
	exists, err := client.BucketExists(ctx, c.Storage.Bucket)
	if err != nil {
		fmt.Printf("[storage-center] check bucket %q failed: %v (启动继续，等实际调用时再报错)\n", c.Storage.Bucket, err)
	} else if !exists {
		if err := client.MakeBucket(ctx, c.Storage.Bucket, minio.MakeBucketOptions{}); err != nil {
			fmt.Printf("[storage-center] create bucket %q failed: %v (启动继续，等实际调用时再报错)\n", c.Storage.Bucket, err)
		}
	}

	expire := time.Duration(c.Storage.PresignExpireSeconds) * time.Second
	if expire <= 0 {
		expire = 15 * time.Minute
	}

	return &ServiceContext{
		Config: c,
		Client: client,
		Bucket: c.Storage.Bucket,
		Expire: expire,
	}
}

// ObjectKey 按 app_id 做前缀隔离：<app_id>/<剩余路径>。是"同一个 bucket 里用
// 前缀分租户"，不是"每个 App 一个 bucket"——后者需要给这个服务的凭据授予建
// bucket 的权限，前缀方案对云 OSS 场景更省事（很多云厂商的 RAM 权限模型里，
// 限制到"某个 bucket 的某个前缀"比动态建 bucket 更容易配置最小权限）。
func ObjectKey(appID, key string) string {
	if appID == "" {
		appID = "_default"
	}
	return appID + "/" + key
}
