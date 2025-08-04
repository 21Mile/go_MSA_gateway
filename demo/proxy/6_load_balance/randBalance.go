package loadbalance

import (
	"errors"
	"math/rand"
)

type LoadBalanceConf struct {
}
type RandomBalance struct {
	curIndex int
	rss      []string
	// 观察者模式
	conf LoadBalanceConf //观察主体（服务发现）
}

// 添加一个节点（用于处理事件）
func (r *RandomBalance) Add(params ...string) error {
	if len(params) == 0 {
		return errors.New("param len 1 at least")
	}
	addr := params[0] //ip地址
	r.rss = append(r.rss, addr)
	return nil
}

// 选择下一个节点
func (r *RandomBalance) Next() string {
	if len(r.rss) == 0 {
		return ""
	}
	r.curIndex = rand.Intn(len(r.rss))
	return r.rss[r.curIndex]

}

// 获取节点
func (r *RandomBalance) Get(key string) (string, error) {
	return r.Next(), nil
}
