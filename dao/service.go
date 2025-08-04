package dao

import (
	"log"
	"net/http/httptest"
	"github.com/21Mile/go_MSA_gateway/dto"
	"github.com/21Mile/go_MSA_gateway/public"
	"strings"
	"sync"

	"github.com/e421083458/golang_common/lib"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

type ServiceDetail struct {
	Info          *ServiceInfo   `json:"info" description:"服务基本信息"`
	HttpRule      *HttpRule      `json:"http_rule" description:"http rule"`
	TcpRule       *TcpRule       `json:"tcp_rule" description:"tcp rule"`
	GrpcRule      *GrpcRule      `json:"grpc_rule" description:"grpc rule"`
	LoadBalance   *LoadBalance   `json:"load_balance" description:"负载均衡策略"`
	AccessControl *AccessControl `json:"access_control" description:"控制"`
}

// @brief http代理服务器类型
var ServiceManagerHandler *ServiceManager

func init() {
	ServiceManagerHandler = NewServiceManager() //加载dao层的时候，自动初始化
}

type ServiceManager struct {
	ServiceMap   map[string]*ServiceDetail
	ServiceSlice []*ServiceDetail
	Locker       sync.RWMutex
	init         sync.Once //单例模式，只初始化一次
	err          error     //错误信息
}

func NewServiceManager() *ServiceManager {
	return &ServiceManager{
		ServiceMap:   map[string]*ServiceDetail{}, //字面常量初始化，等价于make空的map
		ServiceSlice: []*ServiceDetail{},
		Locker:       sync.RWMutex{},
		init:         sync.Once{},
	}
}

func (sm *ServiceManager) HTTPAccessMode(ctx *gin.Context) (*ServiceDetail, error) {
	//1.前缀匹配 /abc ==> serviceSlice.rule
	// 2. 域名匹配 www.test.com ==> serviceSlice.rule
	host := ctx.Request.Host
	// host = host[0:strings.Index(host, ":")] //拿出端口前的前缀
	if colonIndex := strings.Index(host, ":"); colonIndex != -1 {
		host = host[:colonIndex]
	}
	log.Println("host:", host)
	path := ctx.Request.URL.Path
	if path == "/favicon.ico" {
		return nil, errors.New("/favicon.ico不是代理服务,自动忽略")
	}

	// 查找host对应的HTTP服务，使用Slice确保线程安全
	for _, serviceItem := range sm.ServiceSlice {
		if serviceItem.Info.LoadType != public.LoadTypeHTTP {
			continue
		}
		//若是域名的匹配方式
		if serviceItem.HttpRule.RuleType == public.HTTPRuleTypeDomain {
			if serviceItem.HttpRule.Rule == host {
				return serviceItem, nil
			}
		}
		// 若是前缀匹配方式
		if serviceItem.HttpRule.RuleType == public.HTTPRuleTypePrefixURL {
			if strings.HasPrefix(path, serviceItem.HttpRule.Rule) {
				//eg: 代理规则/test/file，那么客户端访问/test/file/bbc就会定位到下游服务器
				return serviceItem, nil
			}

		}
	}
	return nil, errors.New("not matched http service")
}

func (sm *ServiceManager) GetTcpServiceList() []*ServiceDetail {
	list := []*ServiceDetail{}
	for _, serviceItem := range sm.ServiceSlice {
		tempItem := serviceItem
		//如果是TCP代理
		if tempItem.Info.LoadType == public.LoadTypeTCP {
			list = append(list, tempItem)
		}
	}
	return list
}

func (sm *ServiceManager) GetGrpcServiceList() []*ServiceDetail {
	list := []*ServiceDetail{}
	for _, serviceItem := range sm.ServiceSlice {
		tempItem := serviceItem
		//如果是TCP代理
		if tempItem.Info.LoadType == public.LoadTypeGRPC {
			list = append(list, tempItem)
		}
	}
	return list
}

// @brief 只执行一次加载
func (sm *ServiceManager) LoadOnce() error {

	sm.init.Do(
		func() {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			tx, err := lib.GetGormPool("default")
			if err != nil { //拉取数据库连接池
				sm.err = err
				return
			}
			params := &dto.ServiceListInput{PageNo: 1, PageSize: 99999}
			//基于ServiceDetail的api，拉取服务信息
			serviceInfo := &ServiceInfo{}
			list, _, err := serviceInfo.PageList(ctx, tx, params)
			sm.Locker.Lock() //map不是线程安全的，必须加锁
			for _, listItem := range list {
				tmpItem := listItem //局部作用域，更安全
				serviceDetail, err := tmpItem.ServiceDetail(ctx, tx, &tmpItem)
				if err != nil {
					sm.err = err
					return
				}

				sm.ServiceMap[listItem.ServiceName] = serviceDetail
				sm.ServiceSlice = append(sm.ServiceSlice, serviceDetail) //添加到切片里
			}
			sm.Locker.Unlock()
		},
	)
	return sm.err
}
