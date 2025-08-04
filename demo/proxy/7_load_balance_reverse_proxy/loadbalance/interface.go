package loadbalance

type LoadBalance interface {
	Add(...string) error
	Get(string) (string, error)
	//Update() //服务发现功能，后期补充
}
