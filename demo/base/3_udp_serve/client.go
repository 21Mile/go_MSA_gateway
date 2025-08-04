package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
)

func main() {
	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{ //step1
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 9090,
	})
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		_, err = conn.Write([]byte("hello server! " + strconv.Itoa(i))) //step2
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("write to addr :%v\n", conn.RemoteAddr().String())
		//接收数据 (由于udp的不可靠特性，即使发送了一个数据，也未必能够接收到一个数据 )
		result := make([]byte, 1024)
		n, remoteAddr, err := conn.ReadFromUDP(result) //step3
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("receive from addr :%v, data : %v\n", remoteAddr.String(), string(result[:n]))
	}
}
