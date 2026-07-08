package network

import (
	"encoding/json"
	"log"
	"net/http"

	"aiKill/backend/room"
)

// Server HTTP/WS 服务器
type Server struct {
	Manager *room.Manager
	Handler *Handler
}

// NewServer 创建服务器
func NewServer(manager *room.Manager) *Server {
	return &Server{
		Manager: manager,
		Handler: NewHandler(manager),
	}
}

// Start 启动服务器
func (s *Server) Start(addr string) error {
	mux := http.NewServeMux()

	// WebSocket 端点
	mux.HandleFunc("/ws", s.Handler.HandleWebSocket)

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
		})
	})

	// API: 房间列表
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		rooms := s.Manager.ListRooms()
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rooms": rooms,
		})
	})

	// 静态文件服务
	fs := http.FileServer(http.Dir("../frontend/dist"))
	mux.Handle("/", fs)

	log.Printf("[Network:Start] listening on %s", addr)
	return http.ListenAndServe(addr, corsMiddleware(mux))
}

// corsMiddleware 添加 CORS 头
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
