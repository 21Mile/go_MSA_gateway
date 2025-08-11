package controller

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type AdminController struct {
}

func AdminRegister(group *gin.RouterGroup) {
	admin := &AdminController{}
	group.GET("/admin_info", admin.AdminInfo)
	group.POST("/change_pwd", admin.Change_pwd)
}

// ListPage godoc
// @Summary 管理员信息
// @Description 管理员信息
// @Tags 管理员接口
// @ID /admin/admin_info
// @Accept  json
// @Produce  json
// @Success 200 {object} middleware.Response{data=dto.AdminInfoOutput} "success"
// @Router /admin/admin_info [get]
func (adminLogin *AdminController) AdminInfo(c *gin.Context) {
	//	1.读取SessionKey对应json转换为结构体
	//	2.取出数据然后封装输出结构体
	sess := sessions.Default(c)

	sessInfo := sess.Get(public.AdminSessionInfoKey)
	// sessInfo_Str := sessInfo.(string) //类型断言
	adminSessionInfo := &dto.AdminSessionInfo{}

	err := json.Unmarshal([]byte(fmt.Sprint(sessInfo)), adminSessionInfo) //第二个参数为dst
	if err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}
	out := &dto.AdminInfoOutput{
		UserName:     adminSessionInfo.UserName,
		ID:           adminSessionInfo.ID,
		LoginTime:    time.Now(),
		Avatar:       "http://119.3.155.113:5244/d/%E6%9C%8D%E5%8A%A1%E5%99%A8%E7%BD%91%E7%9B%98/%E6%96%87%E4%BB%B6%E4%BC%A0%E8%BE%93/head.jpeg?sign=-PkWHHblM7fKmJVGGvRG3Ijq5DSXTOnjD3lmfQfwieU=:0",
		Introduction: "hello world",
		Roles:        []string{"admin"},
	}
	middleware.ResponseSuccess(c, out)
}

// ListPage godoc
// @Summary 修改管理员密码
// @Description 修改管理员密码
// @Tags 管理员接口
// @ID /admin/change_pwd
// @Accept  json
// @Produce  json
// @Param body body dto.AdminLoginInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=string} "success"
// @Router /admin/change_pwd [post]
func (adminLogin *AdminController) Change_pwd(c *gin.Context) {
	params := &dto.ChangePwdInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 1001, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}

	//	1.读取SessionKey对应json转换为结构体，获取用户信息
	//	2.利用ID或者username去数据库查询
	//	3.利用加盐操作,params.password+ adminInfo.salt通过sha256生成一个新的saltpassword
	//	4.saltPassword==>adminInfo.password，数据库执行保存
	sess := sessions.Default(c) //sessions.Default(c) 返回当前用户的 session 实例，通常是基于 cookie 或 header 中的 session ID。
	sessInfo := sess.Get(public.AdminSessionInfoKey)
	// sessInfo_Str := sessInfo.(string) //类型断言
	adminSessionInfo := &dto.AdminSessionInfo{}
	//将session的数据绑定到结构体
	err := json.Unmarshal([]byte(fmt.Sprint(sessInfo)), adminSessionInfo) //第二个参数为dst
	if err != nil {
		middleware.ResponseError(c, 2000, err)
		return
	}

	// 首先，先拿到gorm的连接池(从连接池中获取一个连接，复用)
	tx, err := lib.GetGormPool("default")
	if err != nil {
		middleware.ResponseError(c, 2001, err)
		return
	}
	// 查找 user信息
	adminInfo := &dao.Admin{}
	adminInfo, err = adminInfo.Find(c, tx, (&dao.Admin{
		Id: adminSessionInfo.ID,
	}))
	if err != nil || adminInfo.UserName != adminSessionInfo.UserName {
		middleware.ResponseError(c, 2002, err)
	}
	// 生成新的加盐password
	saltPassword := public.GenSaltPassword(adminInfo.Salt, params.Password)

	// 写入数据库
	adminInfo.Password = saltPassword
	err = adminInfo.Save(c, tx)
	if err != nil {
		middleware.ResponseError(c, 2003, err)
	}
	// TODO: 需要引入修改密码后，退出登录的逻辑
	middleware.ResponseSuccess(c, "")
}
