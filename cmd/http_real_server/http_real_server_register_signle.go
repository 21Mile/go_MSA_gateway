// single_server.go
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/e421083458/gateway_demo/proxy/zookeeper" // 确保路径正确
)

var addr = flag.String("addr", "", "Address to listen on (e.g., :2007)")

func main() {
	flag.Parse()
	if *addr == "" {
		log.Fatal("Please provide -addr flag (e.g., -addr :2007)")
	}

	// 去掉开头的冒号，方便处理
	port := *addr
	if port[0] == ':' {
		port = port[1:]
	}

	server := &RealServer{Addr: "127.0.0.1:" + port}
	server.Run()

	// 监听关闭信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down server on", *addr, "...")
	server.Shutdown()
}

type RealServer struct {
	Addr string
	srv  *http.Server
	wg   sync.WaitGroup
}

func (r *RealServer) Run() {
	log.Println("Starting httpserver at " + r.Addr)
	mux := http.NewServeMux()
	mux.HandleFunc("/", r.HelloHandler)
	mux.HandleFunc("/base/error", r.ErrorHandler)

	r.srv = &http.Server{
		Addr:         r.Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,
	}

	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		// 注册到Zookeeper
		zkManager := zookeeper.NewZkManager([]string{"127.0.0.1:2181"})
		err := zkManager.GetConnect()
		if err != nil {
			log.Printf(" connect zk error: %s ", err)
			return // 或者 os.Exit(1) 如果这是关键错误
		}
		defer zkManager.Close()
		err = zkManager.RegistServerPath("/real_server", r.Addr)
		if err != nil {
			log.Printf(" regist node error: %s ", err)
		}
		zlist, err := zkManager.GetServerListByPath("/real_server")
		if err == nil {
			log.Println("Current servers in ZK:", zlist)
		}

		// 启动HTTP服务
		if err := r.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start or stopped unexpectedly: %v", err)
		}
	}()
}

func (r *RealServer) Shutdown() {
	if r.srv == nil {
		return
	}

	// 创建一个带超时的上下文用于关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 优雅关闭HTTP服务器
	if err := r.srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// 等待goroutine完成
	r.wg.Wait()

	log.Println("Server on", r.Addr, "exited")
}

func (r *RealServer) HelloHandler(w http.ResponseWriter, req *http.Request) {
	upath := fmt.Sprintf("http://%s%s\n", r.Addr, req.URL.Path)
	realIP := fmt.Sprintf("RemoteAddr=%s,X-Forwarded-For=%v,X-Real-Ip=%v\n", req.RemoteAddr, req.Header.Get("X-Forwarded-For"), req.Header.Get("X-Real-Ip"))
	header := fmt.Sprintf("headers =%v\n", req.Header)
	io.WriteString(w, "hello! this is a DYNAMIC real server.\n") // 区分一下
	io.WriteString(w, upath)
	io.WriteString(w, realIP)
	io.WriteString(w, header)
}

func (r *RealServer) ErrorHandler(w http.ResponseWriter, req *http.Request) {
	upath := "error handler"
	w.WriteHeader(500)
	io.WriteString(w, upath)
}
