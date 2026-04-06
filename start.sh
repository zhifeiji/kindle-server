#!/bin/bash

# 获取当前脚本所在目录
DIR="$( cd "$( dirname "$0" )" && pwd )"
cd "$DIR"

# 应用名称和执行文件路径
APP_NAME="kindle-server"
EXEC_FILE="./kindle-server-linux-amd64" # 默认使用 amd64 版本

# 如果环境变量中指定了 ARCH=arm64，则使用 arm64 版本
if [ "$ARCH" = "arm64" ]; then
    EXEC_FILE="./kindle-server-linux-arm64"
fi

# 检查执行文件是否存在
if [ ! -f "$EXEC_FILE" ]; then
    echo "Error: Executable file $EXEC_FILE not found."
    echo "Please build the project first using 'make build'."
    exit 1
fi

# 获取当前进程 PID (如果正在运行)
PID=$(pgrep -f "$EXEC_FILE")

start() {
    if [ -n "$PID" ]; then
        echo "$APP_NAME is already running (PID: $PID)."
    else
        echo "Starting $APP_NAME..."
        nohup "$EXEC_FILE" > /dev/null 2>&1 &
        sleep 1
        NEW_PID=$(pgrep -f "$EXEC_FILE")
        if [ -n "$NEW_PID" ]; then
            echo "$APP_NAME started successfully (PID: $NEW_PID)."
        else
            echo "Failed to start $APP_NAME."
        fi
    fi
}

stop() {
    if [ -n "$PID" ]; then
        echo "Stopping $APP_NAME (PID: $PID)..."
        kill "$PID"
        sleep 2
        # 检查是否真的停止了
        if pgrep -f "$EXEC_FILE" > /dev/null; then
            echo "Force killing $APP_NAME..."
            kill -9 "$PID"
        fi
        echo "$APP_NAME stopped."
    else
        echo "$APP_NAME is not running."
    fi
}

status() {
    if [ -n "$PID" ]; then
        echo "$APP_NAME is running (PID: $PID)."
    else
        echo "$APP_NAME is not running."
    fi
}

case "$1" in
    start)
        start
        ;;
    stop)
        stop
        ;;
    restart)
        stop
        sleep 1
        start
        ;;
    status)
        status
        ;;
    *)
        echo "Usage: $0 {start|stop|restart|status}"
        exit 1
        ;;
esac
