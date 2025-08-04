package public

import (
	"sync"
	"time"
)

// --- 业务逻辑 负载均衡 ---
var FlowCountHandler *FlowCounter //单例模式，启动时初始化

type FlowCounter struct {
	// todo 注意，这里保存在内存里会出现一个问题：访问过后的代理服务器，修改了配置信息（写入数据库），但是内存里的缓存是不变的，所以必须重启server（严重错误）
	RedisFlowCountMap   map[string]*RedisFlowCountService //服务多的时候使用map(map需要加锁)
	RedisFlowCountSlice []*RedisFlowCountService          //服务少的时候用slice
	Locker              sync.RWMutex
}

func NewFlowCounter() *FlowCounter {
	return &FlowCounter{
		RedisFlowCountMap:   map[string]*RedisFlowCountService{},
		RedisFlowCountSlice: []*RedisFlowCountService{},
		Locker:              sync.RWMutex{},
	}
}



func init() {
	FlowCountHandler = NewFlowCounter()
}

// 这里为了避免循环引用包的问题，使用的不是ServiceDetail，而是serviceName，以供dao层调用
func (counter *FlowCounter) GetCounter(serviceName string) (*RedisFlowCountService, error) {
	//先查找是否存在缓存中
	for _, item := range counter.RedisFlowCountSlice {
		// 只有第一次查找的时候，才会执行后面的代码；如果在缓存中存在记录，就不会执行后面的逻辑
		if item.AppID == serviceName {
			return item, nil
		}
	}
	//如果不存在缓存中，那么返回一个新建的并且写入缓存即可
	newService := NewRedisFlowCountService(
		serviceName,
		time.Second,
	)

	counter.RedisFlowCountSlice = append(counter.RedisFlowCountSlice, newService)
	counter.Locker.Lock()
	counter.RedisFlowCountMap[serviceName] = newService
	counter.Locker.Unlock()
	// 返回对象
	return newService, nil

}
