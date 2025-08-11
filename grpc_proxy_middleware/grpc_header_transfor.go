package grpc_proxy_middleware

import (
	"log"
	"strings"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"github.com/pkg/errors"
	"google.golang.org/grpc"
)

// 反向代理中间件

func GrpcHeaderTransforMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {

		ss_out := ss
		err := errors.New("empty")
		for _, item := range strings.Split(serviceDetail.GrpcRule.HeaderTransfor, ",") {
			items := strings.Split(item, " ")
			if len(items) != 3 {
				log.Printf("RPC failed with error: %v\n", errors.New("用户输入的header转换规则有错误"))
				continue
			}
			if items[0] == "add" || items[0] == "edit" {
				//更改metadata的数据

				ss_out, err = public.GrpcSetHeader(ss, map[string]string{
					items[1]: items[2],
				})
				if err != nil {
					return errors.WithMessage(err, "无法设置Header数据")
				}

				// md.Set(items[1], items[2])
				continue
			}
			if items[0] == "del" {

				ss_out, err = public.GrpcDelHeader(ss, items[1])
				if err != nil {
					return errors.WithMessage(err, "无法设置Header数据")
				}
			}
		}
		if err := handler(srv, ss_out); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}

		return nil
	}
}
