package controller

import (
	"encoding/json"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/contrib/sessions"
	"github.com/gin-gonic/gin"
)

type AdminLoginController struct {
}

func AdminLoginRegister(group *gin.RouterGroup) {
	adminLogin := &AdminLoginController{}       //业务逻辑集中于Controller对象
	group.POST("/login", adminLogin.AdminLogin) //不需要鉴权
	group.GET("/logout", adminLogin.AdminLogout)
}

// ListPage godoc
// @Summary 管理员登陆
// @Description 管理员登陆
// @Tags 管理员接口
// @ID /admin_login/login
// @Accept  json
// @Produce  json
// @Param body body dto.AdminLoginInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=dto.AdminLoginOutput} "success"
// @Router /admin_login/login [post]
func (adminLogin *AdminLoginController) AdminLogin(c *gin.Context) {
	params := &dto.AdminLoginInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 1001, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	// 首先，先拿到gorm的连接池
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 1. params.UserName 取得管理员信息 admininfo
	// 2. admininfo.salt + params.Password sha256 => saltPassword
	// 3. saltPassword == admininfo.password

	admin := &dao.Admin{}
	//这里复用了结构体，避免了创建开销
	admin, err = admin.LoginCheck(c, tx, params)
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 保存session
	sessInfo := &dto.AdminSessionInfo{
		ID:        admin.Id,
		UserName:  admin.UserName,
		LoginTime: time.Now(),
	}
	//序列化，转换为byte数组（从结构体转换为json串)
	sessBts, err := json.Marshal(sessInfo)
	if err != nil {
		//一定要进行验证，有些数据无法序列化
		middleware.ResponseError(c, 2002, err)
		return
	}
	sess := sessions.Default(c)
	// 	//从 c.Request 中读取 Cookie（比如 session_id=abc123）
	// 根据这个 ID 去 Session 存储（如 Redis）中查找对应的数据
	// 返回一个封装了读写接口的 Session 对象
	//2025/07/13 20:18:26 {"id":1,"username":"admin","login_time":"2025-07-13T20:18:26.674118965+08:00"}
	// log.Println(string(sessBts))
	sess.Set(public.AdminSessionInfoKey, string(sessBts))
	sess.Save() //保存到redis
	//颁发Token，先用用户名代替
	out := &dto.AdminLoginOutput{
		Token: admin.UserName,
	}
	middleware.ResponseSuccess(c, out) //返回的out是一个结构体（目前还没完成token的开发)
}

// ListPage godoc
// @Summary 管理员登出
// @Description 管理员登出
// @Tags 管理员接口
// @ID /admin_login/logout
// @Accept  json
// @Produce  json
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /admin_login/logout [get]
func (adminLogin *AdminLoginController) AdminLogout(c *gin.Context) { //注意GET不能有body

	sess := sessions.Default(c)
	sess.Delete(public.AdminSessionInfoKey)
	sess.Save() //保存到redis
	//颁发Token，先用用户名代替

	middleware.ResponseSuccess(c, "") //返回的out是一个结构体（目前还没完成token的开发)
}
