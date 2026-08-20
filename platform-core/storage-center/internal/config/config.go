package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Storage struct {
		// Endpoint 不带协议前缀，例如 "127.0.0.1:9000"（MinIO 默认端口）或
		// 云 OSS 的 S3 兼容 endpoint（阿里云 OSS/腾讯云 COS 都提供 S3 兼容接口，
		// 理论上也能直接用这个服务，没有实测过）
		Endpoint  string
		AccessKey string
		SecretKey string
		UseSSL    bool `json:",default=false"`
		Bucket    string
		// PublicBaseURL 公开读取用的域名前缀（比如挂了 CDN/反代之后的地址）。
		// 留空的话下载走 PresignedGetObject 签名 URL（私有读）。
		PublicBaseURL string `json:",optional"`
		// PresignExpireSeconds 直传/下载签名 URL 的有效期，默认 15 分钟
		PresignExpireSeconds int64 `json:",default=900"`
	}
}
