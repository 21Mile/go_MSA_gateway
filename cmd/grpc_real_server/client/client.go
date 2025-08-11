// Binary client is an example client.
package main

import (
	"context"
	"flag"
	"io"
	"log"
	"sync"
	"time"

	pb "base/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

var addr = flag.String("addr", "localhost:8221", "the address to connect to")

const (
	timestampFormat = time.StampNano // "Jan _2 15:04:05.000"
	streamingCount  = 10
	// 这里的Token不是租户的密钥，要通过api获取一个有过期时间的token，放在这里才可以
	AccessToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTQ3NTI0NDgsImlzcyI6ImxpbmRlbl90ZXN0Ml84MiJ9.xP1RG-FmLfnKBnVRMBj1t7P_WuIVpvHd918xxwB2NUI"
)

func unaryCallWithMetadata(c pb.EchoClient, message string) {
	log.Printf("--- unary ---\n")

	// Create metadata and context.
	md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
	md.Append("authorization", "Bearer "+AccessToken)

	ctx := metadata.NewOutgoingContext(context.Background(), md)
	r, err := c.UnaryEcho(ctx, &pb.EchoRequest{Message: message})
	if err != nil {
		log.Fatalf("failed to call UnaryEcho: %v", err)
	}
	log.Printf("response:%v\n", r.Message)
}

func serverStreamingWithMetadata(c pb.EchoClient, message string) {
	log.Printf("--- server streaming ---\n")
	// 1.构造元数据（HTTP Header）
	md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
	md.Append("authorization", "Bearer "+AccessToken) //设置一个header头
	// 2.创建带元数据的上下文:创建一个grpc的context
	ctx := metadata.NewOutgoingContext(context.Background(), md)
	// 3.​​发起流式调用:传入的结构体仍然是echoRequest
	stream, err := c.ServiceStreamingEcho(ctx, &pb.EchoRequest{Message: message})
	if err != nil {
		log.Fatalf("failed to call ServiceStreamingEcho: %v", err)
	}

	// Read all the responses.
	var rpcStatus error
	log.Printf("response:\n")
	// 4.​​循环接收流式响应
	for {
		r, err := stream.Recv()
		if err != nil {
			rpcStatus = err
			break
		}
		//打印拿到的消息
		log.Printf(" - %s\n", r.Message)
	}
	if rpcStatus != io.EOF {
		log.Fatalf("failed to finish server streaming: %v", rpcStatus)
	}
}

func clientStreamWithMetadata(c pb.EchoClient, message string) {
	log.Printf("--- client streaming ---\n")
	md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
	md.Append("authorization", "Bearer "+AccessToken)
	ctx := metadata.NewOutgoingContext(context.Background(), md)
	stream, err := c.ClientStreamingEcho(ctx)
	if err != nil {
		log.Fatalf("failed to call ClientStreamingEcho: %v\n", err)
	}

	// Send all requests to the server.
	for i := 0; i < streamingCount; i++ {
		if err := stream.Send(&pb.EchoRequest{Message: message}); err != nil {
			log.Fatalf("failed to send streaming: %v\n", err)
		}
	}

	// Read the response.
	r, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("failed to CloseAndRecv: %v\n", err)
	}
	log.Printf("response:%v\n", r.Message)
}

// @brief 双向数据流
func bidirectionalWithMetadata(c pb.EchoClient, message string) {
	log.Printf("--- bidirectional ---\n")
	md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
	md.Append("authorization", "Bearer "+AccessToken)
	ctx := metadata.NewOutgoingContext(context.Background(), md)
	stream, err := c.BidirectionalStreamingEcho(ctx) //设置上下文，得到stream
	if err != nil {
		log.Fatalf("failed to call BidirectionalStreamingEcho: %v\n", err)
	}

	go func() {
		//创建协程来发送
		// Send all requests to the server.
		for i := 0; i < streamingCount; i++ {
			if err := stream.Send(&pb.EchoRequest{Message: message}); err != nil {
				log.Fatalf("failed to send streaming: %v\n", err)
			}
		}
		stream.CloseSend()
	}()

	// Read all the responses.
	var rpcStatus error
	log.Printf("response:\n")
	for {
		//在当前线程进行接受（实现一边发送一边接受）
		r, err := stream.Recv()
		if err != nil {
			rpcStatus = err
			break
		}
		log.Printf(" - %s\n", r.Message)
	}
	if rpcStatus != io.EOF {
		log.Fatalf("failed to finish server streaming: %v", rpcStatus)
	}
}

const message = "this is examples/metadata (client send) "

func main() {
	flag.Parse()
	wg := sync.WaitGroup{}
	conNum := 1 //并发量
	for i := 0; i < conNum; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// conn, err := grpc.Dial(*addr, grpc.WithInsecure()) //替换已弃用的方法
			//所有调用都通过​​同一个HTTP/2连接​​（conn对象）传输，无需建立多个TCP连接。
			conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Fatalf("did not connect: %v", err)
			}
			defer conn.Close()
			//创建一个新的echo客户端
			c := pb.NewEchoClient(conn)

			//调用一元方法 :最简单的同步请求-响应模式
			//for i := 0; i < 100; i++ {
			unaryCallWithMetadata(c, message) //函数内部打印response
			time.Sleep(300 * time.Millisecond)
			//}
			//服务端流式
			serverStreamingWithMetadata(c, message)
			time.Sleep(300 * time.Millisecond)

			//客户端流式
			clientStreamWithMetadata(c, message)
			time.Sleep(300 * time.Millisecond)

			//双向流式
			bidirectionalWithMetadata(c, message)
		}()
	}
	wg.Wait() //等待所有的协程事件执行完毕
	time.Sleep(1 * time.Second)
}
