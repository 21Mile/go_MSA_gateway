package tcp_proxy_middleware

import (
	"fmt"
	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"
)

func TcpBlackListMiddleware() func(c *TcpSliceRouterContext) {
	return func(c *TcpSliceRouterContext) {
		serviceInterface := c.Get("service")
		if serviceInterface == nil {
			c.conn.Write([]byte("get service info err"))
			c.Abort()
			return
		}
		serviceDetail := serviceInterface.(*dao.ServiceDetail)

		// 写入中间件的业务逻辑
		var ipWhiteList, ipBlackList []string
		if serviceDetail.AccessControl.WhiteList != "" {
			ipWhiteList = strings.Split(serviceDetail.AccessControl.WhiteList, ",")
		}
		if serviceDetail.AccessControl.BlackList != "" {
			ipBlackList = strings.Split(serviceDetail.AccessControl.BlackList, ",")
		}
		addr_splits := strings.Split(c.conn.RemoteAddr().String(), ":")
		var clientIP, clientPort string
		if len(addr_splits) == 2 {
			clientIP = addr_splits[0]
			clientPort = addr_splits[1]
		}

		// 黑名单逻辑：如果开启权限校验，使用白名单，那么黑名单不启用；如果不使用白名单，那么才启用黑名单的规则
		if serviceDetail.AccessControl.OpenAuth == 1 && len(ipWhiteList) == 0 && len(ipBlackList) > 0 {
			//验证当前ip是否在ipList中
			if public.InStringSlice(ipBlackList, clientIP) { //注意：这里如果使用的是vscode的端口转发，那么有可能出现ip异常，可以在ssh终端使用curl工具
				c.conn.Write([]byte(fmt.Sprintf("ClientIp %v : %v is in black ip list", clientIP, clientPort)))
				c.Abort()
				return
			}
		}

		c.Next()
	}
}
