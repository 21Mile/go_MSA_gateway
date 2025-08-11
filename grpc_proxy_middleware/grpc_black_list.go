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

func GrpcBlackListMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {

		// 写入中间件的业务逻辑
		var ipWhiteList, ipBlackList []string
		if serviceDetail.AccessControl.WhiteList != "" {
			ipWhiteList = strings.Split(serviceDetail.AccessControl.WhiteList, ",")
		}
		if serviceDetail.AccessControl.BlackList != "" {
			ipBlackList = strings.Split(serviceDetail.AccessControl.BlackList, ",")
		}

		// 黑名单逻辑：如果开启权限校验，使用白名单，那么黑名单不启用；如果不使用白名单，那么才启用黑名单的规则
		if serviceDetail.AccessControl.OpenAuth == 1 && len(ipWhiteList) == 0 && len(ipBlackList) > 0 {
			// 获取当前客户端IP
			//验证当前ip是否在ipList中
			peerCtx, ok := peer.FromContext(ss.Context())
			if !ok {
				return errors.New("客户端Context获取失败")
			}
			peerAddr := peerCtx.Addr.String()
			addrPos := strings.LastIndex(peerAddr, ":")
			clientIp := peerAddr[0:addrPos]
			//验证当前ip是否在ipList中
			if public.InStringSlice(ipBlackList, clientIp) { //注意：这里如果使用的是vscode的端口转发，那么有可能出现ip异常，可以在ssh终端使用curl工具
				return errors.New(fmt.Sprintf("ClientIp:%s is in black ip list", clientIp))

			}
		}
		if err := handler(srv, ss); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}
		return nil

	}
}
