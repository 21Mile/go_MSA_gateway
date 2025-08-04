package dto

import (
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
)

type AppListInput struct {
	Info     string `json:"info" form:"info" comment:"关键词" example:"" validate:""`
	PageNo   int    `json:"page_no" form:"page_no" comment:"页数" example:1 validate:"required,min=1,max=999"`
	PageSize int    `json:"page_size" form:"page_size" comment:"每页的条目个数" example:20 validate:"required,min=1,max=999"`
}

// 结构体校验
func (param *AppListInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

type AppListItemOutput struct {
	ID       int64  `json:"id" form:"id" example:59`
	AppID    string `json:"app_id" form:"app_id" example:"test_id" comment:"租户id"`
	Name     string `json:"name" form:"name" example:"example name" comment:"租户名称"`
	Secret   string `json:"secret" form:"secret" example:"" comment:"密钥"`
	WhiteIPS string `json:"white_ips" form:"white_ips" example:"" comment:"ip白名单,支持前缀匹配"`
	Qpd      int64  `json:"qpd" form:"qpd" example:0 comment:"日请求量限制"`
	Qps      int64  `json:"qps" form:"qps" example:0 comment:"每秒请求量限制"`
	//其他字段
	RealQpd int64 `json:"real_qpd" form:"real_qpd" example:0 comment:"真实qpd字段" `
	RealQps int64 `json:"real_qps" form:"real_qps" example:0 comment:"真实qps字段" `
}

type AppListOutput struct {
	Total int64               `json:"total" form:"total" comment:"总数" example:1 validate:""`
	List  []AppListItemOutput `json:"list" form:"list" comment:"列表"  validate:"required"` // TODO: 这里的total我怀疑是错误的
}

// --- 租户详情 ---
type AppInput struct {
	ID    int64  `json:"id" form:"id" example:10 comment:"租户序号" validate:"required"`
	AppID string `json:"app_id" form:"app_id" comment:"租户ID" example:"cyan_test_app" `
}

// 结构体校验
func (param *AppInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- 租户添加 ---
type AppAddHttpInput struct {
	AppID    string `json:"app_id" form:"app_id"  comment:"租户id" example:"cyan_test_app" validate:"required,valid_service_name"`
	Name     string `json:"name" form:"name"  comment:"租户名称" example:"this is cyan_test_app"`
	Secret   string `json:"secret" form:"secret"  comment:"密钥" example:""`
	WhiteIPS string `json:"white_ips" form:"white_ips"  example:"" comment:"ip白名单,支持前缀匹配" validate:"valid_ip_list"`
	Qpd      int64  `json:"qpd" form:"qpd" example:0  comment:"日请求量限制"`
	Qps      int64  `json:"qps" form:"qps" example:0   comment:"每秒请求量限制"`
}

// 结构体校验
func (param *AppAddHttpInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- 租户更新 ---
type AppUpdateHttpInput struct {
	ID       int64  `json:"id" form:"id" example:10 comment:"租户序号" validate:"required"`
	AppID    string `json:"app_id" form:"app_id" example:"cyan_test_app" comment:"租户id" validate:"required,valid_service_name"` //这里使用和valid_service_name相同的验证规则
	Name     string `json:"name" form:"name" example:"cyan_test_app" comment:"租户名称	"`
	Secret   string `json:"secret" form:"secret" example:"" comment:"密钥"`
	WhiteIPS string `json:"white_ips" form:"white_ips" example:"" comment:"ip白名单,支持前缀匹配"`
	Qpd      int64  `json:"qpd" form:"qpd" example:0 comment:"日请求量限制"`
	Qps      int64  `json:"qps"form:"qps" example:0 comment:"每秒请求量限制"`
}

// 结构体校验
func (param *AppUpdateHttpInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- 租户状态 ---
type AppStatusOutput struct {
	Today     []int64 `json:"today" form:"today" comment:"今日流量" example:1 validate:""`
	Yesterday []int64 `json:"yesterday" form:"yesterday" comment:"昨日流量" example:1 validate:""`
}
type AppStatusInput struct {
	ID    int64  `json:"id" form:"id" comment:"租户的序号ID" validate:"required" `
	AppID string `json:"app_id"  form:"app_id" example:"cyan_test_app" comment:"租户id" validate:""`
}

// 结构体校验
func (param *AppStatusInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- 租户删除 ---
type AppDeleteInput struct {
	ID    int64  `json:"id" form:"id" comment:"租户的序号ID" validate:"required" `
	AppID string `json:"app_id" form:"app_id" comment:"租户ID(AppID)" validate:"required,valid_service_name"`
}

// 结构体校验
func (param *AppDeleteInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}
