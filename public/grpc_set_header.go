package public

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// 包装器用于传递修改后的上下文
type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

func GrpcSetHeader(ss grpc.ServerStream, pair map[string]string) (*wrappedStream, error) {
	// 创建新的metadata并设置值
	newMD := metadata.New(pair)
	md, ok := metadata.FromIncomingContext(ss.Context()) //先拿到metadata
	if !ok {
		return nil, errors.New("获取metadata失败")
	}
	// 合并原始metadata和新metadata
	newMD = metadata.Join(md, newMD)

	// 创建新的上下文
	newCtx := metadata.NewIncomingContext(ss.Context(), newMD)

	// 包装ServerStream以传递新上下文
	ssOut := &wrappedStream{
		ServerStream: ss,
		ctx:          newCtx,
	}
	return ssOut, nil
}

// 从元数据中删除指定键
func GrpcDelHeader(ss grpc.ServerStream, key string) (*wrappedStream, error) {
	// 获取当前上下文中的元数据
	md, ok := metadata.FromIncomingContext(ss.Context())
	if !ok {
		return nil, errors.New("failed to extract metadata from context")
	}

	// 克隆元数据避免修改原始数据
	newMD := md.Copy()

	// 规范化键格式（metadata使用小写存储）
	normalizedKey := strings.ToLower(key)

	// 执行删除操作
	delete(newMD, normalizedKey)

	// 创建新的上下文和包装流
	newCtx := metadata.NewIncomingContext(ss.Context(), newMD)
	return &wrappedStream{
		ServerStream: ss,
		ctx:          newCtx,
	}, nil
}
