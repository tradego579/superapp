package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/jishijipu/jishijipu-admin/admin-api/internal/config"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/handler"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/admin-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	svcCtx := svc.NewServiceContext(c)
	handler.RegisterRoutes(server, svcCtx)

	fmt.Printf("Starting admin-api server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func init() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":0,"message":"ok"}`))
	})
}
