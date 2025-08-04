package main

import (
	"fmt"
	"net"
)

const BYTE_LENGTH = 20 // 与客户端发送的每次读取长度一致

func main() {
	// 监听 8888 端口
	listener, err := net.Listen("tcp", ":7230")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Server is running on port 8888...")

	for {
		// 接收客户端连接
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// 处理客户端连接
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Client connected:", conn.RemoteAddr())

	buffer := make([]byte, BYTE_LENGTH)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Connection closed:", err)
			return
		}

		// 打印接收到的内容（可能包含多个消息或部分消息）
		fmt.Printf("Received: %q\n", buffer[:n])
	}
}
