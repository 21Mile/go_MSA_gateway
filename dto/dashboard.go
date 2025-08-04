package dto

type PanelGroupDataOutput struct {
	ServiceNum      int64 `json:"service_num" form:"service_num" comment:"服务数量"`
	AppNum          int64 `json:"app_num" form:"app_num" comment:"租户数量"`
	CurrentQPS      int64 `json:"current_qps" form:"current_qps" comment:"当前QPS"`
	TodayRequestNum int64 `json:"today_request_num" form:"today_request_num" comment:"今日请求量"`
}

type FlowStatusOutput ServiceStatusOutput //提升可读性，借用服务状态的流量输出
// 服务类型占比
type DashServiceStatusItemOutput struct {
	Name     string `json:"name"`
	Value    int64  `json:"value"`
	LoadType int    `json:"load_type"`
}

// 服务状态
type DashServiceStatusOutput struct {
	Legend []string                      `json:"legend" form:"legend" comment:"图例"`
	Data   []DashServiceStatusItemOutput `json:"data" form:"data" comment:"数据"`
}
