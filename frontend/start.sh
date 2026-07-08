#!/bin/bash
# ==========================================
# 启动 aiKill 前端开发服务器
# 双击或在终端执行: ./start.sh
# ==========================================

set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

echo "============================================"
echo "  aiKill · 前端开发服务器"
echo "============================================"

# 检查 Node.js
if ! command -v node &>/dev/null; then
    echo "[错误] 未找到 Node.js，请先安装: https://nodejs.org/"
    read -p "按回车键退出..."
    exit 1
fi

# 检查依赖是否已安装
if [ ! -d "node_modules" ]; then
    echo "[*] 首次运行，正在安装依赖..."
    npm install
fi

echo "[*] 启动 Vite 开发服务器..."
npx vite
