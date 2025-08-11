package http_proxy_middleware

import (
	"log"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
)

// 匹配接入方式 基于请求信息

func HTTPAccessModeMiddleware() gin.HandlerFunc {
	//定义一个类

	return func(c *gin.Context) {
		service, err := dao.ServiceManagerHandler.HTTPAccessMode(c)
		if err != nil {
			middleware.ResponseError(c, 1001, err)
			c.Abort()
			//终止
			return
		}
		log.Println("matched service :", public.Obj2Json(service))
		c.Set("service", service) //便于下游中间件取得服务信息
		c.Set("request_start_time", time.Now().String())
		c.Next()
	}
}
