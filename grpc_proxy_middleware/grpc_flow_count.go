package grpc_proxy_middleware

import (
	"log"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"google.golang.org/grpc"
)

func GrpcFlowCountMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {

		// 写入中间件的业务逻辑
		// 1. 全站统计；2.服务统计；3.租户统计 ->预留好这三类的前缀
		totalCounter, err := public.FlowCountHandler.GetCounter(public.FlowTotal) //由于全站的流量统计共享一个计数器
		if err != nil {
			return err
		}
		totalCounter.Increase()
		dayCount, _ := totalCounter.GetDayData(time.Now())
		log.Printf("total counter qps:%v,dayCount:%v ", totalCounter.QPS, dayCount)
		// serviceCounter : 服务流量统计
		serviceCounterKey := public.FlowServicePrefix + serviceDetail.Info.ServiceName //获取ip列表
		serviceCounter, err := public.FlowCountHandler.GetCounter(serviceCounterKey)
		if err != nil {
			return err //没有gin了，所以直接返回errors
		}
		serviceCounter.Increase()
		dayCountService, _ := serviceCounter.GetDayData(time.Now())
		log.Printf("RPC service counter qps:%v,dayCount:%v", serviceCounter.QPS, dayCountService)
		// 进入下一个中间件
		if err := handler(srv, ss); err != nil {
			return err
		}
		return nil
	}
}
