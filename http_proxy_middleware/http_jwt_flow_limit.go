package http_proxy_middleware

import (
	"fmt"
	"log"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// 基于JWT的流量控制中间件:这里只控制qps，对应的qpd在http_jwt_flow_count中控制
func HTTPJwtFlowLimitMiddleware() gin.HandlerFunc {
	//
	return func(c *gin.Context) {
		appInfoInterface, ok := c.Get("appDetail") //appInfo
		if !ok {
			middleware.ResponseError(c, 2001, errors.New("app info not found"))
			c.Abort()
			return
		}
		appInfo := appInfoInterface.(*dao.App) //类型断言，转换格式
		// 写入中间件的业务逻辑
		if appInfo.Qps > 0 {

			appLimiterKey := public.FlowAppPrefix + appInfo.AppID //+ "&&" + c.ClientIP() //添加租户的信息
			// appLimiterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息(如果添加客户端ip，则会在测试时遇到问题)
			appLimiter, err := public.FlowLimitHandler.GetLimiter(appLimiterKey, float64(appInfo.Qps))
			if err != nil {
				middleware.ResponseError(c, 5001, err)
				c.Abort()
				return
			}
			// 执行拦截逻辑 : 拿不到令牌，则执行限流
			if !appLimiter.Allow() {
				errs := fmt.Sprintf("app flow limite : %v ; app id : %v,client ip:%v", appInfo.Qps, appInfo.AppID, c.ClientIP())
				log.Println(errs)
				middleware.ResponseError(c, 5002, errors.New(errs))
				c.Abort()
				return
			}
		}

		c.Next()

	}
}
