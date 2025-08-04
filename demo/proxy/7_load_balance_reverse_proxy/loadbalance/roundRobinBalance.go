package loadbalance

import "errors"

type RoundRobinBalance struct {
	curIndex int
	rss      []string
	// 观察者模式
	conf LoadBalanceConf //观察主体（服务发现）
}

// 增加节点
func (r *RoundRobinBalance) Add(params ...string) error {
	if len(params) == 0 {
		return errors.New("param len 1 at least")
	}
	addr := params[0]
	r.rss = append(r.rss, addr)
	return nil
}

// 下一个节点
func (r *RoundRobinBalance) Next() string {
	if len(r.rss) == 0 {
		return ""
	}
	lens := len(r.rss)
	if r.curIndex > lens {
		//防止超出范围，触发未定义的情况(例如节点的增删情况)
		r.curIndex = 0
	}
	curAddr := r.rss[r.curIndex]
	r.curIndex = (r.curIndex + 1) % lens
	return curAddr
}

// 获取元素
func (r *RoundRobinBalance) Get(key string) (string, error) {
	//这里的key，是为了后面的一致性哈希轮询设置的
	return r.Next(), nil
}
