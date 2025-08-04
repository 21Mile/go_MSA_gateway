package http_proxy_middleware

import (
	"fmt"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

func HTTPWhiteListMiddleware() gin.HandlerFunc {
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
		var ipList []string
		if serviceDetail.AccessControl.WhiteList != "" {
			ipList = strings.Split(serviceDetail.AccessControl.WhiteList, ",")
		}
		// 验证ip权限校验是否开启
		// 逻辑：开启权限校验，并且当前ip不在ip白名单中，那么报错
		if serviceDetail.AccessControl.OpenAuth == 1 && len(ipList) > 0 {
			//验证当前ip是否在ipList中
			if !public.InStringSlice(ipList, c.ClientIP()) { //注意：这里如果使用的是vscode的端口转发，那么有可能出现ip异常，可以在ssh终端使用curl工具
				middleware.ResponseError(c, 3001, errors.New(fmt.Sprintf("ClientIp:%s not in white ip list", c.ClientIP())))
				c.Abort()
				return
			}
		}

		c.Next()

	}
}
