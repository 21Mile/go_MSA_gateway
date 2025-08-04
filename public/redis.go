package public

import (
	"github.com/e421083458/golang_common/lib"
	"github.com/gomodule/redigo/redis"
)

// 批量设置多个key-value
// RedisConfPipline(
//
//	func(c redis.Conn) {
//	    c.Send("SET", "key1", "value1") // 发送到缓冲区，不执行
//	},
//	func(c redis.Conn) {
//	    c.Send("SET", "key2", "value2") // 发送到缓冲区，不执行
//	},
//	func(c redis.Conn) {
//	    c.Send("SET", "key3", "value3") // 发送到缓冲区，不执行
//	},
//	//最后调用flush，批量执行
//
// )
func RedisConfPipline(pip ...func(c redis.Conn)) error {
	// 获取Redis连接
	c, err := lib.RedisConnFactory("default")
	if err != nil {
		return err
	}
	defer c.Close() //// 函数结束时关闭连接
	for _, f := range pip {
		f(c) // 这些函数会向连接发送命令，但不会立即执行
	}
	// 执行管道中的所有命令
	c.Flush()
	return nil
}

// @brief 单个执行
func RedisConfDo(commandName string, args ...interface{}) (interface{}, error) {
	// 获取Redis连接
	c, err := lib.RedisConnFactory("default")
	if err != nil {
		return nil, err
	}
	defer c.Close()                   // 函数结束时关闭连接
	return c.Do(commandName, args...) // 直接执行命令并返回结果
}
