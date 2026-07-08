#!/bin/bash
# aiKill 后端启动脚本
# GOPROXY 使用国内代理，避免 proxy.golang.org 被墙导致下载超时
cd "$(dirname "$0")"
GOPROXY=https://goproxy.cn,direct go run main.go
