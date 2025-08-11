#!/bin/bash

export GOMODULE=on
export GOPROXY="https://goproxy.io"

# 检查日志目录是否存在，不存在则创建
[ ! -d logs ] && mkdir logs

# 构建项目
go build -o bin/go_gateway

# 安全地终止现有进程
PIDS=$(ps aux | grep '[g]o_gateway' | awk '{print $2}')
if [ -n "$PIDS" ]; then
    kill $PIDS
    echo "已终止现有进程: $PIDS"
    sleep 1 # 等待进程完全退出
else
    echo "没有找到运行中的 go_gateway 进程"
fi

# 启动 dashboard 端点
nohup ./bin/go_gateway -configPath=./conf/prod/ -endpoint=dashboard >> logs/dashboard.log 2>&1 &
echo '启动 dashboard: nohup ./bin/go_gateway -config=./conf/prod/ -endpoint=dashboard >> logs/dashboard.log 2>&1 &'

# 启动 server 端点
nohup ./bin/go_gateway -configPath=./conf/prod/ -endpoint=server >> logs/server.log 2>&1 &
echo '启动 server: nohup ./bin/go_gateway -config=./conf/prod/ -endpoint=server >> logs/server.log 2>&1 &'

# 显示启动状态
echo "服务已启动:"
ps aux | grep '[g]o_gateway'