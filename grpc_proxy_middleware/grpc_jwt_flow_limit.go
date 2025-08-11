package grpc_proxy_middleware

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"

	"github.com/pkg/errors"
)

// 基于JWT的流量控制中间件:这里只控制qps，对应的qpd在http_jwt_flow_count中控制
func GrpcJwtFlowLimitMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		md, ok := metadata.FromIncomingContext(ss.Context()) //先拿到metadata
		if !ok {
			return errors.New("获取metadata失败")
		}

		appInfoStr := md.Get("appdetail") //appInfo

		if len(appInfoStr) < 1 {
			//如果没有限流信息，则直接执行Server
			if err := handler(srv, ss); err != nil {
				log.Printf("RPC failed with error: %v\n", err)
				return err
			}
			return nil
		}
		appInfo := &dao.App{} //类型断言，转换格式
		// 写入中间件的业务逻辑
		if err := json.Unmarshal([]byte(appInfoStr[0]), appInfo); err != nil {
			return err
		} //反序列化
		// 写入中间件的业务逻辑
		if appInfo.Qps > 0 {
			//拿去当前客户端IP
			peerCtx, ok := peer.FromContext(ss.Context())
			if !ok {
				return errors.New("客户端Context获取失败")
			}
			peerAddr := peerCtx.Addr.String()
			addrPos := strings.LastIndex(peerAddr, ":")
			clientIp := peerAddr[0:addrPos]
			appLimiterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息
			// appLimiterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息(如果添加客户端ip，则会在测试时遇到问题)
			appLimiter, err := public.FlowLimitHandler.GetLimiter(appLimiterKey, float64(appInfo.Qps))
			if err != nil {
				return err
			}
			// 执行拦截逻辑 : 拿不到令牌，则执行限流
			if !appLimiter.Allow() {
				errs := fmt.Sprintf("app QPS flow limited : %v ; app id : %v,client ip: %v", appInfo.Qps, appInfo.AppID, clientIp)
				return errors.New(errs)
			}

		}
		if err := handler(srv, ss); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}
		return nil

	}
}
