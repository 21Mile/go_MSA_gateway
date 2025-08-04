package http_proxy_middleware

import (
	"log"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// 基于JWT的流量统计中间件
func HTTPJwtFlowCountMiddleware() gin.HandlerFunc {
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

		// appServiceCounter : 服务流量统计
		appCounterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息
		appCounter, err := public.FlowCountHandler.GetCounter(appCounterKey)
		if err != nil {
			middleware.ResponseError(c, 2002, err)
			c.Abort()
			return
		}
		appCounter.Increase()
		dayCountApp, _ := appCounter.GetDayData(time.Now())
		log.Printf("app counter qps:%v,dayCountApp:%v, qpd limit:%v", appCounter.QPS, dayCountApp, appInfo.Qpd)
		// 日请求量限流
		if appInfo.Qpd > 0 && dayCountApp > appInfo.Qpd {
			//不执行下游操作了，因为已经达到限流量
			middleware.ResponseError(c, 2003, errors.New("租户日请求量已达限流"))
			c.Abort()
			return
		}
		c.Next()

	}
}
