package middleware

import (
	"errors"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/contrib/sessions"
	"github.com/gin-gonic/gin"
)

// session鉴权 - 来源于脚手架
func SessionAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		if adminInfo, ok := session.Get(public.AdminSessionInfoKey).(string); !ok || adminInfo == "" {
			ResponseError(c, InternalErrorCode, errors.New("user not login")) //基于鉴权脚手架的结果
			c.Abort()
			return
		}
		c.Next()
	}
}
