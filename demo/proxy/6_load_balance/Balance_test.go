package loadbalance

import (
	"fmt"
	"testing"
)

func TestRandomBalance(t *testing.T) {
	rb := &RandomBalance{}
	rb.Add("127.0.0.1:2003") //0
	rb.Add("127.0.0.1:2004") //1
	rb.Add("127.0.0.1:2005") //2
	rb.Add("127.0.0.1:2006") //3
	rb.Add("127.0.0.1:2007") //4

	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
}

func TestRoundRobinBalance(t *testing.T) {
	rb := &RoundRobinBalance{}
	rb.Add("127.0.0.1:2003") //0
	rb.Add("127.0.0.1:2004") //1
	rb.Add("127.0.0.1:2005") //2
	rb.Add("127.0.0.1:2006") //3
	rb.Add("127.0.0.1:2007") //4

	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
}
func TestWeightBalance(t *testing.T) {
	rb := &WeightBalance{}
	rb.Add("127.0.0.1:2003", "10") //0
	rb.Add("127.0.0.1:2004", "20") //1
	rb.Add("127.0.0.1:2005", "40") //2
	// rb.Add("127.0.0.1:2006", "20") //3
	// rb.Add("127.0.0.1:2007", "10") //4

	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
	fmt.Println(rb.Next())
}

func TestConsistentHashBalance(t *testing.T) {
	// 初始化一致性哈希负载均衡器
	rb := NewConsistentHashBalance(10, nil)

	// 添加节点到哈希环
	rb.Add("127.0.0.1:2003") // 节点0
	rb.Add("127.0.0.1:2004") // 节点1
	rb.Add("127.0.0.1:2005") // 节点2
	rb.Add("127.0.0.1:2006") // 节点3
	rb.Add("127.0.0.1:2007") // 节点4

	// 测试URL哈希的路由结果
	fmt.Println("URL测试结果:")
	fmt.Println(rb.Get("http://127.0.0.1:2002/base/getinfo"))
	fmt.Println(rb.Get("http://127.0.0.1:2002/base/error"))
	fmt.Println(rb.Get("http://127.0.0.1:2002/base/getinfo"))
	fmt.Println(rb.Get("http://127.0.0.1:2002/base/changepwd"))

	// 测试IP哈希的路由结果
	fmt.Println("\nIP测试结果:")
	fmt.Println(rb.Get("127.0.0.1"))
	fmt.Println(rb.Get("192.168.0.1"))
	fmt.Println(rb.Get("127.0.0.1"))
}
