package grpc_proxy_middleware

import (
	"encoding/json"
	"log"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/pkg/errors"
)

// 基于JWT的流量统计中间件
func GrpcJwtFlowCountMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		md, ok := metadata.FromIncomingContext(ss.Context()) //先拿到metadata
		if !ok {
			return errors.New("获取metadata失败")
		}

		appInfoStr := md.Get("appdetail") //appInfo
		if len(appInfoStr) == 0 {
			// 处理没有appDetail的情况（例如未开启认证）
			log.Println("警告: 未找到appDetail，跳过租户统计")
			return handler(srv, ss)
		}

		appInfo := &dao.App{} //类型断言，转换格式
		// 写入中间件的业务逻辑
		if err := json.Unmarshal([]byte(appInfoStr[0]), appInfo); err != nil {
			return errors.WithMessage(err, "反序列化失败，提取appInfo失败")
		} //反序列化

		// appServiceCounter : 服务流量统计
		appCounterKey := public.FlowAppPrefix + appInfo.AppID //添加租户的信息
		appCounter, err := public.FlowCountHandler.GetCounter(appCounterKey)
		if err != nil {
			return err
		}
		appCounter.Increase()
		dayCountApp, _ := appCounter.GetDayData(time.Now())
		log.Printf("app counter qps:%v,dayCountApp:%v, qpd limit:%v", appCounter.QPS, dayCountApp, appInfo.Qpd)
		if len(appInfoStr) < 1 {
			//如果没有限流信息，则直接执行Server
			if err := handler(srv, ss); err != nil {
				log.Printf("RPC failed with error: %v\n", err)
				return err
			}
			return nil
		}
		// 日请求量限流
		if appInfo.Qpd > 0 && dayCountApp > appInfo.Qpd {
			//不执行下游操作了，因为已经达到限流量
			return errors.Errorf("租户的日请求量已达限流,limit:%v,current:%v", appInfo.Qpd, dayCountApp)
		}
		//如果没有限流信息，则直接执行Server
		if err := handler(srv, ss); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}
		return nil
	}
}
