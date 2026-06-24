#!/bin/bash
# 内存取证工具启动脚本 (Linux/macOS)
# 用法: ./start.sh [start|stop|restart]
set -e

# Detect script directory (works with symlinks too)
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACK_DIR="$SCRIPT_DIR/web-back"
FRONT_DIR="$SCRIPT_DIR/web-front"

# Go binary path - check common locations
GO_BIN=""
for d in /tmp/go/bin /usr/local/go/bin ~/go/bin /usr/lib/go/bin; do
    if [ -x "$d/go" ]; then GO_BIN="$d"; break; fi
done

case "${1:-start}" in
  start)
    echo "=== 启动内存取证工具 ==="
    echo "  目录: $SCRIPT_DIR"

    # Stop existing processes
    pkill -f "nettools.*:8080" 2>/dev/null || true
    pkill -f "vite.*5173" 2>/dev/null || true
    sleep 1

    # Backend
    cd "$BACK_DIR"
    mkdir -p uploads output tmp

    # Prefer native binary: .exe on Windows (MSYS/Cygwin), plain on Linux/macOS
    BACK_BIN="./server"
    case "$(uname -s)" in
        CYGWIN*|MINGW*|MSYS*) BACK_BIN="./server.exe" ;;
        *)                    BACK_BIN="./server" ;;
    esac
    # Fallback if preferred binary missing
    if [ ! -f "$BACK_BIN" ]; then
        if [ -f "./server.exe" ]; then BACK_BIN="./server.exe"
        elif [ -f "./server" ]; then BACK_BIN="./server"
        fi
    fi

    if [ ! -f "$BACK_BIN" ]; then
        echo "ERROR: Backend binary not found at $BACK_DIR/server (or server.exe)"
        echo "Build it with: cd web-back && go build -o server ."
        exit 1
    fi

    if [ -n "$GO_BIN" ]; then
        export PATH="$GO_BIN:$PATH"
    fi
    nohup "$BACK_BIN" > /tmp/nettools-be.log 2>&1 &
    echo "  后端: PID=$! -> http://localhost:8080"

    # Frontend
    cd "$FRONT_DIR"
    if [ -f "node_modules/.bin/vite" ]; then
        nohup node node_modules/vite/bin/vite.js --host 0.0.0.0 > /tmp/nettools-fe.log 2>&1 &
        echo "  前端: PID=$! -> http://localhost:5173"
    elif [ -d "dist" ]; then
        echo "  前端: 使用预构建的 dist (由后端直接服务)"
    else
        echo "  前端: 跳过 (未找到 node_modules 或 dist)"
    fi

    sleep 2
    echo ""
    echo "=== 状态检查 ==="
    if command -v curl &>/dev/null; then
        curl -s http://localhost:8080/api/settings | head -c 50 && echo " <- 后端OK" || echo "<- 后端失败!"
    else
        echo "  (curl 未安装，无法检查)"
    fi
    echo ""
    echo "配置 vol2/vol3 路径: 打开浏览器 -> 左侧 '配置' 面板"
    echo "  Linux 常见: vol2_path=vol2, vol3_path=vol, py2_path=python2, py3_path=python3"
    echo "  Windows 常见: vol2_path=vol.exe, vol3_path=vol.exe, py2_path=python.exe, py3_path=python.exe"
    ;;

  stop)
    pkill -f "nettools.*:8080" 2>/dev/null || true
    pkill -f "vite.*5173" 2>/dev/null || true
    echo "服务已停止"
    ;;

  restart)
    "$0" stop
    sleep 1
    "$0" start
    ;;

  *)
    echo "用法: $0 [start|stop|restart]"
    ;;
esac
