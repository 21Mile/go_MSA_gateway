package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

var addr = "127.0.0.1:2002"

func main() {
	rs1 := "http://127.0.0.1:2003/base" //实现将addr的请求转发到rs1下面;需要先启动对应的realserver
	url1, err1 := url.Parse(rs1)
	if err1 != nil {
		log.Fatal(err1)
	}
	proxy := httputil.NewSingleHostReverseProxy(url1)
	log.Println("Starting http server at " + addr)
	//addr,handler(由于proxy实现了httpServe的接口，所以可以作为handler)
	log.Fatal(http.ListenAndServe(addr, proxy))
}
