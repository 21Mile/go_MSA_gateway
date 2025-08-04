package loadbalance

import (
	"errors"
	"strconv"
)

//根据有效权重的动态变化，来控制节点的轮询与控制

type WeightNode struct {
	addr            string
	weight          int64 //权重
	currentWeight   int64 //当前权重
	effectiveWeight int64 //有效权重(通讯异常时-1，通讯成功+1,直到恢复到weight的大小)
}

type WeightBalance struct {
	curIndex int
	rss      []*WeightNode
	rsw      []int
	// 观察者模式
	conf LoadBalanceConf //观察主体（服务发现）
}

// 1. currentWeight=currentWeight+effectiveWeight
// 2. 选中最大的currentWeight作为选中节点
// 3. currentWeight=currentWeight-totalWeight(4+3+2=9)
// 增加节点
func (w *WeightBalance) Add(params ...string) error {
	if len(params) != 2 {
		return errors.New("param len need 2")
	}
	addr := params[0]
	parInt, err := strconv.ParseInt(params[1], 10, 64)
	if err != nil {
		return err
	}
	w.rss = append(w.rss, &WeightNode{
		addr:            addr,
		weight:          parInt,
		currentWeight:   parInt,
		effectiveWeight: parInt,
	})
	return nil
}

func (w *WeightBalance) Next() string {
	var totalWeight int64 = 0
	var best = new(WeightNode)
	for i := 0; i < len(w.rss); i++ {
		w := w.rss[i]
		totalWeight += w.effectiveWeight //计算有效权重
		w.currentWeight += w.effectiveWeight

		if w.effectiveWeight < w.weight { //只有通讯成功，才会对有效权重进行增减
			w.effectiveWeight++
		}
		if best == nil || w.currentWeight > best.currentWeight {
			best = w
		}

	}
	if best == nil {
		return ""
	}
	best.currentWeight -= totalWeight
	return best.addr
}

func (w *WeightBalance) Get(key string) (string, error) {
	return w.Next(), nil
}
