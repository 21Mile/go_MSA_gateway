package tcp_proxy_middleware

import (
	"fmt"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"
)

// 注意限流逻辑，是qps的三倍以上，才会出现限流

func TcpFlowLimitMiddleware() func(c *TcpSliceRouterContext) {
	return func(c *TcpSliceRouterContext) {
		serviceInterface := c.Get("service")
		if serviceInterface == nil {
			c.conn.Write([]byte("get service info err"))
			c.Abort()
			return
		}

		serviceDetail := serviceInterface.(*dao.ServiceDetail)                     //类型断言，转换格式
		service_qps_limit := float64(serviceDetail.AccessControl.ServiceFlowLimit) //获取服务限流量
		if service_qps_limit > 0 {                                                 //如果等于0 ，那么不执行限流逻辑
			// 写入中间件的业务逻辑
			serviceLimiter, err := public.FlowLimitHandler.GetLimiter(public.FlowServicePrefix+serviceDetail.Info.ServiceName, service_qps_limit)
			if err != nil {
				c.conn.Write([]byte(err.Error()))
				c.Abort()
				return
			}
			// 执行拦截逻辑
			if !serviceLimiter.Allow() {
				c.conn.Write([]byte(fmt.Sprintf("service flow limite : %v ; service name : %v", service_qps_limit, serviceDetail.Info.ServiceName)))
				c.Abort()
				return
			}
		}
		// ########################### 客户端限流 ########################
		// 注意：这里的客户端指的是服务的客户端，也就是实际场景中发起请求的客户端；还有一个限流模式是租户限流
		client_qps_limit := float64(serviceDetail.AccessControl.ClientIPFlowLimit) //获取服务限流量
		if client_qps_limit > 0 {                                                  //如果等于0 ，那么不执行限流逻辑
			// 写入中间件的业务逻辑
			addr_splits := strings.Split(c.conn.RemoteAddr().String(), ":")
			var clientIP, clientPort string
			if len(addr_splits) == 2 {
				clientIP = addr_splits[0]
				clientPort = addr_splits[1]
			}
			clientLimiter, err := public.FlowLimitHandler.GetLimiter(public.FlowServicePrefix+serviceDetail.Info.ServiceName+"&&"+clientIP, client_qps_limit)
			if err != nil {
				c.conn.Write([]byte(err.Error()))
				c.Abort()
				return
			}
			// 执行拦截逻辑
			if !clientLimiter.Allow() {
				c.conn.Write([]byte(fmt.Sprintf("client flow limite : %v ; client ip : %s:%v ; service name :%v", client_qps_limit, clientIP, clientPort, serviceDetail.Info.ServiceName)))
				c.Abort()
				return
			}
		}
		c.Next()

	}
}
