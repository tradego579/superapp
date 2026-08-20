package main

import (
	"flag"
	"fmt"

	"github.com/lumen/photo/photo-api/internal/ai"
	"github.com/lumen/photo/photo-api/internal/config"
	"github.com/lumen/photo/photo-api/internal/handler"
	"github.com/lumen/photo/photo-api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/photo-api.yaml", "config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf, rest.WithCorsHeaders("Content-Type, Authorization, platform"))
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)

	// 初始化 AI 能力（onnxruntime 动态库 + 人脸级联）；失败仅记日志，服务照常启动
	ai.Init(ai.Config{
		ModelPath:   c.AI.ModelPath,
		ORTLibPath:  c.AI.ORTLibPath,
		CascadePath: c.AI.CascadePath,
		MaxSide:     c.AI.MaxSide,
	})

	handler.RegisterRoutes(server, svcCtx)

	fmt.Printf("Starting photo-api at %s:%d ...\n", c.Host, c.Port)
	server.Start()
}
