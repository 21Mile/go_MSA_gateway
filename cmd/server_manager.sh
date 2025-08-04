#!/bin/bash

# --- 配置 ---
DEFAULT_SERVER_SCRIPT="real_server_register.go" # 你的默认服务器启动文件
DYNAMIC_SERVER_SCRIPT="single_server.go"       # 新创建的单服务器文件
PID_DIR="./manager/tmp"                                 # 存放PID文件的目录
ZK_PATH="./manager/real_server"                         # Zookeeper路径 (如果需要在stop时清理，可以使用)

# --- 函数 ---

start_default() {
    if pgrep -f "$DEFAULT_SERVER_SCRIPT" > /dev/null; then
        echo "Default servers (via $DEFAULT_SERVER_SCRIPT) seem to be already running."
        return 1
    fi
    echo "Starting default servers..."
    cd ./real_server || { echo "Error: Cannot cd to ./real_server"; exit 1; }
    nohup go run "$DEFAULT_SERVER_SCRIPT" > /tmp/default_server.log 2>&1 &
    cd - > /dev/null || exit
    # 给一点时间让服务器启动并注册
    sleep 3
    echo "Default servers started (check /tmp/default_server.log for details)."
}

stop_default() {
    echo "Stopping default servers (if running)..."
    # 尝试优雅地杀死进程
    pkill -f "$DEFAULT_SERVER_SCRIPT"
    # 等待一会儿让进程结束
    sleep 2
    # 强制杀死（如果还有残留）
    pkill -9 -f "$DEFAULT_SERVER_SCRIPT" 2>/dev/null
    echo "Default servers stopped (if they were running)."
}

start_server() {
    local port=$1
    if [[ -z "$port" || ! "$port" =~ ^[0-9]+$ ]]; then
        echo "Error: Please provide a valid port number."
        exit 1
    fi

    local pid_file="$PID_DIR/server_$port.pid"
    if [[ -f "$pid_file" ]]; then
        echo "Error: PID file $pid_file exists. Server on port $port might already be running or crashed previously."
        exit 1
    fi

    echo "Starting server on port $port..."
    # 使用 nohup 在后台启动，并重定向输出
    nohup go run "$DYNAMIC_SERVER_SCRIPT" -addr ":$port" > "/tmp/server_$port.log" 2>&1 &
    local server_pid=$!

    # 简单等待并检查进程是否存活
    sleep 1
    if kill -0 $server_pid 2>/dev/null; then
        echo $server_pid > "$pid_file"
        echo "Server started on port $port (PID: $server_pid, Log: /tmp/server_$port.log, PID file: $pid_file)."
    else
        echo "Error: Failed to start server on port $port. Check /tmp/server_$port.log for details."
        rm -f "$pid_file" # 清理可能创建的空PID文件
        exit 1
    fi
}

stop_server() {
    local port=$1
    if [[ -z "$port" || ! "$port" =~ ^[0-9]+$ ]]; then
        echo "Error: Please provide a valid port number."
        exit 1
    fi

    local pid_file="$PID_DIR/server_$port.pid"
    if [[ ! -f "$pid_file" ]]; then
        echo "Error: PID file $pid_file does not exist. Server on port $port may not be running."
        exit 1
    fi

    local pid=$(cat "$pid_file")
    if kill -0 $pid 2>/dev/null; then
        echo "Stopping server on port $port (PID: $pid)..."
        kill -TERM $pid # 发送 SIGTERM
        # 等待进程结束
        local count=0
        while kill -0 $pid 2>/dev/null && [[ $count -lt 10 ]]; do
            sleep 1
            ((count++))
        done

        if kill -0 $pid 2>/dev/null; then
            echo "Server did not stop gracefully, forcing kill..."
            kill -9 $pid
        fi
    else
        echo "Warning: Process with PID $pid (from $pid_file) is not running. Cleaning up stale PID file."
    fi

    # 无论进程是否存在，都删除PID文件
    rm -f "$pid_file"
    echo "Server on port $port stopped (if it was running)."
}

list_servers() {
    echo "Checking running servers..."
    echo "Default servers (via $DEFAULT_SERVER_SCRIPT):"
    pgrep -fl "$DEFAULT_SERVER_SCRIPT" || echo "  Not found running."

    echo "Dynamic servers (via PID files in $PID_DIR):"
    ls "$PID_DIR"/server_*.pid 2>/dev/null | while read -r file; do
        local p=$(basename "$file" .pid)
        local port=${p#server_}
        local pid=$(cat "$file")
        if kill -0 "$pid" 2>/dev/null; then
            echo "  Port $port: Running (PID $pid)"
        else
            echo "  Port $port: Stopped (Stale PID file $file)"
        fi
    done || echo "  No dynamic servers found."
}

# --- 主逻辑 ---

case "${1:-}" in
    start_default)
        start_default
        ;;
    stop_default)
        stop_default
        ;;
    start)
        start_server "$2"
        ;;
    stop)
        stop_server "$2"
        ;;
    list)
        list_servers
        ;;
    *)
        echo "Usage: $0 {start_default|stop_default|start <port>|stop <port>|list}"
        echo "  start_default: Start the default set of servers (ports 2003-2006)."
        echo "  stop_default:  Stop the default set of servers."
        echo "  start <port>:  Start a new server on the specified port."
        echo "  stop <port>:   Stop the server running on the specified port."
        echo "  list:          List all managed servers (default and dynamic)."
        exit 1
        ;;
esac