package middleware

import (
	"log"
	"sync"
	"time"

	"github.com/21Mile/go_MSA_gateway/dao"
	"github.com/21Mile/go_MSA_gateway/public"
	"github.com/afex/hystrix-go/hystrix"
	"github.com/gin-gonic/gin"
)

// 初始化熔断器配置
func ConfCricuitBreaker(enable bool) {
	if !enable {
		return
	}

	// 配置默认的熔断器参数
	hystrix.ConfigureCommand("default", hystrix.CommandConfig{
		Timeout:                1000,   // 超时时间 1秒
		MaxConcurrentRequests:  100000, // 最大并发请求数
		RequestVolumeThreshold: 100,    // 熔断器是否打开的最小请求数
		SleepWindow:            5000,   // 熔断器打开到半开状态的等待时间 5秒
		ErrorPercentThreshold:  50,     // 错误率阈值 50%
	})

}

// 熔断器统计函数
func recordCircuitBreakerStat(c *gin.Context, code ResponseCode, isError bool) {
	// 获取服务信息
	serviceInterface, ok := c.Get("service")
	if !ok {
		// 没有服务信息，使用默认标识
		recordCircuitStat("unknown_service", false, time.Duration(0))
		return
	}

	serviceDetail, ok := serviceInterface.(*dao.ServiceDetail)
	if !ok {
		recordCircuitStat("unknown_service", false, time.Duration(0))
		return
	}

	serviceName := serviceDetail.Info.ServiceName

	// 计算请求耗时
	var duration time.Duration
	if startTime, exists := c.Get("request_start_time"); exists {
		startTimeParsed, err := time.Parse(public.TimeLayout, startTime.(string))
		if err != nil {
			duration = 0
		}
		duration = time.Since(startTimeParsed)
	}
	// 记录统计
	recordCircuitStat(serviceName, isError, duration)

}

// 独立的统计函数
func recordCircuitStat(serviceName string, isFailure bool, duration time.Duration) {
	// 这里调用你的熔断器管理器
	// 例如：
	if isFailure {
		circuitBreakerManager.RecordFailure(serviceName, duration)
	} else {
		circuitBreakerManager.RecordSuccess(serviceName, duration)
	}

	// 可以添加日志记录
	log.Printf("Circuit breaker stat - Service: %s, Failure: %v, Duration: %v", serviceName, isFailure, duration)
}

// ---------------------- 熔断器管理器 ----------------------
// CircuitBreakerManager 熔断器管理器
type CircuitBreakerManager struct {
	mu       sync.RWMutex
	breakers map[string]*CircuitBreaker
}

// CircuitBreaker 单个服务的熔断器
type CircuitBreaker struct {
	serviceName string
	// 可以使用hystrix，或者自实现简单的熔断逻辑
}

// 全局熔断器管理器实例 : 单例
var circuitBreakerManager *CircuitBreakerManager

// 初始化函数
func CircuitBreakerManagerInit() {
	// 初始化全局熔断器管理器
	circuitBreakerManager = &CircuitBreakerManager{
		breakers: make(map[string]*CircuitBreaker),
		mu:       sync.RWMutex{},
	}

	// 配置hystrix默认参数
	hystrix.ConfigureCommand("default", hystrix.CommandConfig{
		Timeout:                public.Timeout,                // 超时时间 1秒
		MaxConcurrentRequests:  public.MaxConcurrentRequests,  // 最大并发请求数
		RequestVolumeThreshold: public.RequestVolumeThreshold, // 熔断器是否打开的最小请求数
		SleepWindow:            public.SleepWindow,            // 熔断器打开到半开状态的等待时间 5秒
		ErrorPercentThreshold:  public.ErrorPercentThreshold,  // 错误率阈值 50%
	})
}

// GetCircuitBreakerManager 获取熔断器管理器实例
func GetCircuitBreakerManager() *CircuitBreakerManager {
	return circuitBreakerManager
}

// RecordSuccess 记录成功请求
func (cbm *CircuitBreakerManager) RecordSuccess(serviceName string, duration time.Duration) {
	cbm.mu.Lock()
	defer cbm.mu.Unlock()

	// 确保服务的熔断器存在
	if _, exists := cbm.breakers[serviceName]; !exists {
		cbm.breakers[serviceName] = &CircuitBreaker{
			serviceName: serviceName,
		}
	}

	// 使用hystrix记录成功
	hystrix.Go(serviceName, func() error {
		// 这里不需要实际执行什么，只是让hystrix统计成功
		return nil
	}, nil)

	log.Printf("Circuit breaker - Service: %s, Success, Duration: %v", serviceName, duration)
}

// RecordFailure 记录失败请求
func (cbm *CircuitBreakerManager) RecordFailure(serviceName string, duration time.Duration) {
	cbm.mu.Lock()
	defer cbm.mu.Unlock()

	// 确保服务的熔断器存在
	if _, exists := cbm.breakers[serviceName]; !exists {
		cbm.breakers[serviceName] = &CircuitBreaker{
			serviceName: serviceName,
		}
	}

	// 使用hystrix记录失败
	hystrix.Go(serviceName, func() error {
		// 模拟失败，让hystrix统计失败
		return &ServiceError{Code: 500, Message: "backend service error"}
	}, func(err error) error {
		// 降级处理（如果需要）
		return err
	})

	log.Printf("Circuit breaker - Service: %s, Failure, Duration: %v", serviceName, duration)
}

// IsOpen 检查服务熔断器是否打开
func (cbm *CircuitBreakerManager) IsOpen(serviceName string) bool {
	_, _, err := hystrix.GetCircuit(serviceName)
	if err != nil {
		return false
	}

	// 检查熔断器状态
	circuit, _, _ := hystrix.GetCircuit(serviceName)
	return circuit.IsOpen()
}

// ServiceError 自定义服务错误
type ServiceError struct {
	Code    int
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
