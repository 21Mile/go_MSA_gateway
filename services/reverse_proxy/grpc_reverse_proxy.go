package reverse_proxy

import (
	"context"
	"log"
	"strings"

	"github.com/21Mile/go_MSA_gateway/public"
	"github.com/21Mile/go_MSA_gateway/services/load_balance"
	"github.com/e421083458/grpc-proxy/proxy"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func NewGrpcLoadBalanceHandler(lb load_balance.LoadBalance) grpc.StreamHandler {
	return func() grpc.StreamHandler {
		nextAddr, err := lb.Get("")
		if err != nil || nextAddr == "" {
			log.Println("get next addr fail: no available grpc server of current service")
		}
		//重定向工具
		// director := func(ctx context.Context, fullMethodName string) (context.Context, *grpc.ClientConn, error) {
		// 	// inMd, _ := metadata.FromIncomingContext(ctx)
		// 	// log.Printf("director incoming md: %+v\n", inMd)

		// 	// // check outgoing md (most important)
		// 	// outgoingCheck, ok := metadata.FromOutgoingContext(ctx)
		// 	// log.Printf("director outgoing md exists: %v, md: %+v\n", ok, outgoingCheck)
		// 	c, err := grpc.DialContext(ctx, nextAddr, grpc.WithCodec(proxy.Codec()), grpc.WithInsecure())
		// 	return ctx, c, err
		// }
		director := func(ctx context.Context, fullMethodName string) (context.Context, *grpc.ClientConn, error) {
			// 1. 读取 incoming metadata（来自 client -> proxy）
			inMd, _ := metadata.FromIncomingContext(ctx)
			log.Printf("director incoming md: %+v\n", inMd)

			// 2. 复制 / 过滤：不要转发一些内部或不可转发的 header
			outMd := metadata.MD{}
			for k, v := range inMd {
				lk := strings.ToLower(k)
				switch lk {
				case "content-type", "user-agent", ":authority", "grpc-trace-bin", "timestamp":
					// 跳过不应该转发的内置 header
					continue
				case "appdetail": //因为appdetail是json格式的字符串，需要使用base64进行加密
					outMd[lk] = []string{public.StrToBase64(v[0])}
				default:
					outMd[lk] = v
				}
			}

			// 3. 派生一个 cancellable context（proxy 通常会在流结束时取消它）
			outCtx, cancel := context.WithCancel(ctx)
			// 如果 proxy/handler 会在合适时机取消 outCtx，则不用自己调用 cancel。
			// 为了避免潜在泄漏，这里保留 cancel，但依赖 proxy 用完后会取消它。
			_ = cancel

			// 4. 把想要发给 upstream 的 metadata 放到 outgoing context
			outCtx = metadata.NewOutgoingContext(outCtx, outMd)

			// debug: 打印 outgoing md（验证）
			// if mdOut, ok := metadata.FromOutgoingContext(outCtx); ok {
			// 	log.Printf("director -> outgoing md: %+v\n", mdOut)
			// } else {
			// 	log.Printf("director -> no outgoing md found\n")
			// }

			// 5. 建立到 upstream 的连接。注意：DialContext 用 ctx 或 outCtx 都行，这里用原 ctx。
			conn, err := grpc.DialContext(ctx, nextAddr, grpc.WithCodec(proxy.Codec()), grpc.WithInsecure())
			if err != nil {
				return nil, nil, err
			}

			// 6. **关键**：返回 outCtx（包含 outgoing md），proxy 会用它去创建 downstream client/stream
			return outCtx, conn, nil
		}

		return proxy.TransparentHandler(director)
	}()
}
