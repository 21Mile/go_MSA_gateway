package dto

import (
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
)

// 结构体描述对应于swagger的数据，结构体描述后的注释，也会自动添加到swagger中
type TokensInput struct {
	GrantType string `json:"grant_type" form:"grant_type" comment:"授权类型" example:"client_credentials" validate:"required"`
	Scope     string `json:"scope" form:"scope" comment:"权限范围" example:"read_write" validate:"required"`
}

// 结构体校验
func (param *TokensInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

type TokensOutput struct {
	AccessToken string `json:"access_token" form:"access_token" comment:"认证证书"`
	ExpiresIn   int    `json:"expires_in" form:"expires_in" comment:"过期时间"`
	TokenType   string `json:"token_type" form:"token_type" comment:"token类型"`
	Scope       string `json:"scope" form:"scope" comment:"权限范围"`
}
