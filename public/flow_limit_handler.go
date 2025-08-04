package public

import (
	"sync"

	"golang.org/x/time/rate"
)

// --- 业务逻辑 负载均衡 ---
var FlowLimitHandler *FlowLimiter //单例模式，启动时初始化

type FlowLimiter struct {
	// todo 注意，这里保存在内存里会出现一个问题：访问过后的代理服务器，修改了配置信息（写入数据库），但是内存里的缓存是不变的，所以必须重启server（严重错误）
	FlowLimitMap   map[string]*FlowLimiterItem //服务多的时候使用map(map需要加锁)
	FlowLimitSlice []*FlowLimiterItem          //服务少的时候用slice
	Locker         sync.RWMutex
}

type FlowLimiterItem struct {
	ServiceName string
	Limiter     *rate.Limiter
}

// --func---

func NewFlowLimiter() *FlowLimiter {
	return &FlowLimiter{
		FlowLimitMap:   map[string]*FlowLimiterItem{},
		FlowLimitSlice: []*FlowLimiterItem{},
		Locker:         sync.RWMutex{},
	}
}

func init() {
	FlowLimitHandler = NewFlowLimiter()

}

// 这里为了避免循环引用包的问题，使用的不是ServiceDetail，而是serviceName，以供dao层调用
// 此处的qps不是实时更新的，而是创建服务的时候，设置的qps限流
func (limiter *FlowLimiter) GetLimiter(serviceName string, qps float64) (*rate.Limiter, error) {
	//先查找是否存在缓存中
	for _, item := range limiter.FlowLimitSlice {
		// 只有第一次查找的时候，才会执行后面的代码；如果在缓存中存在记录，就不会执行后面的逻辑
		if item.ServiceName == serviceName {
			return item.Limiter, nil
		}
	}
	//如果不存在缓存中，那么返回一个新建的并且写入缓存即可

	newLimiter := rate.NewLimiter(rate.Limit(qps), // 	平均速率限制: 允许的长期平均处理速率为 qps 个请求/秒。
		int(qps*3)) // 突发处理能力: 允许最多一次性处理 qps * 3 个请求（突发流量），之后必须回到 qps 的平均速率。
	newLimiterItem := &FlowLimiterItem{
		ServiceName: serviceName,
		Limiter:     newLimiter}

	limiter.FlowLimitSlice = append(limiter.FlowLimitSlice, newLimiterItem)
	limiter.Locker.Lock()
	limiter.FlowLimitMap[serviceName] = newLimiterItem
	limiter.Locker.Unlock()
	// 返回对象
	return newLimiter, nil

}
