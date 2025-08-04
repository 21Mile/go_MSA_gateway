package main

import (
	"log"
	"net"
)

func main() {
	listen, err := net.ListenUDP("udp", &net.UDPAddr{ //step1
		IP:   net.IPv4(0, 0, 0, 0),
		Port: 9090,
	})
	if err != nil {
		log.Fatal(err)
	}
	for {
		var data [1024]byte
		n, addr, err := listen.ReadFromUDP(data[:]) // step2
		if err != nil {
			log.Fatal(err)
		}
		// log.Println("client addr :", addr.String())
		go func() {
			//addr、data、n、err 都是闭包捕获的外部变量，不是通过函数参数传入的
			log.Println("addr : %v , data: %v ,count :%v\n ", addr.String(), string(data[:n]), n)
			_, err = listen.WriteToUDP([]byte("received success!"), addr) //step3
			if err != nil {
				log.Fatal(err)
			}
		}()
	}
}
