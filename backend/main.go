package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"aiKill/backend/card"
	"aiKill/backend/network"
	"aiKill/backend/room"
	"aiKill/backend/skill"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("[Main:Start] aiKill backend starting...")

	// 初始化卡牌注册表
	cardRegistry := card.NewRegistry()
	log.Printf("[Main:Init] card_registry_size=%d", len(cardRegistry.List()))

	// 初始化技能注册表
	skillRegistry := skill.NewRegistry()
	log.Printf("[Main:Init] skill_registry_size=%d", len(skillRegistry.List()))

	// 初始化房间管理器
	roomManager := room.NewManager(cardRegistry, skillRegistry)

	// 启动 HTTP + WebSocket 服务
	server := network.NewServer(roomManager)
	go func() {
		if err := server.Start(":8091"); err != nil {
			log.Fatalf("[Main:Fatal] server_start_failed err=%v", err)
		}
	}()

	log.Printf("[Main:Ready] server listening on :8091")

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Printf("[Main:Shutdown] shutting down...")
}
