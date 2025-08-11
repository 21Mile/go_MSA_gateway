// Binary server is an example server.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	pb "base/proto" //定义了服务接口和消息结构

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

var port = flag.Int("port", 50055, "the port to serve on")

const (
	streamingCount = 10
)

// server需要实现EchoServer的接口
type server struct {
	pb.UnimplementedEchoServer
}

func (s *server) ServiceStreamingEcho(in *pb.EchoRequest, stream pb.Echo_ServiceStreamingEchoServer) error {
	log.Printf("--- ServerStreamingEcho ---\n")
	log.Printf("request received: %v\n", in)

	// Read requests and send responses.
	for i := 0; i < streamingCount; i++ {
		log.Printf("echo message %v\n", in.Message)
		err := stream.Send(&pb.EchoResponse{Message: in.Message})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *server) ClientStreamingEcho(stream pb.Echo_ClientStreamingEchoServer) error {
	log.Printf("--- ClientStreamingEcho ---\n")
	// Read requests and send responses.
	var message string
	for {
		in, err := stream.Recv() //流式接受
		if err == io.EOF {
			//持续接收客户端的消息
			log.Printf("echo last received message\n")
			return stream.SendAndClose(&pb.EchoResponse{Message: message})
		}
		message = in.Message
		// 保存当前接收到的消息
		log.Printf("request received: %v, building echo\n", in)
		if err != nil {
			return err
		}
	}
}

// 双向流式
func (s *server) BidirectionalStreamingEcho(stream pb.Echo_BidirectionalStreamingEchoServer) error {
	log.Printf("--- BidirectionalStreamingEcho ---\n")
	// Read requests and send responses.
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		log.Printf("request received %v, sending echo\n", in)
		if err := stream.Send(&pb.EchoResponse{Message: in.Message}); err != nil {
			return err
		}
	}
}

func (s *server) UnaryEcho(ctx context.Context, in *pb.EchoRequest) (*pb.EchoResponse, error) {
	log.Printf("--- UnaryEcho ---\n")
	// --- 测试header头 ---
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		log.Println("miss metadata from context")
	}
	//这一步需要先在dashboard中添加对应的header值
	testHeaderValue := md.Get("my_test_header_key")
	if len(testHeaderValue) > 0 {
		log.Println(testHeaderValue)
	}
	// --- 测试结束 ---
	fmt.Println("md", md)
	log.Printf("request received: %v, sending echo\n", in)
	return &pb.EchoResponse{Message: in.Message}, nil
}

func main() {
	//使用 flag 解析命令行参数，默认监听端口为 50055。
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port)) //创建 TCP 监听器 lis。
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Printf("grpc server listening at %v\n", lis.Addr())
	s := grpc.NewServer(
		grpc.NumStreamWorkers(32),         // 工作线程数 (默认1)
		grpc.MaxConcurrentStreams(100000), // 最大并发流 (默认100)
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: 5 * time.Minute,
			Timeout:           10 * time.Second,
		}),
	) //创建 gRPC 服务器实例。
	// 一个 gRPC 服务器可以注册多个服务
	pb.RegisterEchoServer(s, &server{}) //注册 Echo 服务到 gRPC 服务器。
	s.Serve(lis)
}
