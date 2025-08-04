package main

import (
	"log"
	"net/http"
	"time"

	"golang.org/x/net/http2"
)

func (r *RealServer) Run() {
	log.Println("Starting httpserver at " + r.Addr)
	mux := http.NewServeMux()
	mux.HandleFunc("/", r.HelloHandler)
	mux.HandleFunc("/base/error", r.ErrorHandler)
	server := &http.Server{
		Addr:         r.Addr,
		WriteTimeout: time.Second * 3,
		Handler:      mux,
	}

	go func() {
		http2.ConfigureServer(server, &http2.Server{})                                                //指定要建立http2服务器
		log.Fatal(server.ListenAndServeTLS(testdata.Path("server.crt"), testdata.Path("server.key"))) //第一个参数是证书，第二个参数是私钥
	}()
}
func main() {

}
