package main

import (
	"log"
	"net"
	"proj/unpack"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9090")
	if err != nil {
		log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
		log.Fatal(err)                               //输出日志信息后，立即终止程序（调用 os.Exit(1)）。
	}
	//net.Conn接口转换为io.Writer接口
	unpack.Encode(conn, "hello world 0 !!!") //组建完整的消息并发送

}
