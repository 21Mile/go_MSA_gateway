package dao

import (
	"time"

	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type Admin struct {
	Id        int       `json:"id" gorm:"primary_key" description:"自增主键"`
	UserName  string    `json:"user_name" gorm:"column:user_name" description:"管理员用户名"`
	Salt      string    `json:"salt" gorm:"column:salt" description:"盐值"`
	Password  string    `json:"password" gorm:"column:password" description:"管理员密码"`
	UpdatedAt time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	CreatedAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	IsDelete  int       `json:"is_delete" gorm:"column:is_delete" description:"是否删除"`
}

func (t *Admin) TableName() string {
	return "gateway_admin"
}

// 基于Admin结构体来查表 :这段代码的确是动态地根据传入的 admin 结构体字段来查询数据库 (根据search的非空字段来查找内容)
func (t *Admin) Find(c *gin.Context, tx *gorm.DB, search *Admin) (*Admin, error) {
	out := &Admin{}
	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Where(search).First(out).Error
	if err != nil {
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}
	return out, nil
}

// 检查密码是否正确 : login不再使用ID，因为用户角度无需知道自增主键（ID）
func (t *Admin) LoginCheck(c *gin.Context, tx *gorm.DB, params *dto.AdminLoginInput) (*Admin, error) {
	adminInfo, err := t.Find(c, tx, (&Admin{
		UserName: params.UserName,
		IsDelete: 0,
	}))
	if err != nil {

		return nil, errors.New("获取用户信息失败")
	}

	saltPassword := public.GenSaltPassword(adminInfo.Salt, params.Password)

	// 比对密码
	if saltPassword != adminInfo.Password {
		return nil, errors.New("密码错误，请重新输入")
	}

	return adminInfo, nil
}

// 基于Admin结构体来查表 :这段代码的确是动态地根据传入的 admin 结构体字段来查询数据库 (根据search的非空字段来查找内容)
func (t *Admin) Save(c *gin.Context, tx *gorm.DB) error {

	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Save(t).Error

	return err
}
