package grpc_proxy_middleware

import (
	"fmt"
	"log"
	"strings"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"google.golang.org/grpc"
	"google.golang.org/grpc/peer"

	"github.com/pkg/errors"
)

func GrpcWhiteListMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {

		// 写入中间件的业务逻辑
		var ipList []string
		if serviceDetail.AccessControl.WhiteList != "" {
			ipList = strings.Split(serviceDetail.AccessControl.WhiteList, ",")
		}
		// 验证ip权限校验是否开启
		// 逻辑：开启权限校验，并且当前ip不在ip白名单中，那么报错
		if serviceDetail.AccessControl.OpenAuth == 1 && len(ipList) > 0 {
			//验证当前ip是否在ipList中
			peerCtx, ok := peer.FromContext(ss.Context())
			if !ok {
				return errors.New("客户端Context获取失败")
			}
			peerAddr := peerCtx.Addr.String()
			addrPos := strings.LastIndex(peerAddr, ":")
			clientIp := peerAddr[0:addrPos]

			if !public.InStringSlice(ipList, clientIp) { //注意：这里如果使用的是vscode的端口转发，那么有可能出现ip异常，可以在ssh终端使用curl工具

				return errors.New(fmt.Sprintf("ClientIp:%s not in white ip list", clientIp))
			}
		}
		// 调用handler =>这里有点没搞明白，这是如何调用的？为什么要调用
		if err := handler(srv, ss); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}
		return nil

	}
}
