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

	"github.com/e421083458/gateway_demo/proxy/zookeeper"
)

func main() {
	rs1 := &RealServer{Addr: "127.0.0.1:2003"}
	rs1.Run()
	time.Sleep(2 * time.Second)
	rs2 := &RealServer{Addr: "127.0.0.1:2004"}
	rs2.Run()
	time.Sleep(2 * time.Second)
	rs3 := &RealServer{Addr: "127.0.0.1:2005"}
	rs3.Run()
	rs4 := &RealServer{Addr: "127.0.0.1:2006"}
	rs4.Run()
	//监听关闭信号
	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
}

type RealServer struct {
	Addr string
}

func (r *RealServer) Run() {
	log.Println("Starting httpserver at " + r.Addr)
	mux := http.NewServeMux()
	mux.HandleFunc("/", r.HelloHandler) //没有匹配的路径会默认匹配到这里
	mux.HandleFunc("/base/error", r.ErrorHandler)
	mux.HandleFunc("/timeout", r.TimeoutHandler)
	server := &http.Server{
		Addr:         r.Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,
	}
	go func() {
		//注册zk节点
		zkManager := zookeeper.NewZkManager([]string{"127.0.0.1:2181"})
		err := zkManager.GetConnect()
		if err != nil {
			log.Printf(" connect zk error: %s ", err)
		}
		defer zkManager.Close()
		err = zkManager.RegistServerPath("/real_server", r.Addr)
		if err != nil {
			log.Printf(" regist node error: %s ", err)
		}
		zlist, err := zkManager.GetServerListByPath("/real_server")
		log.Println(zlist)
		log.Fatal(server.ListenAndServe())
	}()
}

func (r *RealServer) HelloHandler(w http.ResponseWriter, req *http.Request) {
	upath := fmt.Sprintf("http://%s%s\n", r.Addr, req.URL.Path)
	realIP := fmt.Sprintf("RemoteAddr=%s,X-Forwarded-For=%v,X-Real-Ip=%v\n", req.RemoteAddr, req.Header.Get("X-Forwarded-For"), req.Header.Get("X-Real-Ip"))
	header := fmt.Sprintf("headers =%v\n", req.Header)
	io.WriteString(w, "hello! this is real server.\n")
	io.WriteString(w, upath)
	io.WriteString(w, realIP)
	io.WriteString(w, header)
	// 写入一句hello

}

func (r *RealServer) ErrorHandler(w http.ResponseWriter, req *http.Request) {
	upath := "error handler"
	w.WriteHeader(500)
	io.WriteString(w, upath)
}

func (r *RealServer) TimeoutHandler(w http.ResponseWriter, req *http.Request) {
	upath := "timeout handler"
	time.Sleep(6 * time.Second) //超时时间(经过这段时间后返回)
	w.WriteHeader(200)          //返回状态码
	io.WriteString(w, upath)
}
