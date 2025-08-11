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

// 熔断器配置
const (
	Timeout                = 1000 // 超时时间 1秒
	MaxConcurrentRequests  = 100  // 最大并发请求数
	RequestVolumeThreshold = 20   // 熔断器是否打开的最小请求数
	SleepWindow            = 5000 // 熔断器打开到半开状态的等待时间 5秒
	ErrorPercentThreshold  = 50   // 错误率阈值 50%
)

// Time
const (
	TimeLayout = "2006-01-02 15:04:05.999999999 -0700 MST m=+0.000000000"
)
