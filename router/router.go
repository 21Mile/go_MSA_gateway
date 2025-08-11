package router

import (
	"log"

	"github.com/21Mile/go_MSA_gateway/controller"
	"github.com/21Mile/go_MSA_gateway/docs"
	"github.com/21Mile/go_MSA_gateway/middleware"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Swagger Example API
// @version 1.0
// @description This is a sample server celler server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @query.collection.format multi

// @securityDefinitions.basic BasicAuth

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

// @securitydefinitions.oauth2.application OAuth2Application
// @tokenUrl https://example.com/oauth/token
// @scope.write Grants write access
// @scope.admin Grants read and write access to administrative information

// @securitydefinitions.oauth2.implicit OAuth2Implicit
// @authorizationurl https://example.com/oauth/authorize
// @scope.write Grants write access
// @scope.admin Grants read and write access to administrative information

// @securitydefinitions.oauth2.password OAuth2Password
// @tokenUrl https://example.com/oauth/token
// @scope.read Grants read access
// @scope.write Grants write access
// @scope.admin Grants read and write access to administrative information

// @securitydefinitions.oauth2.accessCode OAuth2AccessCode
// @tokenUrl https://example.com/oauth/token
// @authorizationurl https://example.com/oauth/authorize
// @scope.admin Grants read and write access to administrative information

// @x-extension-openapi {"example": "value on a json format"}

func InitRouter(middlewares ...gin.HandlerFunc) *gin.Engine {
	// programatically set swagger info
	docs.SwaggerInfo.Title = lib.GetStringConf("base.swagger.title")
	docs.SwaggerInfo.Description = lib.GetStringConf("base.swagger.desc")
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = lib.GetStringConf("base.swagger.host")
	docs.SwaggerInfo.BasePath = lib.GetStringConf("base.swagger.base_path")
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	router := gin.Default() //如果是Default，那么就会默认打印所有的sql查询结果

	// router := gin.New()
	router.Use(middlewares...)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	// swagger的特殊url
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// --- 用户代码 ---
	store, err := redis.NewStore(10, "tcp", "localhost:6379", "", "redis_yYdar2", []byte("secret"))
	if err != nil {
		log.Fatalf("sessions.NewStore error: %v", err) // 使用更准确的错误描述
	}

	if err != nil {
		log.Fatalf(" sessions.NewRedisStore error:%v", err)
	}
	// //demo
	// v1 := router.Group("/demo")
	// v1.Use(middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.IPAuthMiddleware(), middleware.TranslationMiddleware())

	// admin login : 登录之前
	adminLoginRouter := router.Group("/admin_login")
	adminLoginRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.TranslationMiddleware()) //无需鉴权
	controller.AdminLoginRegister(adminLoginRouter) //admin login
	// admin : 登录之后
	adminRouter := router.Group("/admin")
	adminRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.SessionAuthMiddleware(), middleware.TranslationMiddleware()) //无需鉴权
	{
		controller.AdminRegister(adminRouter) //admin : 需要鉴权（必须是已经登录的用户才能操作）
	}

	// service: 登录之后
	serviceRouter := router.Group("/service")
	serviceRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.SessionAuthMiddleware(), middleware.TranslationMiddleware()) //无需鉴权
	{
		controller.ServiceRegister(serviceRouter) //admin : 需要鉴权（必须是已经登录的用户才能操作）
	}
	// app:租户管理
	appRouter := router.Group("/app")

	appRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(), middleware.RequestLog(), middleware.SessionAuthMiddleware(), middleware.TranslationMiddleware()) //无需鉴权
	{
		controller.AppRegister(appRouter) //admin : 需要鉴权（必须是已经登录的用户才能操作）
	}

	// dashboard ： 大盘管理
	dashboardRouter := router.Group("/dashboard")
	dashboardRouter.Use(sessions.Sessions("mysession", store), //保存session到redis
		middleware.RecoveryMiddleware(),                                        //middleware.RequestLog(),
		middleware.SessionAuthMiddleware(), middleware.TranslationMiddleware()) //无需鉴权
	{
		controller.DashboardRegister(dashboardRouter)
	}
	// oauth : token请求

	// 返回路由器
	return router
}
