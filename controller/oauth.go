package controller

import (
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/middleware"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/dgrijalva/jwt-go"
	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
)

// ############## 注意：这个文件虽然在controller层，但是服务于http_proxy_router等代理服务，而不是dashboard服务
type OAuthController struct {
}

func OAuthRegister(group *gin.RouterGroup) {
	oauth := &OAuthController{}         //业务逻辑集中于Controller对象
	group.POST("/tokens", oauth.Tokens) //不需要鉴权

}

// Tokens godoc
// @Summary OAuth颁发token
// @Description 实现OAuth颁发token
// @Tags OAUTH
// @ID /oauth/tokens
// @Accept  json
// @Produce  json
// @Param body body dto.TokensInput true "body" //true代表的是必传
// @Success 200 {object} middleware.Response{data=dto.TokensOutput} "success"
// @Router /oauth/tokens [post]
func (Tokens *OAuthController) Tokens(c *gin.Context) {
	params := &dto.TokensInput{}
	// 参数绑定：将POST请求的数据，绑定到结构体的成员当中
	if err := params.BindValidParam(c); err != nil {
		middleware.ResponseError(c, 1001, err) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	//读取header头 :和前面的“Basic”字段划分开
	auth_header := strings.Split(c.GetHeader("Authorization"), " ")
	if len(auth_header) != 2 {
		middleware.ResponseError(c, 2001, errors.New("用户名或密码格式错误")) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	// 进行basic解密
	appSecret, err := base64.StdEncoding.DecodeString(auth_header[1])
	if err != nil {
		middleware.ResponseError(c, 2002, errors.New("用户名或密码格式错误(basic64解码失败)")) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	log.Println(string(appSecret))
	// 取出APPID
	appSecret_split := strings.Split(string(appSecret), ":")
	if len(appSecret_split) != 2 {
		middleware.ResponseError(c, 2003, errors.New("用户名或密码格式错误")) //这里的error code是我们自定义的状态码，不是http状态码
		return
	}
	// 获取app_list缓存
	appList := dao.AppManagerHandler.GetAppList()
	//匹配AppId
	for _, appInfo := range appList {
		if appInfo.AppID == appSecret_split[0] && appInfo.Secret == appSecret_split[1] {
			//账户密码正确
			claims := jwt.StandardClaims{
				Issuer:    appInfo.AppID,
				ExpiresAt: time.Now().Add(public.JwtExpires * time.Second).In(lib.TimeLocation).Unix(), //在当前时间的基础上增加一个小时，并转换为unix格式
			}
			//
			token, err := public.ClaimsEncode(claims)
			if err != nil {
				middleware.ResponseError(c, 2004, err)
				return
			}
			//基于jwt生成token

			out := &dto.TokensOutput{
				ExpiresIn:   public.JwtExpires,
				TokenType:   "Bearer",
				AccessToken: token,
				Scope:       "read-write",
			}

			middleware.ResponseSuccess(c, out) //返回的out是一个结构体（目前还没完成token的开发)
			return
		}
	}
	middleware.ResponseError(c, 2005, errors.New("App信息未能正确匹配")) //这里的error code是我们自定义的状态码，不是http状态码

}
