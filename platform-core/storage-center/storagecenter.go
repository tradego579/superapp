package main

import (
	"flag"
	"fmt"

	"github.com/lumen/superapp-storage-center/internal/config"
	"github.com/lumen/superapp-storage-center/internal/handler"
	"github.com/lumen/superapp-storage-center/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/storage-center.yaml", "config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)

	handler.RegisterRoutes(server, svcCtx)

	fmt.Printf("Starting storage-center at %s:%d ...\n", c.Host, c.Port)
	server.Start()
}
