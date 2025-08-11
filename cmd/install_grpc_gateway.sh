
#!/bin/bash

export GO111MODULE=on
export GOPROXY=https://goproxy.cn

LOG_FILE="install_grpc.log"

echo "开始安装工具: $(date)" >> "$LOG_FILE"

echo "1. 安装 protoc-gen-grpc-gateway" >> "$LOG_FILE"
go get -tool github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway >> "$LOG_FILE" 2>&1

echo "2. 安装 protoc-gen-openapiv2" >> "$LOG_FILE"
go get -tool github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2 >> "$LOG_FILE" 2>&1

echo "3. 安装 protoc-gen-go" >> "$LOG_FILE"
go get -tool google.golang.org/protobuf/cmd/protoc-gen-go >> "$LOG_FILE" 2>&1

echo "4. 安装 protoc-gen-go-grpc" >> "$LOG_FILE"
go get -tool google.golang.org/grpc/cmd/protoc-gen-go-grpc >> "$LOG_FILE" 2>&1

echo "安装完成: $(date)" >> "$LOG_FILE"


# 后台运行命令：nohup bash install_grpc_gateway.sh > install_grpc.nohup 2>&1 &