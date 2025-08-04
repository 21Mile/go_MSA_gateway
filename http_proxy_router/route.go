package http_proxy_router

import (
	"github.com/21Mile/go_MSA_gateway/controller"
	"github.com/21Mile/go_MSA_gateway/http_proxy_middleware"
	"github.com/21Mile/go_MSA_gateway/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouter(middlewares ...gin.HandlerFunc) *gin.Engine {
	// TODO 优化点1
	// router := gin.Default()
	router := gin.New()
	router.Use(middlewares...)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	// oauth凭证中间件
	oauth := router.Group("/oauth")
	oauth.Use(middleware.TranslationMiddleware())
	{
		controller.OAuthRegister(oauth)
	}
	// --- 业务逻辑：这里后面使用的中间件是在ping之后的，所以pingb不会执行后面的代码 ---
	router.Use(
		http_proxy_middleware.HTTPAccessModeMiddleware(),
		http_proxy_middleware.HTTPFlowCountMiddleware(), //这一步决定了即使用户的请求没有token，也会在大盘中体现
		http_proxy_middleware.HTTPFlowLimitMiddleware(), //服务端+客户端限流
		// jwt
		http_proxy_middleware.HTTPJwtAuthTokenMiddleware(),
		http_proxy_middleware.HTTPJwtFlowLimitMiddleware(), // @brief 这里执行了修改，因为如果先进行流量统计，在执行限流的话，会导致网页上的qps显示异常（即使限流逻辑被正确执行）
		http_proxy_middleware.HTTPJwtFlowCountMiddleware(),
		// ip list
		http_proxy_middleware.HTTPWhiteListMiddleware(),
		http_proxy_middleware.HTTPBlackListMiddleware(),
		// header trans
		http_proxy_middleware.HTTPHeaderTransforMiddleware(),
		// strip uri
		http_proxy_middleware.HTTPStripUriMiddleware(),
		// url rewrite
		http_proxy_middleware.HTTPUrlRewrite(),
		// reverse proxy
		http_proxy_middleware.HTTPReverseProxyMiddleware()) //使用HTTP服务可用性检测中间件

	// 返回路由器
	return router
}
