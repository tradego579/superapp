package main

import (
	"flag"
	"fmt"

	"github.com/lumen/superapp-health-recorder/internal/config"
	"github.com/lumen/superapp-health-recorder/internal/handler"
	"github.com/lumen/superapp-health-recorder/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/health-recorder.yaml", "config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf, rest.WithCorsHeaders("Content-Type, Authorization, X-Guest-Id"))
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)

	handler.RegisterRoutes(server, svcCtx)

	fmt.Printf("Starting health-recorder at %s:%d ...\n", c.Host, c.Port)
	server.Start()
}
