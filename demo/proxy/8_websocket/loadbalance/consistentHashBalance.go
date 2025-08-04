package loadbalance

import (
	"errors"
	"hash/crc32"
	"sort"
	"strconv"
	"sync"
)

type Hash func(data []byte) uint32
type Uint32Slice []uint32

func (s Uint32Slice) Len() int {
	return len(s) //实现了sort的接口
}
func (s Uint32Slice) Less(i, j int) bool {
	return s[i] < s[j]
}
func (s Uint32Slice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i] //交换内容
}

type ConsistentHashBalance struct {
	mux      sync.RWMutex
	hash     Hash
	replicas int //重复因子，每个真实节点对应的虚拟节点个数
	keys     Uint32Slice
	hashMap  map[uint32]string
	conf     LoadBalanceConf //用于实现服务发现
}

// --- 成员函数 ---
func NewConsistentHashBalance(replicas int, fn Hash) *ConsistentHashBalance {
	m := &ConsistentHashBalance{
		replicas: replicas,
		hash:     fn,
		hashMap:  make(map[uint32]string),
	}
	if m.hash == nil {
		m.hash = crc32.ChecksumIEEE //32位空间的hash环
	}
	return m
}

// 添加服务节点
func (c *ConsistentHashBalance) Add(params ...string) error {
	if len(params) < 1 {
		return errors.New("param len 1 at least")
	}
	addr := params[0]

	var per int = -1
	if len(params) == 2 {
		per, _ = strconv.Atoi(params[1])
	}
	if per == -1 {
		per = c.replicas
	}
	c.mux.Lock() //写锁
	defer c.mux.Unlock()
	for i := 0; i < per; i++ {
		hash := c.hash([]byte(strconv.Itoa(i) + addr))
		c.keys = append(c.keys, hash) //将每个哈希值，加入keys
		c.hashMap[hash] = addr        //存储值

	}
	sort.Sort(c.keys) //对节点key进行排序

	return nil

}

func (c *ConsistentHashBalance) Isempty() bool {
	return len(c.keys) == 0
}
func (c *ConsistentHashBalance) Get(key string) (string, error) {
	if c.Isempty() {
		return "", errors.New("node is empty")
	}
	hash := c.hash([]byte(key))
	// 二分查找，找到环上大于哈希值的最近的那个节点
	idx := sort.Search(len(c.keys), func(i int) bool { //这里的二分查找已经封装
		return c.keys[i] >= hash
	})
	if idx == len(c.keys) {
		idx = 0
	}
	c.mux.RLock()
	defer c.mux.RUnlock()
	return c.hashMap[c.keys[idx]], nil
}
