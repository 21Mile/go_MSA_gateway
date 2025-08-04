package dao

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GrpcRule struct {
	ID             int64  `json:"id" gorm:"primary_key"`
	ServiceID      int64  `json:"service_id" gorm:"column:service_id" description:"服务ID"`
	Port           int    `json:"port" gorm:"column:port" description:"服务端口"`
	HeaderTransfor string `json:"header_transfor" gorm:"column:header_transfor" description:"header转换支持增加(add)、删除(del)、修改(edit) 格式: add headname headvalue"`
}

func (t *GrpcRule) TableName() string {
	return "gateway_service_grpc_rule"
}

func (t *GrpcRule) Find(c *gin.Context, tx *gorm.DB, search *GrpcRule) (*GrpcRule, error) {
	out := &GrpcRule{}
	// 这里版本有更新,现在可以自动跟踪上下文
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

func (t *GrpcRule) Save(c *gin.Context, tx *gorm.DB) error {

	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Save(t).Error
	return err
}
