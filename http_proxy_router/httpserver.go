package http_proxy_router

import (
	"context"
	"log"
	"net/http"
	"github.com/21Mile/go_MSA_gateway/certs"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"time"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
)

var (
	HttpSrvHandler  *http.Server
	HttpsSrvHandler *http.Server
)

func HttpServerRun() {
	// gin.SetMode(lib.ConfBase.DebugMode)
	gin.SetMode(lib.GetStringConf("proxy.base.debug_mode"))
	r := InitRouter(middleware.RecoveryMiddleware(), middleware.RequestLog())
	HttpSrvHandler = &http.Server{
		Addr:           lib.GetStringConf("proxy.http.addr"),
		Handler:        r,
		ReadTimeout:    time.Duration(lib.GetIntConf("proxy.http.read_timeout")) * time.Second,
		WriteTimeout:   time.Duration(lib.GetIntConf("proxy.http.write_timeout")) * time.Second,
		MaxHeaderBytes: 1 << uint(lib.GetIntConf("proxy.http.max_header_bytes")),
	}

	log.Printf(" [INFO] HTTP proxy run %s\n", lib.GetStringConf("proxy.http.addr"))
	if err := HttpSrvHandler.ListenAndServe(); err != nil {
		log.Printf(" [ERROR]  HTTP proxy run %s err:%v\n", lib.GetStringConf("proxy.http.addr"), err)
	}

}

func HttpServerStop() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := HttpSrvHandler.Shutdown(ctx); err != nil {
		log.Printf("[ERROR]  HTTPS proxy %v stop err:%v\n", HttpSrvHandler.Addr, err)
	}
	log.Printf("[INFO]  HTTP proxy %v have been stopped\n", HttpSrvHandler.Addr)
}

// --- https 的启动和停止

func HttpsServerRun() {
	// gin.SetMode(lib.ConfBase.DebugMode)
	gin.SetMode(lib.GetStringConf("proxy.base.debug_mode"))
	r := InitRouter(middleware.RecoveryMiddleware(), middleware.RequestLog()) //添加中间件
	HttpsSrvHandler = &http.Server{
		Addr:           lib.GetStringConf("proxy.https.addr"),
		Handler:        r,
		ReadTimeout:    time.Duration(lib.GetIntConf("proxy.https.read_timeout")) * time.Second,
		WriteTimeout:   time.Duration(lib.GetIntConf("proxy.https.write_timeout")) * time.Second,
		MaxHeaderBytes: 1 << uint(lib.GetIntConf("proxy.https.max_header_bytes")),
	}

	log.Printf(" [INFO] HTTPS proxy run %s\n", lib.GetStringConf("proxy.https.addr"))
	//HTTPS 需要设置证书文件
	if err := HttpsSrvHandler.ListenAndServeTLS(certs.Path("server.crt"), certs.Path("server.key")); err != nil {
		log.Printf(" [ERROR]  HTTPS proxy run %s err:%v\n", lib.GetStringConf("proxy.https.addr"), err)
	}

}

func HttpsServerStop() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := HttpsSrvHandler.Shutdown(ctx); err != nil {
		log.Printf("[ERROR]  HTTPS proxy %v stop err:%v\n", HttpsSrvHandler.Addr, err)
	}
	log.Printf("[INFO]  HTTPS proxy %v have been stopped\n", HttpsSrvHandler.Addr)
}
