package http_proxy_middleware

import (
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/services/reverse_proxy"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// 反向代理中间件

func HTTPReverseProxyMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		//每个服务都有一个独立的负载均衡器
		serviceInterface, ok := c.Get("service")
		if !ok {
			middleware.ResponseError(c, 2001, errors.New("service not found"))
			c.Abort()
			return
		}
		serviceDetail := serviceInterface.(*dao.ServiceDetail) //类型断言，转换格式
		lb, err := dao.LoadBalancerHandler.GetLoadBalancer(serviceDetail)
		if err != nil {
			middleware.ResponseError(c, 2002, err)
			c.Abort()
			//终止
			return
		}
		trans, err := dao.TransporterHandler.GetTrans(serviceDetail)
		if err != nil {
			middleware.ResponseError(c, 2003, err)
			c.Abort()
			return
		}
		proxy := reverse_proxy.NewLoadBalanceReverseProxy(c, lb, trans)
		proxy.ServeHTTP(c.Writer, c.Request) //处理下游服务器的数据
		c.Next()
	}
}
