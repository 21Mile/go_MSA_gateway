package main

import (
	"flag"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/http_proxy_router"
	"github.com/21Mile/go_MSA_gateway/router"
	"github.com/21Mile/go_MSA_gateway/tcp_proxy_router"

	"github.com/e421083458/golang_common/lib"
)

// @params endpoint dashboard后台管理 server代理服务器
var (
	endpoint = flag.String("endpoint", "", "input endpoint like dashboard or server")
	// config   = flag.String("config", "", "input endpoint like ./conf/dev") //lib库里已经重复定义了
)

// http://127.0.0.1:8880/swagger/index.html ：swagger的地址
func main() {

	flag.Parse()
	if *endpoint == "" {
		flag.Usage() //自动打印错误提示
		os.Exit(1)
	}

	// 如果configPath为空，那么会从命令行中读取
	lib.InitModule("./conf/dev/", []string{"base", "mysql", "redis"}) //调用的是测试分支的config
	defer lib.Destroy()
	// 日志设置
	if lib.GetBoolConf("base.log.console_writer.on") {
		log.SetOutput(os.Stderr) // 或 os.Stdout
	} else {
		log.SetOutput(io.Discard) // 丢弃所有日志输出
	}

	if *endpoint == "dashboard" {
		//后端：后台管理+大盘的业务逻辑
		// 这里调用的是脚手架里的http服务器，默认的工具
		router.HttpServerRun()
		// 优雅关闭：监听信号，关闭Go应用程序
		quit := make(chan os.Signal)
		signal.Notify(quit, syscall.SIGKILL, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		router.HttpServerStop()
	} else {
		// 网关：代理服务器的逻辑
		dao.ServiceManagerHandler.LoadOnce() //加载服务列表
		dao.AppManagerHandler.LoadOnce()
		log.Println("start server")
		go func() {
			// 协程的方式启动
			http_proxy_router.HttpServerRun()
		}()

		go func() {
			// 协程的方式启动
			http_proxy_router.HttpsServerRun()
		}()
		go func() {
			tcp_proxy_router.TcpServerRun()
		}()

		// 优雅关闭：监听信号，关闭Go应用程序
		quit := make(chan os.Signal)
		signal.Notify(quit, syscall.SIGKILL, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		tcp_proxy_router.TcpServerStop()
		http_proxy_router.HttpServerStop()
		http_proxy_router.HttpsServerStop()

	}

}
