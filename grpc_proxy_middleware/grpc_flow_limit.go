package grpc_proxy_middleware

import (
	"strings"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"
)

// 注意限流逻辑，是qps的三倍以上，才会出现限流
func GrpcFlowLimitMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		service_qps_limit := float64(serviceDetail.AccessControl.ServiceFlowLimit) //获取服务限流量
		if service_qps_limit > 0 {                                                 //如果等于0 ，那么不执行限流逻辑
			// 写入中间件的业务逻辑
			serviceLimiter, err := public.FlowLimitHandler.GetLimiter(public.FlowServicePrefix+serviceDetail.Info.ServiceName, service_qps_limit)
			if err != nil {

				return err
			}
			// 执行拦截逻辑
			if !serviceLimiter.Allow() {
				return errors.New("该grpc服务流量已经达到限制，请求被拦截")
			}
		}
		// ########################### 客户端限流 ########################
		// 注意：这里的客户端指的是服务的客户端，也就是实际场景中发起请求的客户端；还有一个限流模式是租户限流
		client_qps_limit := float64(serviceDetail.AccessControl.ClientIPFlowLimit) //获取服务限流量
		if client_qps_limit > 0 {                                                  //如果等于0 ，那么不执行限流逻辑
			//获取客户端IP
			peerCtx, ok := peer.FromContext(ss.Context())
			if !ok {
				return errors.New("客户端Context获取失败")
			}
			peerAddr := peerCtx.Addr.String()
			addrPos := strings.LastIndex(peerAddr, ":")
			clientIp := peerAddr[0:addrPos]
			// 写入中间件的业务逻辑
			clientLimitKey := public.FlowServicePrefix + serviceDetail.Info.ServiceName + "&&" + clientIp //注意服务的限流是对client精确控制到ip的，而租户的流量控制不限制ip，也就是使用同一个token共用一套限流
			clientLimiter, err := public.FlowLimitHandler.GetLimiter(clientLimitKey, client_qps_limit)
			if err != nil {

				return err
			}
			// 执行拦截逻辑
			if !clientLimiter.Allow() {
				return errors.New("该客户端流量已经达到限制，请求被拦截")
			}
		}
		// 进入下一个中间件
		if err := handler(srv, ss); err != nil {
			return err
		}
		return nil

	}
}
