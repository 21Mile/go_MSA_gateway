package dao

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/21Mile/go_MSA_gateway/public"
	"github.com/21Mile/go_MSA_gateway/services/load_balance"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LoadBalance struct {
	ID            int64  `json:"id" gorm:"primary_key"`
	ServiceID     int64  `json:"service_id" gorm:"column:service_id" description:"服务id	"`
	CheckMethod   int    `json:"check_method" gorm:"column:check_method" description:"检查方法 tcpchk=检测端口是否握手成功	"`
	CheckTimeout  int    `json:"check_timeout" gorm:"column:check_timeout" description:"check超时时间	"`
	CheckInterval int    `json:"check_interval" gorm:"column:check_interval" description:"检查间隔, 单位s		"`
	RoundType     int    `json:"round_type" gorm:"column:round_type" description:"轮询方式 round/weight_round/random/ip_hash"`
	IpList        string `json:"ip_list" gorm:"column:ip_list" description:"ip列表"`
	WeightList    string `json:"weight_list" gorm:"column:weight_list" description:"权重列表"`
	ForbidList    string `json:"forbid_list" gorm:"column:forbid_list" description:"禁用ip列表"`

	UpstreamConnectTimeout int `json:"upstream_connect_timeout" gorm:"column:upstream_connect_timeout" description:"下游建立连接超时, 单位s"`
	UpstreamHeaderTimeout  int `json:"upstream_header_timeout" gorm:"column:upstream_header_timeout" description:"下游获取header超时, 单位s	"`
	UpstreamIdleTimeout    int `json:"upstream_idle_timeout" gorm:"column:upstream_idle_timeout" description:"下游链接最大空闲时间, 单位s	"`
	UpstreamMaxIdle        int `json:"upstream_max_idle" gorm:"column:upstream_max_idle" description:"下游最大空闲链接数"`
}

func (t *LoadBalance) TableName() string {
	return "gateway_service_load_balance"
}

func (t *LoadBalance) Find(c *gin.Context, tx *gorm.DB, search *LoadBalance) (*LoadBalance, error) {
	out := &LoadBalance{}
	// 这里版本有更新,现在可以自动跟踪上下文
	find := tx.WithContext(c).Where(search).First(out)
	err := find.Error
	if err != nil { // 查找出现错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, err //使用的是pkg包下的errors,可以打印堆栈信息
	}

	return out, nil
}

func (t *LoadBalance) Save(c *gin.Context, tx *gorm.DB) error {

	// 这里版本有更新,现在可以自动跟踪上下文
	err := tx.WithContext(c).Save(t).Error
	return err
}
func (t *LoadBalance) GetIPListByModel() []string {
	return strings.Split(t.IpList, ",") //分割开所有ip

}

func (t *LoadBalance) GetWeightListByModel() []string {
	return strings.Split(t.WeightList, ",") //分割开所有ip
}

// --- 业务逻辑 负载均衡 ---
var LoadBalancerHandler LoadBalancer

type LoadBalancer struct {
	// todo 注意，这里保存在内存里会出现一个问题：访问过后的代理服务器，修改了配置信息（写入数据库），但是内存里的缓存是不变的，所以必须重启server（严重错误）
	LoadBalanceMap   map[string]*LoadBalancerItem //服务多的时候使用map(map需要加锁)
	LoadBalanceSlice []*LoadBalancerItem          //服务少的时候用slice
	Locker           sync.RWMutex
}

func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		LoadBalanceMap:   map[string]*LoadBalancerItem{},
		LoadBalanceSlice: []*LoadBalancerItem{},
		Locker:           sync.RWMutex{},
	}
}

type LoadBalancerItem struct {
	LoadBalance load_balance.LoadBalance
	ServiceName string
}

func init() {
	LoadBalancerHandler = *NewLoadBalancer()

}

