package main

import (
	"base/loadbalance"
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

var (
	addr = "127.0.0.1:2002"
)

 

// 两个问题：几个关键的流程没有搞明白+ 一致性哈希的负载均衡还是有点问题

func main() {
	rb := loadbalance.LoadBalanceFactory(loadbalance.LbRoundRobin) //工厂方法
	//下游服务
	if err := rb.Add("http://127.0.0.1:2003/base", "10"); err != nil {
		log.Println(err)
	}
	if err := rb.Add("http://127.0.0.1:2004/base", "20"); err != nil {
		log.Println(err)
	}
	serve := NewMultiHostReverseProxy(rb)
	log.Println("Starting http servet at " + addr)
	log.Fatal(http.ListenAndServe(addr, serve))
}

// 分布式反向代理
func NewMultiHostReverseProxy(lb loadbalance.LoadBalance) *httputil.ReverseProxy {

	director := func(req *http.Request) {
		nextAddr, err := lb.Get(req.URL.String()) //基于URL来进行GET(而不是基于客户端IP)
		if err != nil {
			log.Fatal(err)
		}
		target, err := url.Parse(nextAddr)
		if err != nil {
			log.Fatal(err)
		}

		rewriteRequestURL(req, target)
	}

	// 设置自定义函数->实现简单的内容重写功能
	modifyFunc := func(res *http.Response) error {
		if res.StatusCode != http.StatusOK {
			oldPayLoad, err := io.ReadAll(res.Body)
			if err != nil {
				return err
			}
			//追加一部分内容
			newPayLoad := []byte("hello " + string(oldPayLoad))
			//将新的内容回写到res里
			res.Body = io.NopCloser(bytes.NewBuffer(newPayLoad))
			//调整content_len
			res.ContentLength = int64(len(newPayLoad))
			//同步往Header里添加字段
			res.Header.Set("Content-Length", fmt.Sprint(len(newPayLoad)))

			// 写出日志
			fmt.Printf("Remote-Addr:%s,X-Forwarded-For=%s,X-Real-Ip=%s\n", res.Header["Remote-Addr"], res.Header["X-Forwarded-For"], res.Header["X-Real-Ip"])
		}
		return nil
	}
	return &httputil.ReverseProxy{Director: director, ModifyResponse: modifyFunc} //请求内容更改
}

// --- 标准库函数：重写URL等---

func rewriteRequestURL(req *http.Request, target *url.URL) {
	targetQuery := target.RawQuery
	req.URL.Scheme = target.Scheme
	req.URL.Host = target.Host
	req.URL.Path, req.URL.RawPath = joinURLPath(target, req.URL)
	if targetQuery == "" || req.URL.RawQuery == "" {
		req.URL.RawQuery = targetQuery + req.URL.RawQuery
	} else {
		req.URL.RawQuery = targetQuery + "&" + req.URL.RawQuery
	}
}

func joinURLPath(a, b *url.URL) (path, rawpath string) {
	if a.RawPath == "" && b.RawPath == "" {
		return singleJoiningSlash(a.Path, b.Path), ""
	}
	// Same as singleJoiningSlash, but uses EscapedPath to determine
	// whether a slash should be added
	apath := a.EscapedPath()
	bpath := b.EscapedPath()

	aslash := strings.HasSuffix(apath, "/")
	bslash := strings.HasPrefix(bpath, "/")

	switch {
	case aslash && bslash:
		return a.Path + b.Path[1:], apath + bpath[1:]
	case !aslash && !bslash:
		return a.Path + "/" + b.Path, apath + "/" + bpath
	}
	return a.Path + b.Path, apath + bpath
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}
