package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	rs1 := &RealServer{Addr: "127.0.0.1:2003"}
	rs2 := &RealServer{Addr: "127.0.0.1:2004"}
	rs1.Run()
	rs2.Run()
	//监听关闭信号
	quit := make(chan os.Signal) //优雅退出（graceful shutdown)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit //主协程阻塞在这里，直到收到信号，才会继续执行后续逻辑(退出main函数，相当于实现join的逻辑)

	//执行测试
	//curl 'http://127.0.0.1:2003/hello/goo?abc=11'
}

// 实现 RealServer
type RealServer struct {
	Addr string
}

func (r *RealServer) Run() {
	log.Println("Starting http server at+", r.Addr)
	mux := http.NewServeMux()           //http的路由器
	mux.HandleFunc("/", r.HelloHandler) //默认路由
	mux.HandleFunc("/base/error", r.ErrorHandler)
	server := &http.Server{
		Addr:         r.Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,
	}
	go func() { //启动协程，后台监听
		log.Fatal(server.ListenAndServe())
	}()

}
func (r *RealServer) HelloHandler(rw http.ResponseWriter, req *http.Request) {
	upath := fmt.Sprintf("http://%s%s\n", r.Addr, req.URL.Path)
	io.WriteString(rw, upath)
}
func (r *RealServer) ErrorHandler(rw http.ResponseWriter, req *http.Request) {
	upath := "error handler"
	rw.WriteHeader(http.StatusNotFound)
	io.WriteString(rw, upath)
}
