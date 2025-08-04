package tcp_proxy_middleware

import (
	"fmt"
	"strings"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
)

func TcpWhiteListMiddleware() func(c *TcpSliceRouterContext) {
	return func(c *TcpSliceRouterContext) {
		serviceInterface := c.Get("service")
		if serviceInterface == nil {
			c.conn.Write([]byte("get service info err"))
			c.Abort()
			return
		}

		serviceDetail := serviceInterface.(*dao.ServiceDetail) //类型断言，转换格式
		// 写入中间件的业务逻辑
		var ipList []string
		if serviceDetail.AccessControl.WhiteList != "" {
			ipList = strings.Split(serviceDetail.AccessControl.WhiteList, ",")
		}
		addr_splits := strings.Split(c.conn.RemoteAddr().String(), ":")
		var clientIP, clientPort string
		if len(addr_splits) == 2 {
			clientIP = addr_splits[0]
			clientPort = addr_splits[1]
		}
		// 验证ip权限校验是否开启
		// 逻辑：开启权限校验，并且当前ip不在ip白名单中，那么报错
		if serviceDetail.AccessControl.OpenAuth == 1 && len(ipList) > 0 {
			//验证当前ip是否在ipList中
			if !public.InStringSlice(ipList, clientIP) { //注意：这里如果使用的是vscode的端口转发，那么有可能出现ip异常，可以在ssh终端使用curl工具
				c.conn.Write([]byte(fmt.Sprintf("ClientIp:%s:%s not in white ip list", clientIP, clientPort)))
				c.Abort()
				return
			}
		}

		c.Next()

	}
}
