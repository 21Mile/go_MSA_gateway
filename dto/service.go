package dto

import (
	"github.com/21Mile/go_MSA_gateway/public"

	"github.com/gin-gonic/gin"
)

type ServiceListInput struct {
	Info     string `json:"info" form:"info" comment:"关键词" example:"" validate:""`
	PageNo   int    `json:"page_no" form:"page_no" comment:"页数" example:1 validate:"required"`
	PageSize int    `json:"page_size" form:"page_size" comment:"每页的条目个数" example:20 validate:"required"`
}

// 结构体校验
func (param *ServiceListInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// 列表项目：注意这里不是参照数据库的数据来设置，而是参照我们需要的字段（也就是说，在List的界面中，需要什么字段，我们就在这里列出；至于怎么从数据库中获取这些字段，并组合绑定到结构体，这就是我们后面需要做的）
type ServiceListItemOutput struct {
	ID int64 `json:"id" form:"id" comment:"服务的ID" example:000000 validate:""` //注意这是int64，对应于mysql里的bigint

	ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"" validate:""` //注意这是int64，对应于mysql里的bigint
	ServiceDesc string `json:"service_desc" form:"service_desc" comment:"服务的描述" example:"" validate:""`
	LoadType    int    `json:"load_type" form:"load_type" comment:"服务类型" example:1 validate:""`
	ServiceAddr string `json:"service_addr" form:"service_addr" comment:"服务的ID" example:"" validate:""`
	QPS         int64  `json:"qps" form:"qps" comment:"每秒查询量" example:1 validate:""`
	QPD         int64  `json:"qpd" form:"qpd" comment:"每日查询量" example:1 validate:""`
	TotalNode   int    `json:"total_node" form:"total_node" comment:"每日查询量" example:1 validate:""`
}
type ServiceListOutput struct {
	Total int64                   `json:"total" form:"total" comment:"总数" example:1 validate:""`
	List  []ServiceListItemOutput `json:"list" form:"list" comment:"列表"  validate:"required"` // TODO: 这里的total我怀疑是错误的
}

// --- service 删除 ---

type ServiceDeleteInput struct {
	// ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"" validate:"required"`
	ID int64 `json:"id" form:"id" comment:"服务ID" example:"56" validate:"required"`
}

// 结构体校验
func (param *ServiceDeleteInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- service Add HTTP ---

// 一定要理解透彻：DTO是更靠近controller的，它的组合方式是从业务逻辑出发的，比如一个业务需要2张表中的各自的部分数据，那么就需要在dto中用一个结构体来操作两张表的数据
type ServiceAddHTTPInput struct {
	// HTTP服务字段:gateway_service_http_rule
	// 不需要传送ID，也不能传送ID，因为ID是由数据库分配的，自增主键
	ServiceName    string `json:"service_name" form:"service_name" comment:"服务名" example:"test_http_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc    string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_http_service_indb" validate:"required,max=255,min=1"`     //服务描述校验
	RuleType       int    `json:"rule_type" form:"rule_type" comment:"接入类型" example:0 validate:"max=1,min=0"`
	Rule           string `json:"rule" form:"rule" comment:"接入路径：域名或者前缀" example:"/test_http_service_indb" validate:"required,valid_rule"`
	NeedHttps      int    `json:"need_https" form:"need_https" comment:"支持https" example:"0" validate:"max=1,min=0"`
	NeedStripURI   int    `json:"need_strip_uri" form:"need_strip_uri" comment:"启用strip_uri" example:"0" validate:"max=1,min=0"`
	NeedWebsocket  int    `json:"need_websocket" form:"need_websocket" comment:"是否支持websocket" example:"0" validate:"max=1,min=0"`
	URLRewrite     string `json:"url_rewrite" form:"url_rewrite" comment:"url重写功能" example:"" validate:"valid_url_rewrite"`
	HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header转换" example:"" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"" validate:"required,valid_ip_port_list"`                       //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"" validate:"required,valid_weight_list"`                //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceAddHTTPInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- HTTP服务更新 ---

type ServiceUpdateHTTPInput struct {
	//更新服务需要使用ID
	ID             int64  `json:"id" form:"id" comment:"服务ID" example:"62" validate:"required,min=1"`                                                     //服务ID
	ServiceName    string `json:"service_name" form:"service_name" comment:"服务名" example:"test_http_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc    string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_http_service_indb" validate:"required,max=255,min=1"`     //服务描述校验
	RuleType       int    `json:"rule_type" form:"rule_type" comment:"接入类型" example:0 validate:"max=1,min=0"`
	Rule           string `json:"rule" form:"rule" comment:"接入路径：域名或者前缀" example:"/test_http_service_indb" validate:"required,valid_rule"`
	NeedHttps      int    `json:"need_https" form:"need_https" comment:"支持https" example:"0" validate:"max=1,min=0"`
	NeedStripURI   int    `json:"need_strip_uri" form:"need_strip_uri" comment:"启用strip_uri" example:"0" validate:"max=1,min=0"`
	NeedWebsocket  int    `json:"need_websocket" form:"need_websocket" comment:"是否支持websocket" example:"0" validate:"max=1,min=0"`
	URLRewrite     string `json:"url_rewrite" form:"url_rewrite" comment:"url重写功能" example:"" validate:"valid_url_rewrite"`
	HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header转换" example:"" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"127.0.0.1:80" validate:"required,valid_ip_port_list"`           //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"1" validate:"required,valid_weight_list"`               //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceUpdateHTTPInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- 服务状态 ---
type ServiceStatusOutput struct {
	Today     []int64 `json:"today" form:"today" comment:"今日流量" example:1 validate:""`
	Yesterday []int64 `json:"yesterday" form:"yesterday" comment:"昨日流量" example:1 validate:""`
}

//  --- TCP服务添加 ---

type ServiceAddTcpInput struct {
	ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"test_tcp_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_tcp_service_indb" validate:"required,max=255,min=1"`     //服务描述校验
	Port        int    `json:"port" gorm:"column:port" description:"端口" validate:"required"`
	// 请求头转换字段(TODO 可能有点问题)
	// HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header头转换" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"127.0.0.1:80" validate:"required,valid_ip_port_list"`           //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"1" validate:"required,valid_weight_list"`               //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceAddTcpInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

type ServiceUpdateTcpInput struct {
	ID          int64  `json:"id" form:"id" comment:"服务ID" example:"62" validate:"required,min=1"`
	ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"test_tcp_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_tcp_service_indb" validate:"required,max=255,min=1"`     //服务描述校验
	Port        int    `json:"port" gorm:"column:port" description:"端口" validate:"required"`
	// 请求头转换字段(TODO 可能有点问题)
	// HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header头转换" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"127.0.0.1:80" validate:"required,valid_ip_port_list"`           //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"1" validate:"required,valid_weight_list"`               //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceUpdateTcpInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

// --- gRpc服务添加 ---

type ServiceAddGrpcInput struct {
	ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"test_tcp_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_tcp_service_indb" validate:"required,max=255,min=1"`     //服务描述校验

	// rule 字段
	Port           int    `json:"port" gorm:"column:port" description:"端口" validate:"required"`
	HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header头转换" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"127.0.0.1:80" validate:"required,valid_ip_port_list"`           //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"1" validate:"required,valid_weight_list"`               //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceAddGrpcInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}

type ServiceUpdateGrpcInput struct {
	ID          int64  `json:"id" form:"id" comment:"服务ID" example:"62" validate:"required,min=1"`
	ServiceName string `json:"service_name" form:"service_name" comment:"服务名" example:"test_tcp_service_indb" validate:"required,valid_service_name"` //服务名称校验
	ServiceDesc string `json:"service_desc" form:"service_desc" comment:"服务描述" example:"test_tcp_service_indb" validate:"required,max=255,min=1"`     //服务描述校验
	// rule 字段
	Port           int    `json:"port" gorm:"column:port" description:"端口" validate:"required"`
	HeaderTransfor string `json:"header_transfor" form:"header_transfor" comment:"header头转换" validate:"valid_header_transfor"`
	// 权限认证字段： gateway_service_access_control
	OpenAuth          int    `json:"open_auth" form:"open_auth" comment:"是否开启权限" example:"0" validate:"max=1,min=0"`
	BlackList         string `json:"black_list" form:"black_list" comment:"黑名单ip" example:"" validate:""`
	WhiteList         string `json:"white_list" form:"white_list" comment:"白名单ip" example:"" validate:""`
	ClientipFlowLimit int    `json:"clientip_flow_limit" form:"clientip_flow_limit" comment:"客户端限流" example:"0" validate:"min=0"`
	ServiceFlowLimit  int    `json:"service_flow_limit" form:"service_flow_limit" comment:"服务端限流" example:"0" validate:"min=0"`
	// 负载均衡字段
	RoundType              int    `json:"round_type" form:"round_type" comment:"轮询方式" example:"0" validate:"max=3,min=0"`                                //轮询方式
	IpList                 string `json:"ip_list" form:"ip_list" comment:"ip列表" example:"127.0.0.1:80" validate:"required,valid_ip_port_list"`           //ip列表
	WeightList             string `json:"weight_list" form:"weight_list" comment:"权重列表" example:"1" validate:"required,valid_weight_list"`               //权重列表
	UpstreamConnectTimeout int    `json:"upstream_connect_timeout" form:"upstream_connect_timeout" comment:"建立连接超时, 单位s" example:"0" validate:"min=0"`   //建立连接超时, 单位s
	UpstreamHeaderTimeout  int    `json:"upstream_header_timeout" form:"upstream_header_timeout" comment:"获取header超时, 单位s" example:"0" validate:"min=0"` //获取header超时, 单位s
	UpstreamIdleTimeout    int    `json:"upstream_idle_timeout" form:"upstream_idle_timeout" comment:"链接最大空闲时间, 单位s" example:"0" validate:"min=0"`       //链接最大空闲时间, 单位s
	UpstreamMaxIdle        int    `json:"upstream_max_idle" form:"upstream_max_idle" comment:"最大空闲链接数" example:"0" validate:"min=0"`                     //最大空闲链接数

}

func (param *ServiceUpdateGrpcInput) BindValidParam(c *gin.Context) error {
	return public.DefaultGetValidParams(c, param)
}
