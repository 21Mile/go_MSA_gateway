package http_proxy_middleware

import (
	"log"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// HTTPUrlRewrite 中间件：重写url

func HTTPUrlRewrite() gin.HandlerFunc {
	//
	return func(c *gin.Context) {
		//每个服务都有一个独立的负载均衡器
		serviceInterface, ok := c.Get("service")
		if !ok {
			middleware.ResponseError(c, 2001, errors.New("service not found"))
			c.Abort()
			return
		}
		serviceDetail := serviceInterface.(*dao.ServiceDetail) //类型断言，转换格式
		// 写入中间件的业务逻辑
		if serviceDetail.HttpRule.RuleType == public.HTTPRuleTypePrefixURL {
			for _, item := range strings.Split(serviceDetail.HttpRule.UrlRewrite, ",") {
				items := strings.Split(item, " ") //第一个字符串为正则表达式，另一个字符串为重写的内容
				if len(items) != 2 {
					continue
				}
				// 编译正则表达式
				regexp, err := regexp.Compile(items[0])
				if err != nil {
					log.Println("Error : regexp.Compile err", err)
					continue
				}

				c.Request.URL.Path = string(regexp.ReplaceAll([]byte(c.Request.URL.Path), []byte(items[1])))
			}
		}

		c.Next()

	}
}
