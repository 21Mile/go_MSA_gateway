package dao

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HttpRule struct {
	ID             int64  `json:"id" gorm:"primary_key"`
	ServiceID      int64  `json:"service_id" gorm:"column:service_id" description:"服务ID"`
	RuleType       int    `json:"rule_type" gorm:"column:rule_type" description:"匹配类型 domain=域名, url_prefix=url前缀"`
	Rule           string `json:"rule" gorm:"column:rule" description:"type=domain表示域名, type=url_prefix时表示url前缀"`
	Need_Https     int    `json:"need_https" gorm:"need_https" description:"type=支持https 1=支持"`
	Need_Strip_Uri int    `json:"need_strip_uri" gorm:"need_strip_uri" description:"启用strip_uri 1=启用"`
	NeedWebsocket  int    `json:"need_websocket" gorm:"column:need_websocket" description:"启用websocket 1=启用"`
	UrlRewrite     string `json:"url_rewrite" gorm:"column:url_rewrite" description:"url重写功能,每行一个	"`
	HeaderTransfor string `json:"header_transfor" gorm:"column:header_transfor" description:"header转换支持增加(add)、删除(del)、修改(edit) 格式: add headname headvalue	"`
}

func (t *HttpRule) TableName() string {
	return "gateway_service_http_rule"
}

func (t *HttpRule) Find(c *gin.Context, tx *gorm.DB, search *HttpRule) (*HttpRule, error) {
	out := &HttpRule{}
	find := tx.WithContext(c).Where(search).First(out)
	err := find.Error
	if err != nil { // 查找出现错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}

	return out, nil
}

func (t *HttpRule) Save(c *gin.Context, tx *gorm.DB) error {

	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Save(t).Error
	return err
}
