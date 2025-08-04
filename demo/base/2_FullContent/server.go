package main

import (
	"fmt"
	"log"
	"net"
	"proj/unpack"
)

func process(conn net.Conn) {
	defer conn.Close()
	for {
		bt, err := unpack.Decode(conn)
		if err != nil {
			log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
			log.Fatal(err)
			break
		}
		str := string(bt)
		fmt.Printf("receive from connect failed, err :=%v\n", str)

	}
}

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9090")
	if err != nil {
		log.Fatal(err)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.SetFlags(log.LstdFlags | log.Lshortfile) // 显示时间 + 文件名:行号
			log.Fatal(err)
		}
		go process(conn)
	}
}
