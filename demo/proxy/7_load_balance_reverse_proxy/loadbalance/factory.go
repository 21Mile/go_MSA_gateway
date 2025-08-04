package loadbalance

type LbType int

const (
	LbRandom LbType = iota // 枚举类型
	LbRoundRobin
	LbWeightRobin
	LbConsistentHash
)

func LoadBalanceFactory(lbtype LbType) LoadBalance {
	switch lbtype {
	case LbRandom:
		return &RandomBalance{}
	case LbRoundRobin:
		return &RoundRobinBalance{}
	case LbWeightRobin:
		return &WeightBalance{}
	case LbConsistentHash:
		return NewConsistentHashBalance(10, nil)
	default:
		return &RandomBalance{}
	}
	// Add方法的参数是...string类型，所以实现了通用

	return nil
}
