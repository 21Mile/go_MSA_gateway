package main

import (
	pb "base/proto"
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	// addr            = "127.0.0.1:50055"
	addr            = "127.0.0.1:8221"
	timestampFormat = time.StampNano // "Jan _2 15:04:05.000"
	streamingCount  = 10
	// 这里的Token不是租户的密钥，要通过api获取一个有过期时间的token，放在这里才可以
	AccessToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NTQ3NDkwOTYsImlzcyI6ImxpbmRlbl90ZXN0Ml84MiJ9.mzCkU0Jl46rCGpi60nGaTdj1BBMe9PGLIP25iOqIXvg"
)

func main() {

	processTime := int64(20) //压测时间
	ctx, _ := context.WithTimeout(context.Background(), time.Duration(processTime)*time.Second)
	wg := sync.WaitGroup{}
	var totalCount int64
	var successCount int64
	var failCount int64
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(ctx context.Context) {
			defer wg.Done()
			conn, err := grpc.Dial(addr, grpc.WithInsecure())
			if err != nil {
				log.Fatalf("did not connect: %v", err)
			}
			defer conn.Close()
			c := pb.NewEchoClient(conn)
			for {
				select {
				case <-ctx.Done():
					fmt.Println("ctx Done")
					return
				default:
				}
				atomic.AddInt64(&totalCount, 1)
				if err := unaryCallWithMetadata(c, "this is examples/metadata"); err != nil {
					atomic.AddInt64(&failCount, 1)
				} else {
					atomic.AddInt64(&successCount, 1)
				}
			}
		}(ctx)
	}
	wg.Wait()
	fmt.Printf("\nbenchmark result: qps:%v,success:%v,fail:%v\n", totalCount/processTime, successCount, failCount)
}

func unaryCallWithMetadata(c pb.EchoClient, message string) error {
	log.Printf("--- unary ---\n")

	// Create metadata and context.
	md := metadata.Pairs("timestamp", time.Now().Format(timestampFormat))
	md.Append("authorization", "Bearer "+AccessToken)

	ctx := metadata.NewOutgoingContext(context.Background(), md)
	r, err := c.UnaryEcho(ctx, &pb.EchoRequest{Message: message})
	if err != nil {
		log.Fatalf("failed to call UnaryEcho: %v", err)
		return err
	}
	log.Printf("response:%v\n", r.Message)
	return nil
}
