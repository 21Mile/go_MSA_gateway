#!/bin/bash

# 默认设置为启动服务端
mode="server"

# 参数解析（支持 -s/--server 和 -c/--client）
for arg in "$@"; do
    case $arg in
        -c|--client)
            mode="client"
            shift
            ;;
        -s|--server)
            mode="server"
            shift
            ;;
        *)
            echo "未知参数: $arg"
            echo "用法: $0 [-c|--client] [-s|--server]"
            exit 1
            ;;
    esac
done

# 进入项目目录
cd ./grpc_real_server || { echo "错误：无法进入grpc_real_server目录"; exit 1; }

# 根据模式执行对应命令
if [ "$mode" == "server" ]; then
    echo "启动 gRPC 服务端..."
    go run server/server.go
elif [ "$mode" == "client" ]; then
    echo "启动 gRPC 客户端..."
    go run client/client.go
fi