// 三个变量依次是：负载均衡管理器、负载均衡字段表、负载均衡对象
// 其逻辑是负载均衡管理器查找对应的负载均衡字段表，创建每一个负载均衡对象并返回
func (lbr *LoadBalancer) GetLoadBalancer(sd *ServiceDetail) (load_balance.LoadBalance, error) {
	//先查找是否存在缓存中
	for _, lbrItem := range lbr.LoadBalanceSlice {
		// 只有第一次查找的时候，才会执行后面的代码；如果在缓存中存在记录，就不会执行后面的逻辑 TODO
		if lbrItem.ServiceName == sd.Info.ServiceName {
			return lbrItem.LoadBalance, nil
		}
	}
	schema := "http://" //服务前缀
	if sd.Info.LoadType == public.LoadTypeHTTP && sd.HttpRule.Need_Https == 1 {
		schema = "https://"
	}
	// 如果是tcp或者grpc服务，则不需要去匹配前缀，提取ip和端口（他们直接输入的下游服务器地址就是IP+端口）
	if sd.Info.LoadType == public.LoadTypeTCP || sd.Info.LoadType == public.LoadTypeGRPC {
		schema = ""
	}

	// prefix := ""
	// if sd.HttpRule.RuleType == public.HTTPRuleTypePrefixURL {
	// 	prefix = sd.HttpRule.Rule
	// }

	// 获取轮询信息
	ipList := sd.LoadBalance.GetIPListByModel()
	weightList := sd.LoadBalance.GetWeightListByModel()
	ipConf := map[string]string{} //负载均衡配置信息
	for ipIndex, ipItem := range ipList {
		// key 为ip，值为权重
		ipConf[ipItem] = weightList[ipIndex] //提取ip信息()
	}
	// 先获取配置
	mConf, err := load_balance.NewLoadBalanceCheckConf(
		fmt.Sprintf("%s%s", schema, "%s"), //这里的format是两个字符串，其中第二个字符串就是"%s"
		ipConf)

	if err != nil {
		return nil, err
	}
	lb := load_balance.LoadBalanceFactorWithConf(load_balance.LbType(sd.LoadBalance.RoundType), mConf) //选择合适的负载均衡策略
	// 将内容写入缓存，便于下次查找
	lbrItem := &LoadBalancerItem{
		LoadBalance: lb,
		ServiceName: sd.Info.ServiceName,
	}
	lbr.LoadBalanceSlice = append(lbr.LoadBalanceSlice, lbrItem)
	lbr.Locker.Lock()
	lbr.LoadBalanceMap[sd.Info.ServiceName] = lbrItem
	lbr.Locker.Unlock()
	// 返回负载均衡器
	return lb, nil

}

// transport连接池的处理
var TransporterHandler Transporter

type TranspoerItem struct {
	Trans       *http.Transport
	ServiceName string //把服务名封装进来
}
type Transporter struct {
	TransporterMap   map[string]TranspoerItem //服务多的时候使用map(map需要加锁)
	TransporterSlice []TranspoerItem          //服务少的时候用slice
	Locker           sync.RWMutex
}

func NewTransporter() *Transporter {
	return &Transporter{
		TransporterMap:   map[string]TranspoerItem{},
		TransporterSlice: []TranspoerItem{},
		Locker:           sync.RWMutex{},
	}
}

func init() {
	TransporterHandler = *NewTransporter()

}

func setDefaultIfZero(valuePtr *int, defaultValue int) {
	if *valuePtr == 0 {
		*valuePtr = defaultValue
	}
}

// 其逻辑是transport管理器 创建每一个负载均衡对象并返回
func (t *Transporter) GetTrans(sd *ServiceDetail) (*http.Transport, error) {
	//先去Slice里查找是否已经缓存了需要的trans
	for _, transItem := range t.TransporterSlice {
		if sd.Info.ServiceName == transItem.ServiceName {
			return transItem.Trans, nil
		}
	}
	// TODO 优化点5： 设置默认超时时间
	setDefaultIfZero(&sd.LoadBalance.UpstreamConnectTimeout, 30)
	setDefaultIfZero(&sd.LoadBalance.UpstreamMaxIdle, 100)
	setDefaultIfZero(&sd.LoadBalance.UpstreamIdleTimeout, 90)
	setDefaultIfZero(&sd.LoadBalance.UpstreamHeaderTimeout, 30)

	trans := &http.Transport{ //返回一个连接池
		DialContext: (&net.Dialer{
			Timeout:   time.Duration(sd.LoadBalance.UpstreamConnectTimeout) * time.Second, //这里传输的是Duration，乘以second防止超时
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          sd.LoadBalance.UpstreamMaxIdle,
		IdleConnTimeout:       time.Duration(sd.LoadBalance.UpstreamIdleTimeout) * time.Second,
		ResponseHeaderTimeout: time.Duration(sd.LoadBalance.UpstreamHeaderTimeout) * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
	}
	// 写入到slice，便于下次查找
	transItem := TranspoerItem{
		ServiceName: sd.Info.ServiceName,
		Trans:       trans,
	}
	t.TransporterSlice = append(t.TransporterSlice, transItem)
	t.Locker.Lock() //保证map的并发安全
	t.TransporterMap[sd.Info.ServiceName] = transItem
	t.Locker.Unlock()

	return trans, nil

}
