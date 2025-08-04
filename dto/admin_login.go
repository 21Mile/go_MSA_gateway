package dto

import (
	"github.com/21Mile/go_MSA_gateway/public"
	"time"

	"github.com/gin-gonic/gin"
)

// 结构体描述对应于swagger的数据，结构体描述后的注释，也会自动添加到swagger中
type AdminLoginInput struct {
	UserName string `json:"username" form:"username" comment:"用户名" example:"admin" validate:"required,valid_username"` //用户名(注意校验)
	Password string `json:"password" form:"password" comment:"密码" example:"123456" validate:"required"`                //密码
}

type AdminSessionInfo struct {
	ID        int       `json:"id"`
	UserName  string    `json:"username"`
	LoginTime time.Time `json:"login_time"`
}

// 结构体校验
func (param *AdminLoginInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

type AdminLoginOutput struct {
	Token string `json:"token" form:"token" comment:"token" example:"token"`
}
