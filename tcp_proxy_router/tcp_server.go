package tcp_proxy_router

import (
	"context"
	"log"
	"net"
	"strconv"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/services/reverse_proxy"
	"github.com/21Mile/go_MSA_gateway/services/tcp_server"
	"github.com/21Mile/go_MSA_gateway/tcp_proxy_middleware"
)

// 创建tcp服务器列表
var tcpServerList = []*tcp_server.TcpServer{}

type tcpHandler struct {
}

// @brief 设置一个简单的TCP回调函数
func (t *tcpHandler) ServeTCP(ctx context.Context, src net.Conn) {
	src.Write([]byte("tcpHandler\n"))
}
func TcpServerRun() {
	//TCP代理的核心点在于：没有gin框架了，直接使用context来实现代理，包括路由器、中间件等全部都是自己实现

	serviceList := dao.ServiceManagerHandler.GetTcpServiceList()
	for index, serviceItem := range serviceList {
		tempItem := serviceItem
		log.Printf(" [INFO] Tcp proxy run %v\n", tempItem.TcpRule.Port) //tcp只对port进行代理

		go func(serviceInfo *dao.ServiceDetail) {
			log.Printf(" [INFO]  Tcp proxy service:%v running in %v \n", index, serviceInfo.TcpRule.Port)
			// ## 构建反向代理
			lb, err := dao.LoadBalancerHandler.GetLoadBalancer(serviceInfo)
			if err != nil {
				//启动服务阶段报错
				log.Fatalf(" [ERROR]  Get Tcp LoadBalance: %v err:%v\n", serviceInfo.TcpRule.Port, err)
				return
			}
			// ## 路由器设置 :设置中间件的使用
			router := tcp_proxy_middleware.NewTcpSliceRouter()
			router.Group("/").Use(
				tcp_proxy_middleware.TcpFlowCountMiddleware(),
				tcp_proxy_middleware.TcpFlowLimitMiddleware(),
				tcp_proxy_middleware.TcpWhiteListMiddleware(),
				tcp_proxy_middleware.TcpBlackListMiddleware(),
			)

			// 构建回调handler
			routerHandler := tcp_proxy_middleware.NewTcpSliceRouterHandler(
				func(c *tcp_proxy_middleware.TcpSliceRouterContext) tcp_server.TCPHandler {
					return reverse_proxy.NewTcpLoadBalanceReverseProxy(c, lb)
				}, router,
			)
			baseCtx := context.Background()
			baseCtx = context.WithValue(baseCtx, "service", serviceInfo)
			tcpServer := &tcp_server.TcpServer{
				Addr:    ":" + strconv.Itoa(serviceInfo.TcpRule.Port),
				Handler: routerHandler,
				BaseCtx: baseCtx, //将serviceInfo写入context，便于下游中间件使用
				//回调方法，实现一个简单的 是tcpHandler(直接打印数据)；调用服务定义的回调函数(网关服务)
			}
			//  将tcpServer放入list
			tcpServerList = append(tcpServerList, tcpServer)
			if err := tcpServer.ListenAndServe().Error(); err != "" {
				log.Printf(" [ERROR]  Tcp proxy run %v err:%v\n", serviceInfo.TcpRule.Port, err)
			}
		}(tempItem)

	}

}

func TcpServerStop() {

	for _, tcpServer := range tcpServerList {
		if err := tcpServer.Close().Error; err != nil {
			log.Fatalf("[ERROR]  Tcp proxy port:%v, stop err:%v\n", tcpServer.Addr, err)
		}
		log.Printf("[INFO]  Tcp proxy port:%v has been stop\n", tcpServer.Addr)
	}
}
