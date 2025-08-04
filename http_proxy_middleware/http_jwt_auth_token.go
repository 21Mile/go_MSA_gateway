package http_proxy_middleware

import (
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

func HTTPJwtAuthTokenMiddleware() gin.HandlerFunc {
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

		appMatch := false
		token := strings.ReplaceAll(c.GetHeader("Authorization"), "Bearer ", "") //这里使用的是Bearer方式传递
		if token != "" {
			// decode token信息，拿到claim
			claims, err := public.ClaimsDecode(token)
			if err != nil {
				middleware.ResponseError(c, 2002, err)
				c.Abort()
				return
			}
			appList := dao.AppManagerHandler.AppSlice
			// app_id与app_list进行对应
			for _, appInfo := range appList {
				if claims.Issuer == appInfo.AppID {
					// appInfo放到gin.Context
					c.Set("appDetail", appInfo) //租户信息
					appMatch = true
					break
				}
			}
		}
		// 开启权限，但是没有找到和租户的权限匹配上
		if serviceDetail.AccessControl.OpenAuth == 1 && !appMatch { //这里的appMatch在视频里面一开始讲错了
			middleware.ResponseError(c, 2003, errors.New("not match valid app"))
			c.Abort()
			return
		}

		// 后面的中间件中实现流量统计和流量控制
		c.Next()

	}
}
