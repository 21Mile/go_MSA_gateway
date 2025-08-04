package public

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/e421083458/golang_common/lib"
	"github.com/gomodule/redigo/redis"
)

// redis实现流量统计

type RedisFlowCountService struct {
	AppID       string        // 应用ID，用于区分不同应用的统计
	Interval    time.Duration // 统计间隔时间
	QPS         int64         // 每秒请求数
	Unix        int64         // 上次统计的时间戳
	TickerCount int64         // 间隔内的请求数（内存计数器）
	TotalCount  int64         // 总请求数
}

// 创建一个新的Redis流量统计服务
func NewRedisFlowCountService(appID string, interval time.Duration) *RedisFlowCountService {
	reqCounter := &RedisFlowCountService{
		AppID:    appID,
		Interval: interval,
		QPS:      0,
		Unix:     0,
	}
	//启动后台goroutine进行定时统计。
	go func() {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println(err)
			}
		}()
		// 设置定时器
		ticker := time.NewTicker(interval)
		for {
			<-ticker.C //接收到定时器消息
			// 步骤1: 获取并重置内存计数器 -> 原子操作避免锁竞争
			// 1. 读取操作是原子的（不会读到部分更新的值）
			// 2. 内存可见性（其他goroutine的修改对当前goroutine可见）
			tickerCount := atomic.LoadInt64(&reqCounter.TickerCount) //获取数据
			// 1. 写入操作是原子的（不会写入部分值）
			// 2. 内存可见性（当前goroutine的修改对其他goroutine可见）
			atomic.StoreInt64(&reqCounter.TickerCount, 0) //重置数据

			currentTime := time.Now()
			// 步骤2: 将数据写入Redis
			// 按天和按小时分别统计
			dayKey := reqCounter.GetDayKey(currentTime)
			hourKey := reqCounter.GetHourKey(currentTime)
			// 使用管道批量写入Redis -> 提高性能
			if err := RedisConfPipline(func(c redis.Conn) {
				c.Send("INCRBY", dayKey, tickerCount)
				c.Send("EXPIRE", dayKey, 86400*2)
				c.Send("INCRBY", hourKey, tickerCount)
				c.Send("EXPIRE", hourKey, 86400*2)
			}); err != nil {
				fmt.Println("RedisConfPipline err", err)
				continue
			}
			// 步骤3: 计算QPS
			totalCount, err := reqCounter.GetDayData(currentTime)
			if err != nil {
				fmt.Println("reqCounter.GetDayData err", err)
				continue
			}
			nowUnix := time.Now().Unix()
			if reqCounter.Unix == 0 {
				reqCounter.Unix = time.Now().Unix()
				continue
			}
			tickerCount = totalCount - reqCounter.TotalCount // 计算间隔内新增请求数
			if nowUnix > reqCounter.Unix {
				reqCounter.TotalCount = totalCount                         // 更新总请求数
				reqCounter.QPS = tickerCount / (nowUnix - reqCounter.Unix) // 计算QPS
				reqCounter.Unix = time.Now().Unix()                        // 更新时间戳
			}
		}
	}()
	return reqCounter
}

// 生成日统计key: RedisFlowDayKey_20240115_app1
func (o *RedisFlowCountService) GetDayKey(t time.Time) string {
	dayStr := t.In(lib.TimeLocation).Format("20060102")
	return fmt.Sprintf("%s_%s_%s", RedisFlowDayKey, dayStr, o.AppID)
}

// 生成小时统计key: RedisFlowHourKey_2024011514_app1
func (o *RedisFlowCountService) GetHourKey(t time.Time) string {
	hourStr := t.In(lib.TimeLocation).Format("2006010215")
	return fmt.Sprintf("%s_%s_%s", RedisFlowHourKey, hourStr, o.AppID)
}

// 拉取数据
func (o *RedisFlowCountService) GetHourData(t time.Time) (int64, error) {
	return redis.Int64(RedisConfDo("GET", o.GetHourKey(t)))
}

func (o *RedisFlowCountService) GetDayData(t time.Time) (int64, error) {
	return redis.Int64(RedisConfDo("GET", o.GetDayKey(t)))
}

// 原子增加
func (o *RedisFlowCountService) Increase() { // 原子增加计数器
	go func() {
		defer func() {
			// 每次有请求时调用此方法增加计数
			if err := recover(); err != nil {
				fmt.Println(err)
			}
		}()
		atomic.AddInt64(&o.TickerCount, 1)
	}()
}
