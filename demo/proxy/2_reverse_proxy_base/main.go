package main

import (
	"bufio"
	"log"
	"net/http"
	"net/url"
)

var (
	proxy_addr = "http://127.0.0.1:2003" //代理地址
	port       = "2002"                  //服务端口
)

func handler(rw http.ResponseWriter, req *http.Request) {
	//解析代理地址
	proxy, err := url.Parse(proxy_addr) //解析代理的地址
	req.URL.Scheme = proxy.Scheme
	req.URL.Host = proxy.Host //修改req到目标地址
	transport := http.DefaultTransport
	resp, err := transport.RoundTrip(req) //关键：Roundtrip
	defer resp.Body.Close()               //关闭连接
	if err != nil {
		log.Println("error")
		return
	}
	//把下游请求返回给上游
	for k, v := range resp.Header {
		for _, value := range v {
			rw.Header().Add(k, value)
		}
	}
	//写入Body
	// 	io.Copy(rw, resp.Body) //标准写法
	bufio.NewReader(resp.Body).WriteTo(rw) //带缓冲区的写法：更加适用于小片频繁数据的写法

}

// curl 'http://127.0.0.1:2002/sdadas?aaa=1' //会转发到2003的realserver进行处理
func main() {
	http.HandleFunc("/", handler) //处理代理请求
	log.Println("Start serving on port " + port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
