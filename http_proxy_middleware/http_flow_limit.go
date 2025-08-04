package http_proxy_middleware

import (
	"fmt"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// 注意限流逻辑，是qps的三倍以上，才会出现限流
func HTTPFlowLimitMiddleware() gin.HandlerFunc {
	//
	return func(c *gin.Context) {
		//每个服务都有一个独立的负载均衡器
		serviceInterface, ok := c.Get("service")
		if !ok {
			middleware.ResponseError(c, 2001, errors.New("service not found"))
			c.Abort()
			return
		}
		serviceDetail := serviceInterface.(*dao.ServiceDetail)                     //类型断言，转换格式
		service_qps_limit := float64(serviceDetail.AccessControl.ServiceFlowLimit) //获取服务限流量
		if service_qps_limit > 0 {                                                 //如果等于0 ，那么不执行限流逻辑
			// 写入中间件的业务逻辑
			serviceLimiter, err := public.FlowLimitHandler.GetLimiter(public.FlowServicePrefix+serviceDetail.Info.ServiceName, service_qps_limit)
			if err != nil {
				middleware.ResponseError(c, 5001, err)
				c.Abort()
				return
			}
			// 执行拦截逻辑
			if !serviceLimiter.Allow() {
				middleware.ResponseError(c, 5002, errors.New(fmt.Sprintf("service flow limite : %v ; service name : %v", service_qps_limit, serviceDetail.Info.ServiceName)))
				c.Abort()
				return
			}
		}
		// ########################### 客户端限流 ########################
		// 注意：这里的客户端指的是服务的客户端，也就是实际场景中发起请求的客户端；还有一个限流模式是租户限流
		client_qps_limit := float64(serviceDetail.AccessControl.ClientIPFlowLimit) //获取服务限流量
		if client_qps_limit > 0 {                                                  //如果等于0 ，那么不执行限流逻辑
			// 写入中间件的业务逻辑
			clientLimiter, err := public.FlowLimitHandler.GetLimiter(public.FlowServicePrefix+serviceDetail.Info.ServiceName+"&&"+c.ClientIP(), client_qps_limit)
			if err != nil {
				middleware.ResponseError(c, 5003, err)
				c.Abort()
				return
			}
			// 执行拦截逻辑
			if !clientLimiter.Allow() {
				middleware.ResponseError(c, 5004, errors.New(fmt.Sprintf("client flow limite : %v ; client ip : %s ; service name :%v", client_qps_limit, c.ClientIP(), serviceDetail.Info.ServiceName)))
				c.Abort()
				return
			}
		}
		c.Next()

	}
}
