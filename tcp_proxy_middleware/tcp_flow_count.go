package tcp_proxy_middleware

import (
	"log"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"time"
)

func TcpFlowCountMiddleware() func(c *TcpSliceRouterContext) {
	return func(c *TcpSliceRouterContext) {
		serviceInterface := c.Get("service")
		if serviceInterface == nil {
			c.conn.Write([]byte("get service info err"))
			c.Abort()
			return
		}

		serviceDetail := serviceInterface.(*dao.ServiceDetail) //类型断言，转换格式
		// 写入中间件的业务逻辑
		// 1. 全站统计；2.服务统计；3.租户统计 ->预留好这三类的前缀
		totalCounter, err := public.FlowCountHandler.GetCounter(public.FlowTotal) //由于全站的流量统计共享一个计数器
		if err != nil {
			c.conn.Write([]byte(err.Error()))
			c.Abort()
			return
		}
		totalCounter.Increase()
		dayCount, _ := totalCounter.GetDayData(time.Now())
		log.Printf("total counter qps:%v,dayCount:%v ", totalCounter.QPS, dayCount)
		// serviceCounter : 服务流量统计
		serviceCounterKey := public.FlowServicePrefix + serviceDetail.Info.ServiceName //获取ip列表
		serviceCounter, err := public.FlowCountHandler.GetCounter(serviceCounterKey)
		if err != nil {
			c.conn.Write([]byte(err.Error()))
			c.Abort()
			return
		}
		serviceCounter.Increase()
		dayCountService, _ := serviceCounter.GetDayData(time.Now())
		log.Printf("service counter qps:%v,dayCount:%v", serviceCounter.QPS, dayCountService)

		c.Next()

	}
}
