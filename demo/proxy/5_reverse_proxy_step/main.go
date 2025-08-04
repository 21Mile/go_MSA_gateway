package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

var addr = "127.0.0.1:2002"

func main() {
	rs1 := "http://127.0.0.1:2003/base" //实现将addr的请求转发到rs1下面;需要先启动对应的realserver
	url1, err1 := url.Parse(rs1)
	if err1 != nil {
		log.Fatal(err1)
	}
	proxy := NewSingleHostReverseProxy(url1) //更改为自定义的ReverseProxy函数
	log.Println("Starting http server at " + addr)
	//addr,handler(由于proxy实现了httpServe的接口，所以可以作为handler)
	log.Fatal(http.ListenAndServe(addr, proxy))
}

// 拷贝的标准库的代码，进行二次开发
func NewSingleHostReverseProxy(target *url.URL) *httputil.ReverseProxy {
	director := func(req *http.Request) {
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
		}
		return nil
	}
	return &httputil.ReverseProxy{Director: director, ModifyResponse: modifyFunc} //请求内容更改
}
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
