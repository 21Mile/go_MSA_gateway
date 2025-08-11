package grpc_proxy_router

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/grpc_proxy_middleware"
	"github.com/21Mile/go_MSA_gateway/services/reverse_proxy"
	"github.com/e421083458/grpc-proxy/proxy"
	"google.golang.org/grpc"
)

type WrapGrpcServer struct {
	grpc_server *grpc.Server
	addr        string
}

// 创建grpc服务器列表
var grpcServerList = []*WrapGrpcServer{}

type grpcHandler struct {
}

// @brief 设置一个简单的grpc回调函数
func (t *grpcHandler) Servegrpc(ctx context.Context, src net.Conn) {
	src.Write([]byte("grpcHandler\n"))
}

// 集成了路由器和中间件的server
func GrpcServerRun() {
	//grpc代理的核心点在于：没有gin框架了，直接使用context来实现代理，包括路由器、中间件等全部都是自己实现

	serviceList := dao.ServiceManagerHandler.GetGrpcServiceList()
	for _, serviceItem := range serviceList {
		tempItem := serviceItem
		log.Printf(" [INFO] grpc proxy run %v\n", tempItem.GrpcRule.Port) //grpc只对port进行代理

		go func(serviceInfo *dao.ServiceDetail) {
			log.Printf(" [INFO]  grpc proxy running in %v \n", serviceInfo.GrpcRule.Port)
			// grpc代理逻辑
			addr := fmt.Sprintf(":%d", serviceInfo.GrpcRule.Port)
			lb, err := dao.LoadBalancerHandler.GetLoadBalancer(serviceInfo)
			if err != nil {
				//启动服务阶段报错
				log.Fatalf(" [ERROR]  Get grpc LoadBalance: %v err:%v\n", serviceInfo.GrpcRule.Port, err)
				return
			}
			lis, err := net.Listen("tcp", addr)
			if err != nil {
				log.Fatalf("[ERROR] Grpc Listen: %v err:%v\n", addr, err)
			}
			// grpc 代理逻辑
			grpcHandler := reverse_proxy.NewGrpcLoadBalanceHandler(lb)

			s := grpc.NewServer( //服务器
				grpc.ChainStreamInterceptor(
					grpc_proxy_middleware.GrpcFlowCountMiddleware(serviceInfo),
					grpc_proxy_middleware.GrpcFlowLimitMiddleware(serviceInfo),
					// JWT
					grpc_proxy_middleware.GrpcJwtAuthTokenMiddleware(serviceInfo),
					grpc_proxy_middleware.GrpcJwtFlowCountMiddleware(serviceInfo),
					grpc_proxy_middleware.GrpcJwtFlowLimitMiddleware(serviceInfo),
					// list
					grpc_proxy_middleware.GrpcWhiteListMiddleware(serviceInfo),
					grpc_proxy_middleware.GrpcBlackListMiddleware(serviceInfo),
					grpc_proxy_middleware.GrpcHeaderTransforMiddleware(serviceInfo),
				),
				grpc.CustomCodec(proxy.Codec()),
				grpc.UnknownServiceHandler(grpcHandler))

			log.Printf("grpc proxy server listening at %v\n", lis.Addr())
			//  将grpcServer放入list
			grpcServerList = append(grpcServerList, &WrapGrpcServer{
				addr:        addr,
				grpc_server: s,
			})
			if err := s.Serve(lis); err != nil { //启动服务
				log.Printf(" [ERROR]  grpc proxy run %v err:%v\n", serviceInfo.GrpcRule.Port, err)
				log.Fatalf("failed to serve: %v", err)
			}

		}(tempItem)

	}

}

func GrpcServerStop() {

	for _, grpcServer := range grpcServerList {
		grpcServer.grpc_server.GracefulStop()
		log.Printf("[INFO]  grpc proxy port:%v has been stop\n", grpcServer.addr) //只能调用
	}
}
