package main

import (
	"fmt"
	"time"

	"github.com/samuel/go-zookeeper/zk"
)

func main() {
	// 连接Zookeeper
	conn, _, err := zk.Connect([]string{"localhost:2181"}, 5*time.Second)
	if err != nil {
		// 错误处理
		fmt.Println("连接错误:", err)
		return
	}
	defer conn.Close()

	// 增
	path, err := conn.Create(
		"/test_tree",
		[]byte("tree_content"),
		int32(0),
		zk.WorldACL(zk.PermAll),
	)
	if err != nil {
		// 错误处理
		fmt.Println("创建节点错误:", err)
		return
	}
	fmt.Println("创建节点路径:", path)

	// 查
	nodeValue, dStat, err := conn.Get("/test_tree")
	if err != nil {
		// 错误处理
		fmt.Println("获取节点错误:", err)
		return
	}
	fmt.Println("nodeValue:", string(nodeValue))

	// 改
	dStat, err = conn.Set(
		"/test_tree",
		[]byte("new_content"),
		dStat.Version,
	)
	if err != nil {
		// 错误处理
		fmt.Println("更新节点错误:", err)
		return
	}

	// 删除前重新获取stat（避免版本冲突）
	_, dStat, err = conn.Get("/test_tree")
	if err != nil {
		fmt.Println("获取节点错误:", err)
		return
	}

	err = conn.Delete("/test_tree", dStat.Version)
	if err != nil {
		// 错误处理
		fmt.Println("删除节点错误:", err)
		return
	}

	// 验证存在
	hasNode, _, err := conn.Exists("/test_tree")
	if err != nil {
		// 错误处理
		fmt.Println("检查节点存在错误:", err)
		return
	}
	fmt.Println("node Exist:", hasNode)
}
