package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

type Pxy struct {
}

func (p *Pxy) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	fmt.Printf("Received request: %s %s %s", req.Method, req.Host, req.RemoteAddr)
	tsp := http.DefaultTransport
	outReq := new(http.Request)
	*outReq = *req //浅拷贝
	if clientIP, _, err := net.SplitHostPort(req.RemoteAddr); err != nil {
		//忽略的第二个参数是port，因为我们并不关心client的req是从哪个port发送的
		if prior, ok := outReq.Header["X-forwarded-For"]; ok {
			//将prior由字符串切片，转换为以", "为分割的字符串
			clientIP = strings.Join(prior, ", ") + ", " + clientIP //加上一个逗号
		}
		outReq.Header.Set("X-forwarded-For", clientIP)
		fmt.Println("clientIP:", clientIP)
	} else {
		log.Fatal("获取客户端ip失败")
	}

	//2.请求下游
	res, err := tsp.RoundTrip(outReq)
	if err != nil {
		log.Fatal("获取下游响应失败")
	}
	//写回客户端
	for k, v := range res.Header {
		//处理一对多的关系
		for _, val := range v {
			rw.Header().Add(k, val)
		}
	}
	//添加状态码
	rw.WriteHeader(res.StatusCode)
	io.Copy(rw, res.Body)
	res.Body.Close() //关闭下游连接
}

func main() {
	fmt.Println("serve on:8089")
	http.Handle("/", &Pxy{})
	log.Fatal(http.ListenAndServe("0.0.0.0:8089", nil))
}
