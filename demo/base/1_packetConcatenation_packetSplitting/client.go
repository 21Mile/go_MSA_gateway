package main

import (
	"fmt"
	"math/rand"
	"net"
	"strings"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func randomString(n int) string {
	sb := strings.Builder{}
	sb.Grow(n)
	for i := 0; i < n; i++ {
		sb.WriteByte(charset[rand.Intn(len(charset))])
	}
	return sb.String()
}

func main() {
	// 连接服务器
	conn, err := net.Dial("tcp", "localhost:7230")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()
	fmt.Println("Connected to server")

	// 发送两条消息，模拟粘包和拆包
	msg1 := randomString(2000)
	msg2 := randomString(2000)

	// 第一条消息
	_, err = conn.Write([]byte(msg1))
	if err != nil {
		fmt.Println("Error sending message 1:", err)
		return
	}
	fmt.Println("Sent:", msg1)

	// 可选：模拟发送间隔，观察不同情况
	// time.Sleep(100 * time.Millisecond) //如果有延迟，则不会粘包；没有延迟则有可能

	// 第二条消息
	_, err = conn.Write([]byte(msg2))
	if err != nil {
		fmt.Println("Error sending message 2:", err)
		return
	}
	fmt.Println("Sent:", msg2)
}
