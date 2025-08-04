package http_proxy_middleware

import (
	"log"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// strip-uri 中间件：剥离uri，也就是将http的前缀代理规则去除

func HTTPStripUriMiddleware() gin.HandlerFunc {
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
		//http://127.0.0.1:8080/test_http_string/abbb
		//http://127.0.0.1:2004/abbb
		if serviceDetail.HttpRule.RuleType == public.HTTPRuleTypePrefixURL && serviceDetail.HttpRule.Need_Strip_Uri == 1 {
			log.Println("Before Strip-uri :", c.Request.URL.Path)
			c.Request.URL.Path = strings.Replace(c.Request.URL.Path, serviceDetail.HttpRule.Rule, "", 1)
			log.Println("After Strip-uri :", c.Request.URL.Path)
		}

		c.Next()

	}
}
