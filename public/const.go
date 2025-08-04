package public

const (
	ValidatorKey        = "ValidatorKey"
	TranslatorKey       = "TranslatorKey"
	AdminSessionInfoKey = "AdminSessionInfoKey"
	// 代理模式
	LoadTypeHTTP = 0 //代理HTTP
	LoadTypeTCP  = 1 //代理TCP
	LoadTypeGRPC = 2 //代理grpc

	// 接入方式
	HTTPRuleTypePrefixURL = 0
	HTTPRuleTypeDomain    = 1
	// redis流量统计
	RedisFlowDayKey  = "flow_day_count"
	RedisFlowHourKey = "flow_hour_count"
	// 流量统计前缀 + 流量限制前缀 （复用逻辑）
	FlowTotal         = "flow_total&&"
	FlowServicePrefix = "flow_service&&"
	FlowAppPrefix     = "flow_app&&"
	// jwt key
	JwtExpires = 60 * 60 //一小时作为失效期
)

var JWTSignKey = []byte("your_secret_key_here")

var (
	LoadTypeMap = map[int]string{
		LoadTypeHTTP: "HTTP",
		LoadTypeTCP:  "TCP",
		LoadTypeGRPC: "GRPC",
	}
)
