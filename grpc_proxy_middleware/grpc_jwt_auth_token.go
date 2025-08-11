package grpc_proxy_middleware

import (
	"log"
	"strings"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/pkg/errors"
)

// 这三个中间件都是针对流式服务的
func GrpcJwtAuthTokenMiddleware(serviceDetail *dao.ServiceDetail) func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		//验证当前ip是否在ipList中
		md, ok := metadata.FromIncomingContext(ss.Context()) //先拿到metadata
		if !ok {
			return errors.New("获取metadata失败")
		}
		ss_out := ss
		appMatch := false
		authToken := ""
		if auth := md.Get("Authorization"); len(auth) > 0 {
			authToken = strings.ReplaceAll(auth[0], "Bearer ", "")
		}
		token := strings.ReplaceAll(authToken, "Bearer ", "") //这里使用的是Bearer方式传递
		if token != "" {
			// decode token信息，拿到claim
			claims, err := public.ClaimsDecode(token)
			if err != nil {
				return errors.WithMessage(err, "Jwt token decode error")
			}
			appList := dao.AppManagerHandler.AppSlice
			// app_id与app_list进行对应
			for _, appInfo := range appList {
				if claims.Issuer == appInfo.AppID {
					// appInfo放到gin.Context
					appInfoEncode := (public.Obj2Json(appInfo))
					// fmt.Println(temp)
					ss_out, err = public.GrpcSetHeader(ss, map[string]string{
						"appDetail":          appInfoEncode,
						"request_start_time": time.Now().String(),
					})
					if err != nil {
						return errors.WithMessage(err, "设置Header头失败")
					}
					// md.Set("appDetail", "public.Obj2Json(appInfo)") //租户信息(序列化为字符串)(错误，因为md是只读的，无法修改)
					appMatch = true
					break
				}
			}
		}
		// 开启权限，但是没有找到和租户的权限匹配上
		if serviceDetail.AccessControl.OpenAuth == 1 && !appMatch { //这里的appMatch在视频里面一开始讲错了
			return errors.New("not match valid app")
		}
		if err := handler(srv, ss_out); err != nil {
			log.Printf("RPC failed with error: %v\n", err)
			return err
		}
		// 后面的中间件中实现流量统计和流量控制
		return nil

	}
}
